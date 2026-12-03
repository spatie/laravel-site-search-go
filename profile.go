package sitesearch

import (
	"context"
	"net/url"
	"regexp"
	"strings"

	"github.com/spatie/crawler-go"
)

type Profile interface {
	ShouldCrawl(string) bool
	ShouldIndex(*crawler.Response) bool
	IndexerFor(*crawler.Response) Indexer
	ConfigureCrawler(*crawler.Config)
}

type ProfileFactory func(SiteSearchConfig) (Profile, error)

type DefaultProfile struct {
	PageIndexer         Indexer
	IgnoreContentOnURLs []string
	DoNotIndexHeaders   []string
}

func (DefaultProfile) ShouldCrawl(string) bool          { return true }
func (DefaultProfile) ConfigureCrawler(*crawler.Config) {}
func (p DefaultProfile) IndexerFor(*crawler.Response) Indexer {
	indexer := p.PageIndexer
	if indexer == nil {
		indexer = DefaultIndexer{}
	}
	return IndexerFunc(func(ctx context.Context, rawURL string, body []byte) (*IndexedPage, error) {
		cleanURL, _, _ := strings.Cut(rawURL, "?")
		return indexer.Index(ctx, cleanURL, body)
	})
}

func (p DefaultProfile) ShouldIndex(response *crawler.Response) bool {
	if response.Status != 200 || matchesPath(p.IgnoreContentOnURLs, response.URL) {
		return false
	}
	headers := p.DoNotIndexHeaders
	if headers == nil {
		headers = []string{"site-search-do-not-index"}
	}
	for key := range response.Header {
		for _, excluded := range headers {
			if strings.EqualFold(key, excluded) {
				return false
			}
		}
	}
	return true
}

func matchesPath(patterns []string, rawURL string) bool {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	for _, pattern := range patterns {
		expression := regexp.QuoteMeta(pattern)
		expression = strings.ReplaceAll(expression, `\*`, `.*`)
		expression = strings.ReplaceAll(expression, `\?`, `.`)
		if regexp.MustCompile("^" + expression + "$").MatchString(parsed.Path) {
			return true
		}
	}
	return false
}
