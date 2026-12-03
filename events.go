package sitesearch

import "github.com/spatie/crawler-go"

type IndexingStarted struct{ Site SiteSearchConfig }
type NewIndexCreated struct {
	Site      SiteSearchConfig
	IndexName string
}
type IndexedURL struct {
	Site     SiteSearchConfig
	URL      string
	Response *crawler.Response
	Progress crawler.Progress
}
type FailedToCrawlURL struct {
	Site     SiteSearchConfig
	Failure  crawler.Failure
	Progress crawler.Progress
}
type CrawlFinished struct {
	Site     SiteSearchConfig
	Reason   crawler.FinishReason
	Progress crawler.Progress
}
type IndexingEnded struct{ Site SiteSearchConfig }
