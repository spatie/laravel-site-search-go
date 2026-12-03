// Package migrations contains the Site Search tables.
package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

var All = []db.Migration{
	{Name: "2026_12_02_230000_create_site_search_configs", Run: createConfigs},
	{Name: "2026_12_02_230001_create_site_search_documents", Run: createDocuments},
}

func createConfigs(ctx context.Context) error {
	return schema.Create(ctx, "site_search_configs", func(t *schema.Blueprint) {
		t.ID()
		t.String("name").Unique()
		t.Text("crawl_url")
		t.String("index_base_name")
		t.Boolean("enabled")
		t.String("driver")
		t.String("profile")
		t.JSON("extra")
		t.String("index_name")
		t.String("pending_index_name")
		t.Integer("number_of_urls_indexed")
		t.Integer("urls_found")
		t.Integer("urls_failed")
		t.Text("finish_reason")
		t.Timestamp("crawling_started_at").Nullable()
		t.Timestamp("crawling_ended_at").Nullable()
		t.Timestamps()
	})
}

func createDocuments(ctx context.Context) error {
	return schema.Create(ctx, "site_search_documents", func(t *schema.Blueprint) {
		t.ID()
		t.String("index_name").Index()
		t.String("document_id")
		t.Text("url")
		t.Text("anchor")
		t.Text("page_title")
		t.Text("h1")
		t.LongText("entry")
		t.Text("description")
		t.BigInteger("date_modified_timestamp").Nullable()
		t.JSON("extra")
		t.Unique("index_name", "document_id")
	})
}
