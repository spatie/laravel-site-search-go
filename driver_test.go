package sitesearch_test

import (
	"context"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	sitesearch "github.com/spatie/laravel-site-search-go"
	"github.com/spatie/laravel-site-search-go/migrations"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
)

func databaseApp(t testing.TB) *laraveltest.Client {
	t.Helper()
	url := os.Getenv("SITE_SEARCH_TEST_DATABASE_URL")
	if url == "" {
		url = "sqlite::memory:"
	}
	all := append([]db.Migration(nil), migrations.All...)
	all = append(all, db.Migration{Name: "2026_12_02_230002_prepare_test_fulltext", Run: func(ctx context.Context) error { return (sitesearch.DatabaseDriver{}).CreateIndex(ctx, "") }})
	return laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver, postgres.Driver, mysql.Driver}, Migrations: all,
	}, laraveltest.Env(map[string]string{"DATABASE_URL": url}), laraveltest.RefreshDatabase)
}

func searchContext(t testing.TB) context.Context {
	t.Helper()
	ctx := databaseApp(t).Context()
	if db.From(ctx).Dialect() == db.MySQL || db.From(ctx).Dialect() == db.MariaDB {
		// InnoDB full-text indexes only see committed documents, unlike ordinary queries.
		connection, err := db.Open(db.Config{URL: config.From(ctx).Database.URL}, mysql.Driver)
		if err != nil {
			t.Fatal(err)
		}
		ctx = connection.Context(ctx)
		t.Cleanup(func() {
			if _, err := db.Table("site_search_documents").Delete(context.WithoutCancel(ctx)); err != nil {
				t.Error(err)
			}
			if err := connection.Close(); err != nil {
				t.Error(err)
			}
		})
	}
	return ctx
}

func TestDriversSearchAndIsolateIndexes(t *testing.T) {
	for _, backend := range []string{"array", "database"} {
		t.Run(backend, func(t *testing.T) {
			ctx := searchContext(t)
			var driver sitesearch.Driver = sitesearch.NewArrayDriver()
			if backend == "database" {
				driver = sitesearch.DatabaseDriver{}
			}
			for _, name := range []string{"first", "second"} {
				if err := driver.CreateIndex(ctx, name); err != nil {
					t.Fatal(err)
				}
			}
			if err := driver.UpdateDocuments(ctx, "first", []sitesearch.Document{
				{ID: "one", URL: "https://example.com/one", Entry: "Laravel authentication guide", Anchor: "login", Extra: map[string]any{"authorName": "Freek"}},
				{ID: "two", URL: "https://example.com/two", Entry: "Laravel queues guide"},
				{ID: "three", URL: "https://example.com/three", Entry: "Laravel events guide"},
			}); err != nil {
				t.Fatal(err)
			}
			if err := driver.UpdateDocuments(ctx, "second", []sitesearch.Document{{ID: "one", Entry: "Laravel other index"}}); err != nil {
				t.Fatal(err)
			}
			limit := 2
			results, err := driver.Search(ctx, "first", "laravel", sitesearch.SearchOptions{Limit: &limit, Offset: 1})
			if err != nil {
				t.Fatal(err)
			}
			if results.TotalCount != 3 || len(results.Hits) != 2 || results.Limit != 2 || results.Offset != 1 {
				t.Fatalf("unexpected pagination: %+v", results)
			}
			result, err := driver.Search(ctx, "first", "authentication", sitesearch.SearchOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Hits) != 1 || result.Hits[0].URLWithAnchor() != "https://example.com/one#login" || result.Hits[0].Extra["authorName"] != "Freek" {
				t.Fatalf("unexpected hit: %+v", result)
			}
			if backend == "database" && !strings.Contains(result.Hits[0].HighlightedSnippet(), "<em>authentication</em>") {
				t.Fatalf("missing highlight: %+v", result)
			}
			limit = 0
			result, err = driver.Search(ctx, "first", "Laravel", sitesearch.SearchOptions{Limit: &limit})
			if err != nil || len(result.Hits) != 0 || result.TotalCount != 3 {
				t.Fatalf("zero limit: %+v %v", result, err)
			}
			if err := driver.UpdateDocuments(ctx, "first", []sitesearch.Document{{ID: "one", URL: "https://example.com/one", Entry: "Updated document"}}); err != nil {
				t.Fatal(err)
			}
			result, err = driver.Search(ctx, "first", "authentication", sitesearch.SearchOptions{})
			if err != nil || result.TotalCount != 0 {
				t.Fatalf("stale document: %+v %v", result, err)
			}
			if err := driver.DeleteIndex(ctx, "first"); err != nil {
				t.Fatal(err)
			}
			count, err := driver.DocumentCount(ctx, "second")
			if err != nil || count != 1 {
				t.Fatalf("other index was changed: %d %v", count, err)
			}
			canceled, cancel := context.WithCancel(ctx)
			cancel()
			_, err = driver.Search(canceled, "second", "Laravel", sitesearch.SearchOptions{})
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("cancellation: %v", err)
			}
		})
	}
}

func TestDatabaseConsolidatesEntriesAndStemsSearchTerms(t *testing.T) {
	ctx := searchContext(t)
	driver := sitesearch.DatabaseDriver{}
	if err := driver.CreateIndex(ctx, "docs"); err != nil {
		t.Fatal(err)
	}
	if err := driver.UpdateDocuments(ctx, "docs", []sitesearch.Document{
		{ID: "intro", URL: "https://example.com/docs", Entry: "Introduction to running"},
		{ID: "install", URL: "https://example.com/docs", Entry: "Install authentication", Anchor: "install"},
	}); err != nil {
		t.Fatal(err)
	}
	query := "run auth"
	if db.From(ctx).Dialect() == db.MySQL || db.From(ctx).Dialect() == db.MariaDB {
		query = "running auth"
	}
	results, err := driver.Search(ctx, "docs", query, sitesearch.SearchOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if results.TotalCount != 1 || results.Hits[0].Entry != "Introduction to running\nInstall authentication" || results.Hits[0].Anchor != "install" {
		t.Fatalf("consolidation: %+v", results)
	}
	for _, query := range []string{`" OR * :`, `') OR 1=1 --`} {
		if _, err := driver.Search(ctx, "docs", query, sitesearch.SearchOptions{}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDefaultIndexerExtractsAnchorsAndOmitsSelectedSubtrees(t *testing.T) {
	client := databaseApp(t)
	client.FreezeSecond()
	page, err := (sitesearch.DefaultIndexer{}).Index(client.Context(), "https://example.com/docs", []byte(`<title>My title</title><meta name="description" content="A   description"><body><nav>Ignored navigation</nav><h1 id="intro">Introduction</h1><p>Some content</p><div data-no-index>Secret content</div><h2 id="install">Installation</h2><p>Install the package</p><h3>No anchor</h3><p>Trailing content</p><pre>{"skip":true}</pre><p>./skip/path</p>`))
	if err != nil {
		t.Fatal(err)
	}
	want := []sitesearch.Entry{{Text: "Introduction", Anchor: "intro"}, {Text: "Some content", Anchor: "intro"}, {Text: "Installation", Anchor: "install"}, {Text: "Install the package", Anchor: "install"}, {Text: "No anchor"}, {Text: "Trailing content"}}
	if page.PageTitle != "My title" || page.H1 != "Introduction" || page.Description != "A description" || !reflect.DeepEqual(page.Entries, want) {
		t.Fatalf("unexpected page: %+v", page)
	}
	if page.DateModifiedTimestamp == nil {
		t.Fatal("missing date modified")
	}
}

func TestModelStorePersistsConfigurationAndStatus(t *testing.T) {
	ctx := databaseApp(t).Context()
	store := sitesearch.ModelStore{}
	site := sitesearch.SiteSearchConfig{Name: "docs", CrawlURL: "https://example.com", Enabled: true, Extra: db.JSON[map[string]any]{V: map[string]any{"tenant": "spatie"}}}
	if err := store.Create(ctx, &site); err != nil {
		t.Fatal(err)
	}
	site.IndexName, site.URLsFound = "docs-new", 7
	if err := store.Save(ctx, &site); err != nil {
		t.Fatal(err)
	}
	saved, err := store.FindByName(ctx, "docs")
	if err != nil {
		t.Fatal(err)
	}
	if saved.ID != site.ID || saved.URLsFound != 7 || saved.IndexName != "docs-new" || saved.Extra.V["tenant"] != "spatie" {
		t.Fatalf("unexpected saved model: %+v", saved)
	}
}
