---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

Run `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...` for additional correctness and idiomatic Go checks.

The default tests use real SQLite FTS5, an isolated Laravel Go application and Laravel's HTTP fake. They cover search results, pagination, document updates, cancellation, HTML extraction and a custom configuration model through the public service and commands.

Crawl tests serve a real local HTTP site. They verify robots.txt, content and crawl exclusions, followed links, query normalization, replacement indexes, failure recovery and overlapping-crawl locks. A custom model, job and profile also run through the real database queue worker.

## Real search services

Set `SITE_SEARCH_TEST_DATABASE_URL` to a disposable PostgreSQL or MariaDB database. The test user needs permission to create and drop isolated test databases. MariaDB URLs use the `mariadb://` scheme, not `mysql://`.

Set `SITE_SEARCH_TEST_MEILISEARCH_URL` to a disposable Meilisearch instance without authentication to enable the real server test. The test creates and deletes a uniquely named index and verifies settings, synonyms, custom properties, document counts and deletion.

CI includes real PostgreSQL, MariaDB and Meilisearch services in addition to the Linux, macOS and Windows SQLite test matrix.
