---
title: Building an admin integration
weight: 7
---

The PHP package documents a Filament resource for browsing search indexes and testing queries. Filament is a PHP UI framework and cannot run inside a Laravel Go application. This Go package does not ship an admin interface.

You can build an equivalent in your application's frontend. Load configurations with `sitesearch.From(ctx).Store.List(ctx)`, obtain a configuration's driver with `DriverFor`, and use its `DocumentCount` and `IsProcessing` methods to show index status. `Service.Search` returns results suitable for a JSON response.

Show these states separately:

- An empty `IndexName` means the site is waiting for its first successful crawl.
- A nonempty `PendingIndexName` means a replacement is being built.
- `IsProcessing` reports backend work on a physical index.
- Driver errors should be shown as errors, not as zero documents or a healthy index.

The configuration also exposes the last crawl's counters, timestamps and finish reason. The built-in `site-search:list` command is available without an admin frontend.

Authenticate and authorize admin routes in your application. Treat indexed content as untrusted when rendering search results, and sanitize highlighted snippets before allowing them as HTML.
