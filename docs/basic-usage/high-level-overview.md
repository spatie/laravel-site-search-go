---
title: High level overview
weight: 1
---

This package will crawl your entire site and put the content in a search index. This way, the entire content of your site is searchable. Think of it as a private Google search index.

The package supports two persistent search drivers, Database and Meilisearch. The search and indexing API is the same regardless of which driver you use.

The configuration for each site is saved in the `site_search_configs` table. Run [`site-search:create-index`](indexing-your-first-site.md) or call `Service.CreateIndex` to create it. A custom Store can use another model or table.

Next, fill the search index by executing [the crawl command](indexing-your-first-site.md). Before crawling, the package cleans up old indexes belonging to that configuration, while keeping its current index. It creates an empty index and saves its name in `PendingIndexName`.

A [search profile](using-a-search-profile.md) determines which pages get crawled and indexed. An [indexer](../advanced-usage/using-a-custom-indexer.md) transforms HTML into searchable documents. Multiple concurrent connections speed up crawling.

After the site has been crawled, the old index is replaced by the newly built one.
If the crawl fails before that replacement, the old index remains searchable.
