---
title: Retrieving results
weight: 3
---

You can retrieve results from an index using `sitesearch.From(ctx).Search`.

## Getting results

Here's how you can retrieve results from an index named `my-index`:

```go
results, err := sitesearch.From(ctx).Search(ctx, "my-index", "your query", sitesearch.SearchOptions{})
if err != nil {
    return err
}
for _, hit := range results.Hits {
    fmt.Println(hit.Title(), hit.URLWithAnchor(), hit.Snippet())
}
```

Pass a request or a job's context so the package can access its application. An empty query returns `sitesearch.ErrNoQuery`. A configuration that has not built its first physical index returns no hits.

## Limiting results

The default limit is 20. Set `Limit` to a pointer to change it. A pointer to zero returns no hits, while preserving the total count. `Offset` skips matching hits.

```go
func limitedResults(ctx context.Context) (sitesearch.Results, error) {
	limit := 10
	return sitesearch.From(ctx).Search(ctx, "my-index", "your query", sitesearch.SearchOptions{
		Limit:  &limit,
		Offset: 20,
	})
}
```

`Results` contains `Hits`, `TotalCount`, `ProcessingTimeInMs`, `Limit` and `Offset`. Meilisearch's total count may be an estimate.

## Paginating results

Call `Paginate` with the page number and page size:

```go
func secondPage(ctx context.Context) (sitesearch.Page, error) {
	return sitesearch.From(ctx).Paginate(ctx, "my-index", "your query", 2, 20, nil)
}
```

Page numbers start at 1. `HasMore` tells you whether another page exists. `Hits` contains at most the requested page size.

## Deep linking to sections

Search results can link directly to a section of a page. When your HTML headings have `id` attributes, the indexer associates them with nearby text:

```html
<h2 id="installation">Installation</h2>
<p>To install the package, run...</p>

<h2 id="configuration">Configuration</h2>
<p>After installation, configure...</p>
```

Use `hit.URLWithAnchor()` to get the full URL including the fragment. If no anchor is available, it returns the base URL. The database driver combines the page's entries into one document and keeps the first nonempty anchor. Meilisearch and the array driver retain individual entries.

## Hit properties

`Title()` falls back from the page title to the first heading. `Snippet()` chooses the longest of the entry, description and first heading. `HighlightedSnippet()` returns that property's highlighted value when the driver supplies one. Highlight markers are `<em>` tags.

Treat indexed content as untrusted. Escape text before displaying it. If you render highlighted HTML, sanitize it and only allow the highlight tags your application needs.

`DateModified()` returns a nullable time. Custom properties are in `hit.Extra`, rather than dynamic top-level Go fields. Meilisearch's `_formatted` object is available in `hit.Formatted`, including nested formatted custom properties.

## Driver-specific parameters

`SearchOptions.Parameters` passes additional parameters to Meilisearch. The database and array drivers ignore it. Use it for options such as filters and sorting. Meilisearch must have the relevant filterable or sortable attributes configured first.
