---
title: Available events
weight: 5
---

You can listen for these events to add extra functionality. Every event has a `Site` field with the configuration for that crawl.

Register listeners in your application's `laravel.Options.Listeners`:

```go
Listeners: []laravel.Listener{
	laravel.Listen(func(ctx context.Context, e sitesearch.IndexedURL) error {
		log.InfoContext(ctx, "Indexed page", "url", e.URL)
		return nil
	}),
},
```

This example imports `context`, `log/slog` as `log`, `go.laravel.com` as `laravel`, and the Site Search package as `sitesearch`.

## IndexingStarted

Fired when indexing starts, before a replacement index is created. It contains `Site`.

## IndexingEnded

Fired when indexing has ended. It contains the updated `Site`.

## NewIndexCreated

Fired right before crawling, after creating the replacement index. It contains `Site` and `IndexName`, the new physical index name.

## IndexedURL

Fired when a URL has been successfully crawled and indexed. It contains:

- `URL`: the indexed URL
- `Response`: a Crawler Go response, including the URL on which the page was found
- `Progress`: the number of URLs crawled, failed, found and pending

## FailedToCrawlURL

Fired when crawling a page fails. It contains:

- `Failure`: the URL, discovery URL, response status and error
- `Progress`: the number of URLs crawled, failed, found and pending

## CrawlFinished

Fired when the crawler finishes. It contains `Reason` and `Progress`. Reasons include `completed`, `crawl_limit_reached`, `time_limit_reached` and `interrupted`. Progress includes URLs crawled, failed, found and pending.

The finish reason and progress counters are saved with the configuration after each crawl. This event fires before the new index replaces the previous one.
