---
title: Introduction
weight: 1
---

This package can crawl and index one or more sites. You can think of it as a private Google search. What gets crawled and indexed can be highly customized. You can add any [custom property](advanced-usage/indexing-extra-properties.md) that you want.

Two search drivers are available for persistent indexes:

- Database (default) uses your application's database for full-text search. It supports SQLite FTS5, MySQL FULLTEXT and PostgreSQL text search. No external search service is required.
- Meilisearch supports [synonyms](advanced-usage/using-the-meilisearch-driver.md#customizing-index-settings) and other advanced Meilisearch features. It requires a running Meilisearch instance.

When crawling your site, multiple concurrent connections are used to speed up the crawling process.

## How does this package differ from model search?

Laravel Go's model search indexes structured model properties. For example, a product model can expose its name and description as searchable fields.

Our package is not tied to models. Like Google, it will crawl your entire site and index all content that is there.

## How does this package differ from Algolia Docsearch?

[Algolia Docsearch](https://docsearch.algolia.com/) adds search capabilities to open-source documentation.

Our package may be used to index non-open-source content as well. Where Docsearch makes basic assumptions on how the content is structured, our package tries to make a best effort to index all kinds of content.
