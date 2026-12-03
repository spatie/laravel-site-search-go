---
title: Using the Meilisearch driver
weight: 6
---

The Meilisearch driver supports synonyms and custom ranking rules. It requires a running Meilisearch instance.

## Setting up the Meilisearch driver

Set the package's default driver:

```go
sitesearch.New(func(cfg *sitesearch.Config) {
	cfg.DefaultDriver = "meilisearch"
})
```

You can also set `SITE_SEARCH_DRIVER=meilisearch` in your application's environment, or set a saved configuration's `Driver` field to `meilisearch` for one index.

See [the Meilisearch installation docs](https://www.meilisearch.com/docs/learn/getting_started/installation) to install the server.

The driver waits for Meilisearch to finish indexing before making the new index searchable.

## Authenticating requests

Meilisearch exposes its API on port 7700 by default. Keep that port private or use [Meilisearch authentication](https://www.meilisearch.com/docs/learn/security/basic_security).

Set `meilisearch.apiKey` in the saved configuration's `Extra`:

```json
{"meilisearch": {"apiKey": "your-api-key"}}
```

Use a key with index, task, settings and document permissions. Do not expose it to browsers.

## Customizing the connection URL

The default URL is `http://127.0.0.1:7700`. Set `meilisearch.url` in `Extra` to change it:

```json
{"meilisearch": {"url": "https://search.example.com:7700"}}
```

Use an HTTP or HTTPS URL without embedded credentials, a query string or a fragment.

## Customizing index settings

A Meilisearch index has [settings](https://www.meilisearch.com/docs/learn/configuration/settings) for searchable fields, ranking rules and synonyms. Set `meilisearch.indexSettings` in `Extra`. These settings are applied when a new physical index is created.

To search only URLs and descriptions:

```json
{
    "meilisearch": {
        "indexSettings": {
            "searchableAttributes": ["url", "description"]
        }
    }
}
```

To add a synonym for the word computer:

```json
{
    "meilisearch": {
        "indexSettings": {
            "synonyms": {"Macintosh": ["computer"]}
        }
    }
}
```

Custom properties live under the `extra` object in Go documents. That object is searchable by default. Use nested attribute names such as `extra.authorName` when configuring filters or searchable fields.
