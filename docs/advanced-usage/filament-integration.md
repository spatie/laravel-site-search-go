---
title: Filament integration
weight: 7
---

The PHP package provides a Filament resource for browsing search indexes and testing queries. Filament is a PHP framework and cannot run in Laravel Go, so this package does not include that integration.

Use `laravel site-search:list` to inspect your indexes. To build your own admin interface, use `sitesearch.From(ctx).Store.List(ctx)` to retrieve the configurations and `Service.Search` to test queries.
