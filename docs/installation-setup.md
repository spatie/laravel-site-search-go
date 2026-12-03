---
title: Installation and setup
weight: 4
---

You can install this package inside the Laravel Go application whose content needs to be indexed, or inside a dedicated Laravel Go application.

Add the module:

```sh
go get github.com/spatie/laravel-site-search-go@v0.1.0
```

## Register the package

Add the package explicitly in `bootstrap/app.go`. Installing the Go module alone does not activate it.

```go
import (
    sitesearch "github.com/spatie/laravel-site-search-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{sitesearch.New()},
    }
}
```

Keep your application's other options and database drivers in place.

## Run migrations

The package registers the migrations automatically. Run them with:

```sh
laravel migrate
```

Applications managing their own schema can set `cfg.WithoutMigrations = true`. The package exposes `migrations.All` for applications that register migrations separately. A separate database connection for documents needs the document table on that connection too.

## Configure the package

Configuration is Go code, not a published PHP configuration file. Pass callbacks to `New`:

```go
sitesearch.New(func(cfg *sitesearch.Config) {
    cfg.DefaultDriver = "database"
    cfg.IgnoreSelectors = []string{"[data-no-index]", "nav", "footer"}
})
```

`SITE_SEARCH_DRIVER` sets the default driver in the application's environment. Code callbacks run afterward. The service belongs to the application, so separate applications do not share in-memory indexes.

Use `cfg.Store` for custom configuration persistence, `cfg.Indexer` for custom HTML extraction and `cfg.Drivers` for custom search engines. Use `cfg.Profiles` to register [search profiles](basic-usage/using-a-search-profile.md). See [custom models and jobs](advanced-usage/creating-multiple-search-indexes.md#custom-models-and-jobs) for the model and worker replacement contracts.

Laravel Go v0.1.0 does not replace the first service returned by `ServicesOf` when you register another instance of the same type. Use these explicit configuration points instead.

## Configure queued crawls

The crawl command dispatches one job per enabled site. Set up your application's queue connection and run a worker:

```sh
laravel queue:work
```

For the database queue, register a migration with `Run: queue.CreateTables` from `go.laravel.com/queue`, then run `laravel migrate`. Queue tables belong to your application and are not created by this package. You can instead use `laravel site-search:crawl --sync` without a worker.

The default crawl timeout is five minutes. Change `cfg.CrawlTimeout` to allow longer crawls. Configure the queue's retry interval to exceed that timeout, and use a shared cache store when workers run in different processes. The package takes a per-configuration crawl lock. It prevents overlapping execution, but unlike PHP's unique jobs, it does not deduplicate jobs waiting in the queue.

To refresh indexes automatically, add this to your application's schedule:

```go
s.Command("site-search:crawl").Daily()
```

Run your application's scheduler as described in the Laravel Go scheduling guide. The package does not schedule crawls automatically.

## Search driver

The default driver uses your application's database for full-text search. See [Using the database driver](advanced-usage/using-the-database-driver.md).

For synonyms and custom ranking rules, use [the Meilisearch driver](advanced-usage/using-the-meilisearch-driver.md).
