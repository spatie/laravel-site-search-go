// Package sitesearch crawls rendered websites into searchable indexes in Laravel Go.
package sitesearch

import (
	"context"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/spatie/laravel-site-search-go/migrations"
	laravel "go.laravel.com"
	"go.laravel.com/db"
)

type DriverFactory func(SiteSearchConfig) (Driver, error)

// Config keeps the PHP package's customization points explicit in Go.
type Config struct {
	Store               Store
	DefaultDriver       string
	Drivers             map[string]DriverFactory
	DefaultProfile      string
	Profiles            map[string]ProfileFactory
	CrawlJob            CrawlJobFactory
	CrawlTimeout        time.Duration
	Indexer             Indexer
	IgnoreContentOnURLs []string
	IgnoreSelectors     []string
	DoNotIndexHeaders   []string
	DoNotCrawlURLs      []string
	WithoutMigrations   bool
}

type Package struct{ configure []func(*Config) }

type Service struct {
	Store  Store
	config Config
}

func New(configure ...func(*Config)) *Package { return &Package{configure: configure} }

func (p *Package) Register(app *laravel.Registrar) error {
	array := NewArrayDriver()
	cfg := Config{
		Store: ModelStore{}, DefaultDriver: app.Env().String("SITE_SEARCH_DRIVER", "database"),
		DefaultProfile: "default", CrawlTimeout: 5 * time.Minute,
		IgnoreSelectors: []string{"[data-no-index]", "nav"}, DoNotIndexHeaders: []string{"site-search-do-not-index"},
		Drivers: map[string]DriverFactory{
			"database": func(site SiteSearchConfig) (Driver, error) {
				connection, _ := site.ExtraValue("database.connection").(string)
				return DatabaseDriver{Connection: connection}, nil
			},
			"array": func(SiteSearchConfig) (Driver, error) { return array, nil },
			"meilisearch": func(site SiteSearchConfig) (Driver, error) {
				endpoint, _ := site.ExtraValue("meilisearch.url").(string)
				if endpoint == "" {
					endpoint = "http://127.0.0.1:7700"
				}
				key, _ := site.ExtraValue("meilisearch.apiKey").(string)
				settings, _ := site.ExtraValue("meilisearch.indexSettings").(map[string]any)
				return NewMeiliSearchDriver(endpoint, key, settings)
			},
		},
	}
	cfg.Profiles = map[string]ProfileFactory{
		"default": func(SiteSearchConfig) (Profile, error) {
			return DefaultProfile{PageIndexer: cfg.Indexer, IgnoreContentOnURLs: cfg.IgnoreContentOnURLs, DoNotIndexHeaders: cfg.DoNotIndexHeaders}, nil
		},
	}
	for _, configure := range p.configure {
		configure(&cfg)
	}
	if cfg.Store == nil {
		return fmt.Errorf("site search: Store must not be nil")
	}
	if cfg.Drivers[cfg.DefaultDriver] == nil {
		return fmt.Errorf("site search: unknown driver %q", cfg.DefaultDriver)
	}
	if cfg.Profiles[cfg.DefaultProfile] == nil {
		return fmt.Errorf("site search: unknown profile %q", cfg.DefaultProfile)
	}
	if cfg.CrawlTimeout <= 0 || cfg.CrawlTimeout > time.Duration(math.MaxInt64)-time.Minute {
		return fmt.Errorf("site search: CrawlTimeout must be positive and leave room for a one-minute lock grace period")
	}
	cfg.IgnoreSelectors = slices.Clone(cfg.IgnoreSelectors)
	cfg.IgnoreContentOnURLs = slices.Clone(cfg.IgnoreContentOnURLs)
	cfg.DoNotCrawlURLs = slices.Clone(cfg.DoNotCrawlURLs)
	cfg.DoNotIndexHeaders = slices.Clone(cfg.DoNotIndexHeaders)
	if cfg.Indexer == nil {
		cfg.Indexer = DefaultIndexer{IgnoreSelectors: cfg.IgnoreSelectors}
	}
	if cfg.CrawlJob == nil {
		timeout := cfg.CrawlTimeout
		cfg.CrawlJob = func(id int64) CrawlJob { return CrawlSiteJob{ConfigID: id, TimeoutNanoseconds: int64(timeout)} }
	}
	jobType := cfg.CrawlJob(0)
	if jobType == nil {
		return fmt.Errorf("site search: CrawlJob must return a job")
	}
	cfg.Drivers = maps.Clone(cfg.Drivers)
	cfg.Profiles = maps.Clone(cfg.Profiles)
	service := &Service{Store: cfg.Store, config: cfg}
	app.Services(service)
	app.Jobs(jobType)
	app.Commands(&CreateIndexCommand{}, &ListCommand{}, &CrawlCommand{})
	if !cfg.WithoutMigrations {
		app.Migrations(migrations.All...)
	}
	return nil
}

func From(ctx context.Context) *Service { return laravel.ServicesOf[*Service](ctx) }

func (s *Service) CreateIndex(ctx context.Context, name, crawlURL string) (SiteSearchConfig, error) {
	if err := validateSite(name, crawlURL); err != nil {
		return SiteSearchConfig{}, err
	}
	site := SiteSearchConfig{Name: name, CrawlURL: crawlURL, IndexBaseName: name, Enabled: true, Extra: db.JSON[map[string]any]{V: map[string]any{}}}
	return site, s.Store.Create(ctx, &site)
}

func (s *Service) DriverFor(site SiteSearchConfig) (Driver, error) {
	name := site.Driver
	if name == "" {
		name = s.config.DefaultDriver
	}
	factory := s.config.Drivers[name]
	if factory == nil {
		return nil, fmt.Errorf("site search: unknown driver %q", name)
	}
	return factory(site)
}

func (s *Service) Search(ctx context.Context, name, query string, options SearchOptions) (Results, error) {
	if query == "" {
		return Results{}, ErrNoQuery
	}
	site, err := s.Store.FindByName(ctx, name)
	if err != nil {
		return Results{}, err
	}
	driver, err := s.DriverFor(site)
	if err != nil {
		return Results{}, err
	}
	if site.IndexName == "" {
		limit, offset, err := options.bounds()
		return Results{Hits: []Hit{}, Limit: limit, Offset: offset}, err
	}
	return driver.Search(ctx, site.IndexName, query, options)
}

func (s *Service) Paginate(ctx context.Context, name, query string, pageNumber, pageSize int, parameters map[string]any) (Page, error) {
	if pageNumber < 1 || pageSize < 1 || pageSize == math.MaxInt || pageNumber-1 > math.MaxInt/pageSize {
		return Page{}, fmt.Errorf("site search: invalid page number or size")
	}
	limit := pageSize + 1
	results, err := s.Search(ctx, name, query, SearchOptions{Limit: &limit, Offset: (pageNumber - 1) * pageSize, Parameters: parameters})
	if err != nil {
		return Page{}, err
	}
	hasMore := len(results.Hits) > pageSize
	results.Hits = results.Hits[:min(len(results.Hits), pageSize)]
	results.Limit = pageSize
	return Page{Results: results, Number: pageNumber, HasMore: hasMore}, nil
}

func (site SiteSearchConfig) ExtraValue(key string) any {
	var value any = site.Extra.V
	for _, segment := range strings.Split(key, ".") {
		object, ok := value.(map[string]any)
		if !ok {
			return nil
		}
		value = object[segment]
	}
	return value
}

var _ laravel.Package = (*Package)(nil)
