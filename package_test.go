package sitesearch_test

import (
	"context"
	"errors"
	"testing"

	sitesearch "github.com/spatie/laravel-site-search-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/web"
)

func newApp(t testing.TB, pkg laravel.Package, options ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver}, Packages: []laravel.Package{pkg},
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Get("/search", func(r *web.Request) *web.Response {
				results, err := sitesearch.From(r).Search(r, "docs", "Laravel", sitesearch.SearchOptions{})
				if err != nil {
					return web.Fail(err)
				}
				return web.JSON(results)
			})
		}},
	}, append([]laraveltest.Option{laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase}, options...)...)
}

func TestPackageCreatesAndSearchesSavedIndexesThroughHostRoute(t *testing.T) {
	client := newApp(t, sitesearch.New(func(cfg *sitesearch.Config) { cfg.DefaultDriver = "array" }), laraveltest.Env(map[string]string{"SITE_SEARCH_DRIVER": "not-a-driver"}))
	ctx := client.Context()
	service := sitesearch.From(ctx)
	site, err := service.CreateIndex(ctx, "docs", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	if site.ID == 0 {
		t.Fatal("CreateIndex returned an unsaved model")
	}
	driver, err := service.DriverFor(site)
	if err != nil {
		t.Fatal(err)
	}
	if err := driver.CreateIndex(ctx, "docs-current"); err != nil {
		t.Fatal(err)
	}
	if err := driver.UpdateDocuments(ctx, "docs-current", []sitesearch.Document{{URL: "https://example.com/docs", Entry: "Laravel authentication"}, {URL: "https://example.com/queue", Entry: "Laravel queues"}, {URL: "https://example.com/events", Entry: "Laravel events"}}); err != nil {
		t.Fatal(err)
	}
	site.IndexName = "docs-current"
	if err := service.Store.Save(ctx, &site); err != nil {
		t.Fatal(err)
	}
	client.Get("/search").AssertOK().AssertJSONPath("totalCount", 3)
	first, err := service.Paginate(ctx, "docs", "Laravel", 1, 2, nil)
	if err != nil || !first.HasMore || len(first.Hits) != 2 {
		t.Fatalf("first page: %+v %v", first, err)
	}
	second, err := service.Paginate(ctx, "docs", "Laravel", 2, 2, nil)
	if err != nil || second.HasMore || len(second.Hits) != 1 || second.Hits[0].URL != "https://example.com/events" {
		t.Fatalf("second page: %+v %v", second, err)
	}
	_, err = service.Search(ctx, "docs", "", sitesearch.SearchOptions{})
	if !errors.Is(err, sitesearch.ErrNoQuery) {
		t.Fatalf("empty query: %v", err)
	}
}

func TestPackageRegistrationDoesNotShareArrayIndexesBetweenApps(t *testing.T) {
	pkg := sitesearch.New(func(cfg *sitesearch.Config) { cfg.DefaultDriver = "array" })
	first, second := newApp(t, pkg), newApp(t, pkg)
	driver, err := sitesearch.From(first.Context()).DriverFor(sitesearch.SiteSearchConfig{})
	if err != nil {
		t.Fatal(err)
	}
	if err := driver.CreateIndex(first.Context(), "first-only"); err != nil {
		t.Fatal(err)
	}
	other, err := sitesearch.From(second.Context()).DriverFor(sitesearch.SiteSearchConfig{})
	if err != nil {
		t.Fatal(err)
	}
	names, err := other.AllIndexNames(second.Context())
	if err != nil || len(names) != 0 {
		t.Fatalf("cross-app state leak: %v %v", names, err)
	}
}

func TestCommandsCreateAndListSavedConfigurations(t *testing.T) {
	client := newApp(t, sitesearch.New())
	client.Command("site-search:create-index --name=docs --url=https://example.com/docs").AssertSuccessful()
	site, err := sitesearch.From(client.Context()).Store.FindByName(client.Context(), "docs")
	if err != nil || !site.Enabled || site.CrawlURL != "https://example.com/docs" || site.IndexBaseName != "docs" {
		t.Fatalf("created configuration: %+v %v", site, err)
	}
	client.Command("site-search:list").AssertSuccessful().AssertOutputContains("docs").AssertOutputContains("Waiting on first crawl")
	client.Command("site-search:create-index --name=invalid --url=ftp://example.com").AssertFailed()
	client.AssertDatabaseCount("site_search_configs", 1)
	client.Command("site-search:create-index",
		laraveltest.Answer("What should your index be named?", "blog"),
		laraveltest.Answer("Which URL should be crawled to fill this index?", "https://example.com/blog"),
	).AssertSuccessful()
	client.AssertDatabaseCount("site_search_configs", 2)
}

type tenantIndex struct {
	ID     int64
	Name   string
	Tenant string
	State  db.JSON[sitesearch.SiteSearchConfig]
}

func (tenantIndex) TableName() string { return "tenant_indexes" }

type tenantStore struct{}

func (tenantStore) Create(ctx context.Context, site *sitesearch.SiteSearchConfig) error {
	row := tenantIndex{Name: site.Name, Tenant: "spatie", State: db.JSON[sitesearch.SiteSearchConfig]{V: *site}}
	if err := model.Create(ctx, &row); err != nil {
		return err
	}
	site.ID = row.ID
	return nil
}

func (tenantStore) Find(ctx context.Context, id int64) (sitesearch.SiteSearchConfig, error) {
	row, err := model.Find[tenantIndex](ctx, id)
	row.State.V.ID = row.ID
	return row.State.V, err
}

func (tenantStore) FindByName(ctx context.Context, name string) (sitesearch.SiteSearchConfig, error) {
	row, err := model.Query[tenantIndex]().WhereEq("name", name).First(ctx)
	row.State.V.ID = row.ID
	return row.State.V, err
}

func (tenantStore) List(ctx context.Context) ([]sitesearch.SiteSearchConfig, error) {
	rows, err := model.Query[tenantIndex]().OrderBy("id").Get(ctx)
	sites := make([]sitesearch.SiteSearchConfig, 0, len(rows))
	for _, row := range rows {
		row.State.V.ID = row.ID
		sites = append(sites, row.State.V)
	}
	return sites, err
}

func (tenantStore) Save(ctx context.Context, site *sitesearch.SiteSearchConfig) error {
	row, err := model.Find[tenantIndex](ctx, site.ID)
	if err != nil {
		return err
	}
	row.State.V = *site
	return model.Save(ctx, &row)
}

var tenantMigration = db.Migration{Name: "2026_12_02_235959_tenant_indexes", Run: func(ctx context.Context) error {
	return schema.Create(ctx, "tenant_indexes", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("tenant")
		table.JSON("state")
	})
}}

func TestCustomModelStoreOwnsConfigurationAndPreservesApplicationFields(t *testing.T) {
	client := newApp(t, sitesearch.New(func(cfg *sitesearch.Config) {
		cfg.DefaultDriver = "array"
		cfg.Store = tenantStore{}
	}), laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Migrations = append(options.Migrations, tenantMigration)
	}))
	ctx := client.Context()
	client.Command("site-search:create-index --name=docs --url=https://example.com").AssertSuccessful()
	service := sitesearch.From(ctx)
	site, err := service.Store.FindByName(ctx, "docs")
	if err != nil {
		t.Fatal(err)
	}
	driver, err := service.DriverFor(site)
	if err != nil {
		t.Fatal(err)
	}
	if err := driver.CreateIndex(ctx, "custom-model-index"); err != nil {
		t.Fatal(err)
	}
	if err := driver.UpdateDocuments(ctx, "custom-model-index", []sitesearch.Document{{URL: site.CrawlURL, Entry: "Laravel with a custom model"}}); err != nil {
		t.Fatal(err)
	}
	site.IndexName = "custom-model-index"
	if err := service.Store.Save(ctx, &site); err != nil {
		t.Fatal(err)
	}
	client.Get("/search").AssertOK().AssertJSONPath("totalCount", 1)
	client.Command("site-search:list").AssertSuccessful().AssertOutputContains("custom-model-index")
	client.AssertDatabaseCount("site_search_configs", 0)
	client.AssertDatabaseHas("tenant_indexes", db.Values{"name": "docs", "tenant": "spatie"})
	loaded, err := service.Store.Find(ctx, site.ID)
	if err != nil || loaded.IndexName != site.IndexName {
		t.Fatalf("custom model state: %+v %v", loaded, err)
	}
}
