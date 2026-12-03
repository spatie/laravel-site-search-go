package sitesearch

import (
	"errors"
	"strings"
	"time"
)

var ErrNoQuery = errors.New("site search: no query set")

// Document is one searchable entry. Extra contains application-defined properties.
type Document struct {
	ID                    string         `json:"id"`
	URL                   string         `json:"url"`
	Anchor                string         `json:"anchor"`
	PageTitle             string         `json:"pageTitle"`
	H1                    string         `json:"h1"`
	Entry                 string         `json:"entry"`
	Description           string         `json:"description"`
	DateModifiedTimestamp *int64         `json:"date_modified_timestamp"`
	Extra                 map[string]any `json:"extra"`
}

// Hit is a document returned by a driver, with optional highlighted fields.
type Hit struct {
	Document
	Formatted map[string]any `json:"_formatted"`
}

func (h Hit) Title() string {
	if h.PageTitle != "" {
		return h.PageTitle
	}
	return h.H1
}

func (h Hit) snippetProperty() string {
	key, longest := "entry", len(h.Entry)
	if len(h.Description) >= longest && h.Description != "" {
		key, longest = "description", len(h.Description)
	}
	if len(h.H1) >= longest && h.H1 != "" {
		key = "h1"
	}
	return key
}

func (h Hit) Snippet() string {
	switch h.snippetProperty() {
	case "description":
		return h.Description
	case "h1":
		return h.H1
	default:
		return h.Entry
	}
}

func (h Hit) HighlightedSnippet() string {
	snippet, _ := h.Formatted[h.snippetProperty()].(string)
	return snippet
}

func (h Hit) URLWithAnchor() string {
	if h.Anchor == "" {
		return h.URL
	}
	base, _, _ := strings.Cut(h.URL, "#")
	return base + "#" + h.Anchor
}

func (h Hit) DateModified() *time.Time {
	if h.DateModifiedTimestamp == nil {
		return nil
	}
	t := time.Unix(*h.DateModifiedTimestamp, 0)
	return &t
}

type Results struct {
	Hits               []Hit `json:"hits"`
	ProcessingTimeInMs int64 `json:"processingTimeInMs"`
	TotalCount         int   `json:"totalCount"`
	Limit              int   `json:"limit"`
	Offset             int   `json:"offset"`
}

// SearchOptions uses nil Limit for the default of 20. A pointer to zero returns no hits.
type SearchOptions struct {
	Limit      *int
	Offset     int
	Parameters map[string]any
}

func (o SearchOptions) bounds() (int, int, error) {
	limit := 20
	if o.Limit != nil {
		limit = *o.Limit
	}
	if limit < 0 || o.Offset < 0 {
		return 0, 0, errors.New("site search: limit and offset must not be negative")
	}
	return limit, o.Offset, nil
}

type Page struct {
	Results
	Number  int  `json:"number"`
	HasMore bool `json:"hasMore"`
}
