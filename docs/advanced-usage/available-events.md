---
title: Available events
weight: 5
---

You can listen for these events to add extra functionality. Every event has a `Site` field with the configuration snapshot for that crawl.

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

Fired after successful promotion and deletion of the previous index. It contains the updated `Site`. A listener failure at this point is returned, but does not undo promotion.

## NewIndexCreated

Fired right before crawling, after creating the replacement index. It contains `Site` and `IndexName`, the new physical index name.

## IndexedURL

Fired after a response has been indexed. It contains `URL`, `Response` and `Progress`. `Response` is a Crawler Go response, including the original URL, headers, body and discovery URL. `URL` is the indexed page's normalized or customized URL.

## FailedToCrawlURL

Fired when fetching a page fails. It contains `Failure` and `Progress`. `Failure` includes the URL, discovery URL, response status and error.

## CrawlFinished

Fired when the crawler finishes. It contains `Reason` and `Progress`. Reasons include `completed`, `crawl_limit_reached`, `time_limit_reached` and `interrupted`. Progress includes URLs crawled, failed, found and pending.

The finish reason and counters are saved with the configuration after a successful crawl. A failed replacement saves `interrupted` instead. Crawl completion happens before index finalization and promotion, so this event alone does not mean the new index is active.

Listeners are synchronous. Errors before promotion stop indexing and preserve the previous index. Crawl observers and counters belong to that crawl, not to global event listeners shared by other sites.
