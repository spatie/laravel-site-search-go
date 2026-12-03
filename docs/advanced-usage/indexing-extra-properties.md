---
title: Indexing extra properties
weight: 3
---

By default, the page title, URL, description and text entries are added to the search index. You can add any extra property you want by using [a custom indexer](using-a-custom-indexer.md).

```go
cfg.Indexer = sitesearch.IndexerFunc(func(ctx context.Context, url string, body []byte) (*sitesearch.IndexedPage, error) {
    page, err := (sitesearch.DefaultIndexer{IgnoreSelectors: cfg.IgnoreSelectors}).Index(ctx, url, body)
    if err != nil || page == nil {
        return page, err
    }
    dom, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
    if err != nil {
        return nil, err
    }
    author, _ := dom.Find(`meta[name="author"]`).First().Attr("content")
    page.Extra = map[string]any{"authorName": author}
    return page, nil
})
```

This example uses `bytes` from the standard library and `github.com/PuerkitoBio/goquery` to read the author metadata.

The properties are available on each search result hit:

```go
author, _ := results.Hits[0].Extra["authorName"].(string)
```

Check that `Hits` is not empty before accessing its first element. Go uses an explicit `Extra` map rather than dynamic properties on a hit.

Meilisearch and the array driver search extra properties by default. The database driver stores and returns them, but its full-text index only searches the standard fields. With Meilisearch, use [index settings](using-the-meilisearch-driver.md#customizing-index-settings) to control which fields are searchable.
