---
title: Creating multiple search indexes
weight: 1
---

This package can crawl and create search indexes for multiple sites.

Run `site-search:create-index` for each site, or call `Service.CreateIndex`. Each call saves a configuration. Executing `site-search:crawl` dispatches an indexing job for each enabled configuration.

You can update these fields through the configured Store:

- `Name` is the logical name used when searching.
- `Enabled` controls whether `CrawlAll` and the crawl command dispatch the site.
- `CrawlURL` is the URL to crawl.
- `Driver` selects a registered driver. An empty string uses `DefaultDriver`.
- `Profile` selects a registered search profile. An empty string uses `DefaultProfile`.
- `IndexBaseName` contributes to the physical index name. The configuration ID also scopes cleanup.
- `Extra` contains driver-specific or application settings. See the database and Meilisearch driver pages.

For example:

```go
service := sitesearch.From(ctx)
site, err := service.Store.FindByName(ctx, "blog")
if err != nil {
    return err
}
site.Enabled = false
site.Profile = "blog"
return service.Store.Save(ctx, &site)
```

The package owns `IndexName`, `PendingIndexName`, `NumberOfURLsIndexed`, `URLsFound`, `URLsFailed`, `FinishReason`, `CrawlingStartedAt` and `CrawlingEndedAt`. Do not edit them to trigger a crawl. Call `Crawl` or dispatch your configured crawl job instead.

## Custom models and jobs

Go has no PHP model subclasses. Set `cfg.Store` to an adapter for your own model. Every configuration creation, lookup, crawl job, status write, search and list command uses this contract:

```go
type Store interface {
    Create(context.Context, *sitesearch.SiteSearchConfig) error
    Find(context.Context, int64) (sitesearch.SiteSearchConfig, error)
    FindByName(context.Context, string) (sitesearch.SiteSearchConfig, error)
    List(context.Context) ([]sitesearch.SiteSearchConfig, error)
    Save(context.Context, *sitesearch.SiteSearchConfig) error
}
```

`Create` must assign the saved ID. Use stable IDs unique within the application's Store. `Save` must persist configuration state without discarding your model's extra fields. `List` returns all configurations, including disabled ones. The package filters enabled configurations when dispatching jobs. `ModelStore` is the default adapter. The repository's `package_test.go` contains a working custom model adapter, also exercised through the database queue worker in `crawl_test.go`.

To replace the crawl job, supply a concrete serializable type:

```go
type CrawlBlog struct {
    ConfigID int64 `json:"config_id"`
}

func (j CrawlBlog) Handle(ctx context.Context) error {
    return sitesearch.From(ctx).Crawl(ctx, j.ConfigID)
}
```

Select it in your configuration callback:

```go
cfg.CrawlJob = func(id int64) sitesearch.CrawlJob {
    return CrawlBlog{ConfigID: id}
}
```

The package calls this factory with ID zero during registration to register the actual selected job type. It calls the factory again for each configuration being dispatched. Always return the same concrete type. Keep contexts, functions and live database handles out of serialized fields. A custom job can implement Laravel Go's `JobOptions` to control its queue timeout and retries. Calling `Service.Crawl` inside the job retains the package's crawl timeout, shared lock and promotion behavior.
