---
title: Requirements
weight: 3
---

Laravel Site Search Go requires Go 1.27 or newer and `go.laravel.com v0.2.0` or newer.

The default database driver supports SQLite with FTS5, MySQL, MariaDB and PostgreSQL. Register the corresponding Laravel Go database driver in your application. No additional search service is required.

When using the Meilisearch driver, a running Meilisearch instance is also required. The package uses Laravel Go's HTTP client, so no Meilisearch SDK is needed.

Crawling uses the released `github.com/spatie/crawler-go v0.1.0` module. No PHP runtime or browser binary is needed. By default, the crawler reads server-rendered HTML and does not execute JavaScript.

Queued crawls require a configured Laravel Go queue connection and worker. Multiple worker processes must share the application's cache store for crawl locks to work across processes.
