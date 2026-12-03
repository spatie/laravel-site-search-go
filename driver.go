package sitesearch

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"go.laravel.com/str"
)

// Driver stores and searches physical indexes. Methods must be safe for concurrent use.
type Driver interface {
	CreateIndex(context.Context, string) error
	UpdateDocuments(context.Context, string, []Document) error
	DeleteIndex(context.Context, string) error
	Search(context.Context, string, string, SearchOptions) (Results, error)
	AllIndexNames(context.Context) ([]string, error)
	DocumentCount(context.Context, string) (int, error)
	IsProcessing(context.Context, string) (bool, error)
	FinalizeIndex(context.Context, string) error
}

// ArrayDriver keeps entries in memory, primarily for testing.
type ArrayDriver struct {
	mu      sync.RWMutex
	indexes map[string][]Document
}

func NewArrayDriver() *ArrayDriver { return &ArrayDriver{indexes: make(map[string][]Document)} }

func (d *ArrayDriver) CreateIndex(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.indexes[name] = nil
	return nil
}

func (d *ArrayDriver) UpdateDocuments(ctx context.Context, name string, documents []Document) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, document := range documents {
		if document.ID == "" {
			document.ID = str.UUID7()
		}
		index := slices.IndexFunc(d.indexes[name], func(existing Document) bool { return existing.ID == document.ID })
		if index >= 0 {
			d.indexes[name][index] = document
		} else {
			d.indexes[name] = append(d.indexes[name], document)
		}
	}
	return nil
}

func (d *ArrayDriver) DeleteIndex(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.indexes, name)
	return nil
}

func (d *ArrayDriver) Search(ctx context.Context, name, query string, options SearchOptions) (Results, error) {
	if err := ctx.Err(); err != nil {
		return Results{}, err
	}
	limit, offset, err := options.bounds()
	if err != nil {
		return Results{}, err
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	hits := []Hit{}
	for _, document := range d.indexes[name] {
		text := strings.Join([]string{document.URL, document.Anchor, document.PageTitle, document.H1, document.Entry, document.Description, fmt.Sprint(document.Extra)}, " ")
		if strings.Contains(strings.ToLower(text), strings.ToLower(query)) {
			hits = append(hits, Hit{Document: document})
		}
	}
	total := len(hits)
	start := min(offset, total)
	return Results{Hits: hits[start : start+min(limit, total-start)], TotalCount: total, Limit: limit, Offset: offset}, nil
}

func (d *ArrayDriver) AllIndexNames(ctx context.Context) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	names := make([]string, 0, len(d.indexes))
	for name := range d.indexes {
		names = append(names, name)
	}
	slices.Sort(names)
	return names, nil
}

func (d *ArrayDriver) DocumentCount(ctx context.Context, name string) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.indexes[name]), nil
}

func (d *ArrayDriver) IsProcessing(ctx context.Context, _ string) (bool, error) {
	return false, ctx.Err()
}
func (d *ArrayDriver) FinalizeIndex(ctx context.Context, _ string) error { return ctx.Err() }
