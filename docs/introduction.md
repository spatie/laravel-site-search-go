---
title: Introduction
weight: 1
---

This package brings website-content search to Laravel Go. What gets indexed can be customized. You can add any [custom property](advanced-usage/indexing-extra-properties.md) that you want.

The package crawls your site, extracts its HTML content and builds a replacement index without taking the existing index offline. [Get started by indexing your first site](basic-usage/indexing-your-first-site.md).

Two search drivers are available for persistent indexes:

- Database (default) uses your application's database for full-text search. It supports SQLite FTS5, MySQL FULLTEXT and PostgreSQL text search. No external search service is required.
- Meilisearch supports [synonyms](advanced-usage/using-the-meilisearch-driver.md#customizing-index-settings) and other advanced Meilisearch features. It requires a running Meilisearch instance.

An in-memory array driver is also available for tests.

## How does this package differ from model search?

Laravel Go's model search indexes structured model properties. For example, a product model can expose its name and description as searchable fields.

Site Search indexes HTML content instead. Its indexer extracts titles, descriptions and text from pages, without requiring a model for each page.

## How does this package differ from Algolia Docsearch?

[Algolia Docsearch](https://docsearch.algolia.com/) adds search capabilities to open-source documentation.

Site Search may be used to index non-open-source content as well. Where Docsearch makes assumptions about the content structure, the default indexer makes a best effort to extract text from HTML. You can [replace that indexer](advanced-usage/using-a-custom-indexer.md) for your content.
