package sitesearch_test

import (
	"context"
	"fmt"
	"log"

	sitesearch "github.com/spatie/laravel-site-search-go"
)

func ExampleArrayDriver_Search() {
	ctx := context.Background()
	driver := sitesearch.NewArrayDriver()
	if err := driver.CreateIndex(ctx, "docs"); err != nil {
		log.Fatal(err)
	}
	if err := driver.UpdateDocuments(ctx, "docs", []sitesearch.Document{{
		ID: "installation", URL: "https://example.com/docs", Anchor: "installation",
		PageTitle: "My documentation", Entry: "Install the Laravel package",
	}}); err != nil {
		log.Fatal(err)
	}
	results, err := driver.Search(ctx, "docs", "Laravel", sitesearch.SearchOptions{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(results.Hits[0].Title())
	fmt.Println(results.Hits[0].URLWithAnchor())
	// Output:
	// My documentation
	// https://example.com/docs#installation
}
