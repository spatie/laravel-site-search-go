package sitesearch

import (
	"context"
	"flag"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/console"
)

type CreateIndexCommand struct{ name, url string }

func (*CreateIndexCommand) Name() string        { return "site-search:create-index" }
func (*CreateIndexCommand) Description() string { return "Create a saved site search configuration" }

func (c *CreateIndexCommand) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.name, "name", "", "Name of the search index")
	flags.StringVar(&c.url, "url", "", "URL to crawl")
}

func (c *CreateIndexCommand) Run(ctx context.Context, output *console.Console) error {
	name, url := c.name, c.url
	var err error
	if name == "" {
		name, err = output.Ask(ctx, "What should your index be named?", console.Required())
		if err != nil {
			return err
		}
	}
	if url == "" {
		url, err = output.Ask(ctx, "Which URL should be crawled to fill this index?", console.Required(), console.Validate(func(value string) error {
			return validateSite(name, value)
		}))
		if err != nil {
			return err
		}
	}
	if _, err := From(ctx).CreateIndex(ctx, name, url); err != nil {
		return err
	}
	output.Success("Your index has been created.")
	output.Line("Run laravel site-search:crawl to fill your index.")
	return nil
}

type CrawlCommand struct{ synchronous bool }

func (*CrawlCommand) Name() string { return "site-search:crawl" }
func (*CrawlCommand) Description() string {
	return "Crawl enabled sites and replace their search indexes"
}
func (c *CrawlCommand) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&c.synchronous, "sync", false, "Wait for each crawl in this process")
}
func (c *CrawlCommand) Run(ctx context.Context, output *console.Console) error {
	if err := From(ctx).CrawlAll(ctx, c.synchronous); err != nil {
		return err
	}
	output.Success("All crawl jobs dispatched.")
	return nil
}

type ListCommand struct{}

func (*ListCommand) Name() string        { return "site-search:list" }
func (*ListCommand) Description() string { return "List search indexes and their crawl status" }

func (*ListCommand) Run(ctx context.Context, output *console.Console) error {
	service := From(ctx)
	sites, err := service.Store.List(ctx)
	if err != nil {
		return err
	}
	if len(sites) == 0 {
		output.Warn("Run site-search:create-index to create your first index.")
	}
	rows := make([][]string, 0, len(sites))
	for _, site := range sites {
		status, documents := "Waiting on first crawl", ""
		if site.IndexName != "" {
			driver, err := service.DriverFor(site)
			if err != nil {
				return err
			}
			processing, err := driver.IsProcessing(ctx, site.IndexName)
			if err != nil {
				return fmt.Errorf("site search: read status for %q: %w", site.Name, err)
			}
			count, err := driver.DocumentCount(ctx, site.IndexName)
			if err != nil {
				return fmt.Errorf("site search: count documents for %q: %w", site.Name, err)
			}
			documents, status = strconv.Itoa(count), "OK"
			if processing {
				status = "Processing"
			}
		}
		if site.PendingIndexName != "" {
			status = "Crawling"
		}
		ended := ""
		if site.CrawlingEndedAt != nil {
			ended = site.CrawlingEndedAt.Format(time.RFC3339)
		}
		rows = append(rows, []string{site.Name, site.CrawlURL, site.IndexName, status,
			strconv.Itoa(site.NumberOfURLsIndexed), strconv.Itoa(site.URLsFound), strconv.Itoa(site.URLsFailed), site.FinishReason, documents, ended})
	}
	output.Table([]string{"Name", "Crawl URL", "Real index name", "Status", "Indexed URLs", "URLs found", "Failed", "Crawl status", "Documents", "Latest crawl ended at"}, rows)
	return nil
}
