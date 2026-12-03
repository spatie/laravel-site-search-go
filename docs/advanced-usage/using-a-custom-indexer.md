---
title: Using a custom indexer
weight: 2
---

The job of an indexer is to extract the page title, first heading, description and text entries that should go in the search index.

By default, `sitesearch.DefaultIndexer` makes a best effort to extract this information from HTML. Text entries follow the document order. Headings set the anchor for subsequent text. A heading without an ID resets it. Content matching `[data-no-index]` or `nav` is excluded by default.

If those results are not suitable for your content, supply a custom implementation of `Indexer`:

```go
type Indexer interface {
    Index(context.Context, string, []byte) (*IndexedPage, error)
}
```

The arguments are the context, page URL and HTML body. Return a nil page to skip indexing. `IndexedPage` embeds `Document` for the URL, page title, first heading, description, modification timestamp and extra properties. Its `Entries` contain `Text` and an optional `Anchor`.

In most cases, it's easiest to call the default indexer and change the result. This example removes a title suffix:

```go
cfg.Indexer = sitesearch.IndexerFunc(func(ctx context.Context, url string, body []byte) (*sitesearch.IndexedPage, error) {
    page, err := (sitesearch.DefaultIndexer{IgnoreSelectors: cfg.IgnoreSelectors}).Index(ctx, url, body)
    if err != nil || page == nil {
        return page, err
    }
    page.PageTitle = strings.TrimSuffix(page.PageTitle, " - My blog")
    return page, nil
})
```

Set `cfg.Indexer` inside the callback passed to `sitesearch.New`. You can replace `page.URL` to use a canonical URL, or `page.DateModifiedTimestamp` to use a timestamp extracted from the page. The default modification timestamp is the indexing time from Laravel Go's application clock.

`IgnoreSelectors` may contain any valid CSS selector. An invalid selector returns an error. An empty non-nil slice disables the default exclusions.
