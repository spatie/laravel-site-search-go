---
title: Troubleshooting
weight: 8
---

## Using ArrayDriver for debugging

The array driver keeps documents in memory. Use it to inspect indexing without a search service:

```go
sitesearch.New(func(cfg *sitesearch.Config) {
    cfg.DefaultDriver = "array"
})
```

Or set a saved configuration's `Driver` field to `array`. Indexes belong to the application instance and disappear when its process exits. Unlike the PHP debugging driver, the Go array driver does not log every operation. Listen for [indexing events](../advanced-usage/available-events.md) to collect diagnostics.

The array driver is not suitable for persistent production indexes. In particular, a separate worker's in-memory index is not visible to your web process.

## Running a synchronous crawl

To run indexing without a queue worker:

```sh
laravel site-search:crawl --sync
```

The command returns an error if dispatch or indexing fails. Use `site-search:list` to inspect the latest crawl status.

## Empty results

Check that the configuration has a nonempty `IndexName`, the crawl URL is reachable, `robots.txt` permits crawling, and your profile or headers are not excluding content. JavaScript-only content is not present in the HTML response and is not indexed by default.

Search tokenization differs between drivers. Database full-text search is not a substring search. An empty query returns `ErrNoQuery`, while no matching documents returns an empty `Hits` slice.

## Failed replacements

The old active index remains searchable when a crawl fails before promotion. Fix the reported error and retry. Use a shared cache store across workers to enforce per-configuration locks. The default timeout is five minutes, configurable through `CrawlTimeout`.

If promotion succeeded but deleting the old index failed, the new index stays active. A later crawl cleans up orphan generations. Database failures can also leave pending status behind, so investigate the returned persistence error rather than manually changing index names.
