---
title: Indexing your first site
weight: 2
---

On this page, you'll learn how to create an index, populate it by crawling your site, and retrieve results.

First, run this command to define a site that needs to be indexed:

```sh
laravel site-search:create-index
```

This command asks for a name for your index and the URL of your site. You can also pass them directly:

```sh
laravel site-search:create-index --name=my-index --url=https://example.com
```

After that, run this command to dispatch a job that crawls your site and puts the content in a search index:

```sh
laravel site-search:crawl
```

Make sure your queue worker is running. To crawl immediately in the command process instead, use `laravel site-search:crawl --sync`.

Finally, use the package service to query your index:

```go
func searchSite(ctx context.Context) error {
	results, err := sitesearch.From(ctx).Search(ctx, "my-index", "your query", sitesearch.SearchOptions{})
	if err != nil {
		return err
	}
	for _, hit := range results.Hits {
		fmt.Println(hit.Title(), hit.URLWithAnchor(), hit.Snippet())
	}
	return nil
}
```

Import the package as `sitesearch "github.com/spatie/laravel-site-search-go"`. Pass a Laravel request, job or command context. In a web handler, return `web.JSON(results)` or pass the hits to your application's view. Escape titles, URLs and snippets when rendering HTML. Highlighted snippets also need sanitization before being rendered as HTML.

You can also create and crawl a configuration from Go:

```go
func indexSite(ctx context.Context) error {
	service := sitesearch.From(ctx)
	site, err := service.CreateIndex(ctx, "my-index", "https://example.com")
	if err != nil {
		return err
	}
	return service.Crawl(ctx, site.ID)
}
```

The command crawls all enabled sites. `Crawl(ctx, id)` explicitly crawls that one configuration, even if its `Enabled` flag is false.
