---
title: High level overview
weight: 1
---

This package will crawl your entire site and put the content in a search index. This way, the entire content of your site is searchable. Think of it as a private Google search index.

The package supports two persistent search drivers, Database and Meilisearch. The search and indexing API is the same regardless of which driver you use.

The configuration for each site is saved in the `site_search_configs` table. Run [`site-search:create-index`](indexing-your-first-site.md) or call `Service.CreateIndex` to create it. A custom Store can use another model or table.

Next, fill the search index by executing the crawl command. Before crawling, the package cleans up orphan indexes belonging to that configuration, while keeping its current index. It creates an empty index and saves its name in `PendingIndexName`. Physical names begin with the configuration ID and `IndexBaseName` so cleanup cannot delete another configuration's indexes.

A [search profile](using-a-search-profile.md) determines which pages get crawled and indexed. An [indexer](../advanced-usage/using-a-custom-indexer.md) transforms HTML into searchable documents. Multiple concurrent connections speed up crawling.

After crawling and finalization succeed, the package saves the new active index name and then deletes the old index. Search requests keep using the old index until that save succeeds.

Indexer errors, driver errors, listener errors or cancellation before promotion preserve the old active index. The failed replacement is cleaned up and the finish reason becomes `interrupted`. If no pages can be indexed and there were crawl failures, the old index is also preserved. Individual failed URLs do not prevent an otherwise usable crawl from being promoted.

Cleanup errors are returned to the caller. If the database itself cannot save the failure status, the pending index may remain. A later crawl cleans it up before rebuilding. An error deleting the old index after promotion does not undo the new active index.
