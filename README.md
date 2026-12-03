# A site search engine for Laravel Go

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-site-search-go?style=flat-square)](https://github.com/spatie/laravel-site-search-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-site-search-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-site-search-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-site-search-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-site-search-go)

Create a full-text search index from website content in Laravel Go. The database driver uses SQLite FTS5, MySQL FULLTEXT or PostgreSQL text search without a separate search service. The Meilisearch driver adds synonyms and custom ranking rules.

This is the Go port of [Laravel Site Search](https://github.com/spatie/laravel-site-search). Crawling uses [Crawler Go](https://github.com/spatie/crawler-go), including robots.txt support and concurrent requests. Models, crawl jobs, profiles, indexers and search drivers can be replaced.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-site-search-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-site-search-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer:

```sh
go get github.com/spatie/laravel-site-search-go@v0.1.0
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    sitesearch "github.com/spatie/laravel-site-search-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{ sitesearch.New() },
    }
}
```

This package requires Laravel Go `go.laravel.com v0.1.0`.

Run `laravel migrate` to create the configuration and document tables. The package registers its migrations automatically.

## Usage

Define a site and build its first index:

```sh
laravel site-search:create-index --name=my-index --url=https://example.com
laravel site-search:crawl --sync
```

Without `--sync`, the crawl command dispatches a job for each enabled site. Configure a queue connection and run `laravel queue:work` to process queued crawls. The old index remains searchable while its replacement is built.

```go
func search(r *web.Request) *web.Response {
	results, err := sitesearch.From(r).Search(r, "my-index", "your query", sitesearch.SearchOptions{})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(results)
}
```

`r` is the handler's `*web.Request` from `go.laravel.com/web`. From a job or listener, pass its `context.Context` instead. `SearchOptions` defaults to 20 results. `Paginate` returns a page with `HasMore`.

Set `SITE_SEARCH_DRIVER` to `database`, `meilisearch` or `array`. Configuration callbacks passed to `New` run after environment defaults. Supply your own `Store`, `CrawlJob`, `Profiles`, `Indexer` or driver factories to replace those implementations.

## Documentation

Read the [documentation](https://spatie.be/docs/laravel-site-search-go/v1/introduction), also available in [docs](docs/introduction.md).

## Testing

```sh
go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
go test -race ./...
```

Set `SITE_SEARCH_TEST_DATABASE_URL` to run the database contract against PostgreSQL or MariaDB instead of SQLite. Set `SITE_SEARCH_TEST_MEILISEARCH_URL` to include the real Meilisearch integration test. These must point to disposable test services.

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-site-search-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
