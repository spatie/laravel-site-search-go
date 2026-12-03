---
title: Listing indexes
weight: 7
---

You can list all configured search indexes using this command:

```sh
laravel site-search:list
```

The status column shows `Waiting on first crawl`, `Crawling`, `Processing` or `OK`. Driver connection errors cause the command to fail rather than reporting an index as healthy.

The table includes the number of indexed URLs, discovered URLs, failed URLs, the crawl finish reason, the number of documents and the latest crawl end time. Meilisearch can have several entries for one page. The database driver consolidates a page's entries into one document.

Run `site-search:crawl --sync` to populate the status immediately, or let your queue worker process the crawl jobs.
