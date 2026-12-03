---
title: Preventing content from being indexed
weight: 4
---

Your site probably displays information that should not be indexed, such as menus or footers. Or maybe entire pages do not need to be indexed.

## Using CSS selectors

Set `IgnoreSelectors` in your package configuration callback to specify elements that should not be indexed. By default, `nav` and elements with `data-no-index` are excluded. Links inside those elements are still followed.

```html
<nav>This menu is not indexed.</nav>
<h1>This is the H1</h1>
<p>This content is indexed.</p>
<div data-no-index>This will not be indexed.</div>
```

To also exclude footers:

```go
sitesearch.New(func(cfg *sitesearch.Config) {
    cfg.IgnoreSelectors = []string{"[data-no-index]", "nav", "footer"}
})
```

An empty non-nil slice disables the default selector exclusions.

## Using configuration

`IgnoreContentOnURLs` contains path patterns whose content should not be indexed. Links on these pages are still followed. `DoNotCrawlURLs` excludes matching paths from crawling altogether.

```go
cfg.IgnoreContentOnURLs = []string{"/archive/*", "/search"}
cfg.DoNotCrawlURLs = []string{"/private/*"}
```

Patterns match the complete URL path, not the host or query. `*` matches any number of characters, including slashes. `?` matches one character. Other characters are literal.

## Using headers

If a response contains a header listed in `DoNotIndexHeaders`, the page will not be indexed. The default is `site-search-do-not-index`. Header names are case-insensitive, and presence is enough, even if the value is `false`. Links are still followed.

## Query string handling

The default profile removes the query string from the URL passed to the indexer. Query-bearing URLs are still crawled and their links are followed. The database driver combines entries with the same normalized URL within one update batch. Repeated query variants can still produce separate documents across batches. Meilisearch and the array driver retain individual text entries. Normalized URLs are not a promise of document deduplication.

To preserve query strings, override `IndexerFor` in a [custom profile](using-a-search-profile.md) and return your indexer directly instead of using `DefaultProfile.IndexerFor`.

## Using a search profile

A search profile determines what pages get crawled and what content gets indexed. Learn more in [Using a search profile](using-a-search-profile.md).
