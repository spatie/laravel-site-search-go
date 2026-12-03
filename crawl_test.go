package sitesearch_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/spatie/crawler-go"
	sitesearch "github.com/spatie/laravel-site-search-go"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queue"
)

func TestCrawlRespectsExclusionsPromotesNewIndexAndKeepsCountersScoped(t *testing.T) {
	var requests sync.Map
	var revision atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Store(r.URL.Path, true)
		w.Header().Set("Content-Type", "text/html")
		switch r.URL.Path {
		case "/robots.txt":
			fmt.Fprint(w, "User-agent: *\nDisallow: /docs/robots\n")
		case "/docs":
			word := "Beforetoken"
			if revision.Load() > 0 {
				word = "Aftertoken"
			}
			fmt.Fprintf(w, `<title>Documentation</title><p>Laravel %s</p><nav>Menuneedle <a href="/docs/nav-target">navigation</a></nav>
<a href="/docs/ignore/content">ignored</a><a href="/docs/header">header</a><a href="/docs/query?tracking=yes">query</a>
<a href="/docs/broken">broken</a><a href="/docs/robots">robots</a><a href="/docs/blocked/deep/page">blocked</a><a href="/other">other</a>`, word)
		case "/docs/nav-target":
			fmt.Fprint(w, `<p>Navigation destination</p>`)
		case "/docs/ignore/content":
			fmt.Fprint(w, `<p>Ignoredneedle</p><a href="/docs/ignore-child">follow child</a>`)
		case "/docs/header":
			w.Header()["SiTe-SeArCh-Do-NoT-InDeX"] = []string{"false"}
			fmt.Fprint(w, `<p>Hiddenneedle</p><a href="/docs/header-child">follow child</a>`)
		case "/docs/query":
			fmt.Fprint(w, `<h2 id="query">Queryneedle</h2><p>Query content</p>`)
		case "/docs/broken":
			http.Error(w, "not found", http.StatusNotFound)
		default:
			fmt.Fprint(w, `<p>Child destination content</p>`)
		}
	}))
	defer server.Close()
	var indexed []int64
	var ended []int64
	client := newApp(t, sitesearch.New(func(cfg *sitesearch.Config) {
		cfg.IgnoreContentOnURLs = []string{"/docs/ignore/*"}
		cfg.DoNotCrawlURLs = []string{"/docs/blocked/*"}
	}), laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Listeners = append(options.Listeners,
			laravel.Listen(func(_ context.Context, e sitesearch.IndexedURL) error {
				indexed = append(indexed, e.Site.ID)
				return nil
			}),
			laravel.Listen(func(_ context.Context, e sitesearch.IndexingEnded) error {
				ended = append(ended, e.Site.ID)
				return nil
			}),
			laravel.Listen(func(ctx context.Context, e sitesearch.NewIndexCreated) error {
				if err := sitesearch.From(ctx).Crawl(ctx, e.Site.ID); !errors.Is(err, sitesearch.ErrCrawlInProgress) {
					return fmt.Errorf("overlapping crawl was not excluded: %v", err)
				}
				if e.Site.IndexName != "" {
					result, err := sitesearch.From(ctx).Search(ctx, e.Site.Name, "Beforetoken", sitesearch.SearchOptions{})
					if err != nil || result.TotalCount != 1 {
						return fmt.Errorf("old index unavailable during replacement: %+v %v", result, err)
					}
				}
				return nil
			}),
		)
	}))
	ctx := client.Context()
	service := sitesearch.From(ctx)
	site, err := service.CreateIndex(ctx, "docs", server.URL+"/docs")
	if err != nil {
		t.Fatal(err)
	}
	for attempt := range 2 {
		revision.Store(int32(attempt))
		if attempt == 0 {
			client.Command("site-search:crawl --sync").AssertSuccessful()
		} else if err := service.Crawl(ctx, site.ID); err != nil {
			t.Fatal(err)
		}
	}
	site, err = service.Store.Find(ctx, site.ID)
	if err != nil || site.NumberOfURLsIndexed != 5 || site.URLsFailed != 1 || site.URLsFound < 8 || site.FinishReason != "completed" || site.PendingIndexName != "" || site.CrawlingEndedAt == nil {
		t.Fatalf("crawl status: %+v %v", site, err)
	}
	for _, path := range []string{"/docs/robots", "/docs/blocked/deep/page", "/other"} {
		if _, fetched := requests.Load(path); fetched {
			t.Errorf("excluded URL was fetched: %s", path)
		}
	}
	for query, want := range map[string]int{"Beforetoken": 0, "Aftertoken": 1, "Menuneedle": 0, "Ignoredneedle": 0, "Hiddenneedle": 0, "Queryneedle": 1} {
		result, err := service.Search(ctx, "docs", query, sitesearch.SearchOptions{})
		if err != nil || result.TotalCount != want {
			t.Errorf("query %q: %+v %v", query, result, err)
		}
		if query == "Queryneedle" && len(result.Hits) == 1 && result.Hits[0].URLWithAnchor() != server.URL+"/docs/query#query" {
			t.Errorf("query URL not normalized: %+v", result.Hits[0])
		}
	}
	driver, _ := service.DriverFor(site)
	names, err := driver.AllIndexNames(ctx)
	if err != nil || len(names) != 1 || names[0] != site.IndexName || len(indexed) != 10 || len(ended) != 2 {
		t.Fatalf("replacement or events: names=%v indexed=%v ended=%v err=%v", names, indexed, ended, err)
	}
}

func TestCrawlCleanupDoesNotDeleteAnotherConfigurationsIndex(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<p>Searchable content</p>`)
	}))
	defer server.Close()
	client := newApp(t, sitesearch.New())
	ctx := client.Context()
	service := sitesearch.From(ctx)
	first, err := service.CreateIndex(ctx, "docs", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.CreateIndex(ctx, fmt.Sprintf("docs-%d", first.ID), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{second.ID, first.ID, first.ID} {
		if err := service.Crawl(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	result, err := service.Search(ctx, second.Name, "Searchable", sitesearch.SearchOptions{})
	if err != nil || result.TotalCount != 1 {
		t.Fatalf("another configuration's index was removed: %+v %v", result, err)
	}
}

type finalizingDriver struct {
	sitesearch.Driver
	fail *atomic.Bool
}

func (d finalizingDriver) FinalizeIndex(ctx context.Context, name string) error {
	if d.fail.Load() {
		return errors.New("finalization failed")
	}
	return d.Driver.FinalizeIndex(ctx, name)
}

func TestFailedCrawlPreservesSearchableIndexAndAllowsRetry(t *testing.T) {
	for _, failure := range []string{"indexer", "finalization", "cancellation", "http"} {
		t.Run(failure, func(t *testing.T) {
			var fail atomic.Bool
			var cancel context.CancelFunc
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/robots.txt" {
					http.NotFound(w, r)
					return
				}
				if fail.Load() && failure == "http" {
					http.Error(w, "down", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "text/html")
				fmt.Fprint(w, `<p>Laravel preserved content</p>`)
			}))
			defer server.Close()
			client := newApp(t, sitesearch.New(func(cfg *sitesearch.Config) {
				cfg.DefaultDriver = "array"
				var driver sitesearch.Driver = sitesearch.NewArrayDriver()
				if failure == "finalization" {
					driver = finalizingDriver{Driver: driver, fail: &fail}
				}
				cfg.Drivers["array"] = func(sitesearch.SiteSearchConfig) (sitesearch.Driver, error) { return driver, nil }
				cfg.Indexer = sitesearch.IndexerFunc(func(ctx context.Context, url string, body []byte) (*sitesearch.IndexedPage, error) {
					if fail.Load() && failure == "indexer" {
						return nil, errors.New("indexer failed")
					}
					if fail.Load() && failure == "cancellation" {
						cancel()
					}
					return (sitesearch.DefaultIndexer{}).Index(ctx, url, body)
				})
			}))
			ctx := client.Context()
			service := sitesearch.From(ctx)
			site, err := service.CreateIndex(ctx, "docs", server.URL)
			if err != nil {
				t.Fatal(err)
			}
			if err := service.Crawl(ctx, site.ID); err != nil {
				t.Fatal(err)
			}
			site, _ = service.Store.Find(ctx, site.ID)
			oldName := site.IndexName
			work, stop := context.WithCancel(ctx)
			defer stop()
			cancel = stop
			fail.Store(true)
			if err := service.Crawl(work, site.ID); err == nil {
				t.Fatal("failed replacement reported success")
			}
			site, err = service.Store.Find(ctx, site.ID)
			if err != nil || site.IndexName != oldName || site.PendingIndexName != "" || site.FinishReason != "interrupted" {
				t.Fatalf("old index lost: %+v %v", site, err)
			}
			result, err := service.Search(ctx, "docs", "preserved", sitesearch.SearchOptions{})
			if err != nil || result.TotalCount != 1 {
				t.Fatalf("old content unavailable: %+v %v", result, err)
			}
			driver, _ := service.DriverFor(site)
			names, err := driver.AllIndexNames(ctx)
			if err != nil || len(names) != 1 || names[0] != oldName {
				t.Fatalf("failed index not cleaned up: %v %v", names, err)
			}
			fail.Store(false)
			if err := service.Crawl(ctx, site.ID); err != nil {
				t.Fatalf("retry after failure: %v", err)
			}
		})
	}
}

type selectedProfile struct{ sitesearch.DefaultProfile }

func (selectedProfile) ShouldCrawl(url string) bool { return !strings.Contains(url, "skip") }
func (selectedProfile) ConfigureCrawler(cfg *crawler.Config) {
	cfg.IgnoreRobots = true
	cfg.Limit = 2
}

type customCrawlJob struct {
	ConfigID int64  `json:"config_id"`
	Marker   string `json:"marker"`
}

func (j customCrawlJob) Handle(ctx context.Context) error {
	service := sitesearch.From(ctx)
	site, err := service.Store.Find(ctx, j.ConfigID)
	if err != nil {
		return err
	}
	site.Extra.V = map[string]any{"job": j.Marker}
	if err := service.Store.Save(ctx, &site); err != nil {
		return err
	}
	return service.Crawl(ctx, j.ConfigID)
}

func TestConfiguredJobAndProfileRunThroughDatabaseWorker(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<p>Laravel custom indexing</p><a href="/skip">skip</a><a href="/next">next</a><a href="/last">last</a>`)
	}))
	defer server.Close()
	client := newApp(t, sitesearch.New(func(cfg *sitesearch.Config) {
		cfg.Store = tenantStore{}
		cfg.DefaultProfile = "selected"
		cfg.Profiles["selected"] = func(sitesearch.SiteSearchConfig) (sitesearch.Profile, error) { return selectedProfile{}, nil }
		cfg.CrawlJob = func(id int64) sitesearch.CrawlJob { return customCrawlJob{ConfigID: id, Marker: "serialized"} }
	}), laraveltest.Queue("database"), laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Migrations = append(options.Migrations, tenantMigration, db.Migration{Name: "0001_01_01_000002_create_jobs", Run: queue.CreateTables})
	}))
	ctx := client.Context()
	service := sitesearch.From(ctx)
	first, err := service.CreateIndex(ctx, "docs", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	disabled, err := service.CreateIndex(ctx, "disabled", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	disabled.Enabled = false
	if err := service.Store.Save(ctx, &disabled); err != nil {
		t.Fatal(err)
	}
	client.Command("site-search:crawl").AssertSuccessful()
	client.AssertDatabaseCount("jobs", 1)
	client.Command("queue:work --stop-when-empty").AssertSuccessful()
	client.AssertDatabaseCount("jobs", 0)
	client.AssertDatabaseCount("failed_jobs", 0)
	first, err = service.Store.Find(ctx, first.ID)
	if err != nil || first.ExtraValue("job") != "serialized" || first.NumberOfURLsIndexed != 2 || first.FinishReason != string(crawler.CrawlLimitReached) {
		t.Fatalf("custom job/profile did not run: %+v %v", first, err)
	}
	disabled, err = service.Store.Find(ctx, disabled.ID)
	if err != nil || disabled.IndexName != "" {
		t.Fatalf("disabled configuration crawled: %+v %v", disabled, err)
	}
	client.AssertDatabaseCount("site_search_configs", 0)
	client.AssertDatabaseHas("tenant_indexes", db.Values{"name": "docs", "tenant": "spatie"})
	result, err := service.Search(ctx, "docs", "custom", sitesearch.SearchOptions{})
	if err != nil || len(result.Hits) != 2 || result.Hits[1].URL != server.URL+"/next" {
		t.Fatalf("custom profile did not exclude skip URL: %+v %v", result, err)
	}
}
