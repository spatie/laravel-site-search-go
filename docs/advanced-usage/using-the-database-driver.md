---
title: Using the database driver
weight: 5
---

The database driver is the default driver. It stores search documents in your application's database and uses the database's native full-text search capabilities. SQLite FTS5, MySQL and MariaDB FULLTEXT, and PostgreSQL text search are supported.

## How it works

All documents are stored in `site_search_documents`. Each document has an `index_name`, allowing multiple search indexes to coexist in the same table.

Full-text search infrastructure is created automatically when a physical index is created. The table migration is database-agnostic. The database account needs permission to create the full-text indexes and, for SQLite, the virtual table and triggers.

### Database-specific behavior

SQLite uses FTS5 virtual tables with Porter stemming and Unicode support. BM25 ranking weights matches in entries and descriptions higher than URL matches. SQLite generates highlighted snippets with FTS5.

MySQL and MariaDB use FULLTEXT indexes with boolean mode search. Highlighting is done in Go after the query. These engines do not provide English stemming. Stop words and minimum word lengths follow your server's FULLTEXT configuration. InnoDB full-text search sees committed documents, so commit writes before searching from another connection.

PostgreSQL uses weighted English text-search vectors and a GIN expression index. `ts_rank` ranks results and `ts_headline` highlights them.

### Search features

All supported databases provide prefix matching, relevance ranking and highlighted snippets with matching terms wrapped in `<em>` tags. SQLite and PostgreSQL also provide English stemming.

The database driver consolidates the entries for a URL within each update batch. The resulting document keeps the first nonempty anchor. See [Retrieving results](../basic-usage/retrieving-results.md#deep-linking-to-sections).

Extra properties are stored and returned, but the database's full-text index searches the standard text fields, not arbitrary JSON properties.

## Using a different database connection

By default, the driver uses your application's default database connection. Set `database.connection` in a saved configuration's `Extra` to select a named Laravel connection:

```json
{"database": {"connection": "search"}}
```

Create the document table on that connection before indexing. The package's automatic migrations run on the default connection. This lets you store search data separately from application data.

## Differences from the Meilisearch driver

- No external search service is required.
- Synonyms and custom ranking rules are not supported.
- Indexing is synchronous.
- All entries for one URL in an update batch become one document.
