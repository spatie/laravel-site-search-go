---
title: Testing
weight: 90
---

You can run the tests with:

```sh
go test -race ./...
```

The default tests use SQLite and local HTTP servers. To also test against PostgreSQL or MariaDB, set `SITE_SEARCH_TEST_DATABASE_URL` to a disposable database. The test user needs permission to create and drop test databases. Use `mariadb://` for MariaDB URLs.

Set `SITE_SEARCH_TEST_MEILISEARCH_URL` to a disposable Meilisearch instance without authentication to enable the Meilisearch tests. The tests create and delete an index.
