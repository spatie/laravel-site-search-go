package sitesearch

import (
	"context"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/andybalholm/cascadia"
	"go.laravel.com/date"
	"golang.org/x/net/html"
)

type Entry struct {
	Text   string
	Anchor string
}

// IndexedPage is the output of an Indexer. A nil page skips indexing.
type IndexedPage struct {
	Document
	Entries []Entry
}

// Indexer converts HTML into searchable properties and entries.
type Indexer interface {
	Index(context.Context, string, []byte) (*IndexedPage, error)
}

type IndexerFunc func(context.Context, string, []byte) (*IndexedPage, error)

func (f IndexerFunc) Index(ctx context.Context, url string, body []byte) (*IndexedPage, error) {
	return f(ctx, url, body)
}

// DefaultIndexer removes selected content and associates text with the most recent heading ID.
type DefaultIndexer struct {
	IgnoreSelectors []string
}

var pathEntry = regexp.MustCompile(`^[./][\w./\\-]`)

func (i DefaultIndexer) Index(ctx context.Context, url string, body []byte) (*IndexedPage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	dom, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}
	description, _ := dom.Find(`meta[name="description"]`).First().Attr("content")
	modified := date.Now(ctx).Unix()
	page := &IndexedPage{Document: Document{URL: url, PageTitle: strings.TrimSpace(dom.Find("title").First().Text()), H1: strings.TrimSpace(dom.Find("h1").First().Text()), Description: strings.Join(strings.Fields(description), " "), DateModifiedTimestamp: &modified}}
	selectors := i.IgnoreSelectors
	if selectors == nil {
		selectors = []string{"[data-no-index]", "nav"}
	}
	for _, selector := range selectors {
		compiled, err := cascadia.Compile(selector)
		if err != nil {
			return nil, err
		}
		dom.FindMatcher(compiled).Remove()
	}
	anchor := ""
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.ElementNode && len(node.Data) == 2 && node.Data[0] == 'h' && node.Data[1] >= '1' && node.Data[1] <= '6' {
			anchor = ""
			for _, attribute := range node.Attr {
				if attribute.Key == "id" {
					anchor = attribute.Val
				}
			}
		}
		if node.Type == html.TextNode {
			for _, line := range strings.Split(strings.TrimSpace(node.Data), "\n") {
				line = strings.TrimSpace(line)
				if len(line) > 3 && !strings.HasPrefix(line, `{"`) && !pathEntry.MatchString(line) {
					page.Entries = append(page.Entries, Entry{Text: line, Anchor: anchor})
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	dom.Find("body").Each(func(_ int, selection *goquery.Selection) {
		for _, node := range selection.Nodes {
			walk(node)
		}
	})
	return page, nil
}
