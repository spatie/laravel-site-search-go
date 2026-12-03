---
title: Using a search profile
weight: 5
---

A search profile determines which pages get crawled and what content gets indexed. `DefaultProfile` is used by default. It crawls pages on the same host whose URL starts with the configured crawl URL, indexes only responses with status 200, and skips pages containing a `site-search-do-not-index` header.

By default, crawling respects `robots.txt`. The profile also chooses an indexer for each response. `DefaultIndexer` extracts the title, content and description. See [Using a custom indexer](../advanced-usage/using-a-custom-indexer.md).

## Creating your own search profile

Embed `sitesearch.DefaultProfile` to keep its behavior, or implement the complete interface:

```go
type Profile interface {
    ShouldCrawl(string) bool
    ShouldIndex(*crawler.Response) bool
    IndexerFor(*crawler.Response) sitesearch.Indexer
    ConfigureCrawler(*crawler.Config)
}
```

For example, use fewer concurrent connections and exclude a path:

```go
type BlogProfile struct {
    sitesearch.DefaultProfile
}

func (BlogProfile) ShouldCrawl(url string) bool {
    return !strings.Contains(url, "/archive/")
}

func (BlogProfile) ConfigureCrawler(cfg *crawler.Config) {
    cfg.Concurrency = 2
}
```

Import `github.com/spatie/crawler-go` and the standard `strings` package. Register the factory in your configuration callback:

```go
cfg.Profiles["blog"] = func(site sitesearch.SiteSearchConfig) (sitesearch.Profile, error) {
    return BlogProfile{DefaultProfile: sitesearch.DefaultProfile{
        PageIndexer: cfg.Indexer,
        IgnoreContentOnURLs: cfg.IgnoreContentOnURLs,
        DoNotIndexHeaders: cfg.DoNotIndexHeaders,
    }}, nil
}
cfg.DefaultProfile = "blog"
```

You may instead set a configuration's `Profile` field to `blog`. A nonempty field overrides `DefaultProfile`. The factory receives the saved configuration, including its `Extra` map, so different sites can use different settings.

Return nil from `IndexerFor` to skip indexing a response. Returning a nil page from an indexer also skips it. These decisions do not stop link discovery. `ShouldCrawl` and `DoNotCrawlURLs` filter candidate URLs, including the seed URL.

`ConfigureCrawler` runs after the default URL scope is configured. It can change the HTTP client, robots policy, concurrency, limits, observers and crawl profile. Replacing `cfg.Profile` there replaces the default scope and exclusions, so apply your own restrictions. Site Search appends its indexing observer afterward. The overall `CrawlTimeout` still bounds the operation.
