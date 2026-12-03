package sitesearch

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/str"
)

// MeiliSearchDriver waits for every write task before an index can be promoted.
type MeiliSearchDriver struct {
	client   *httpclient.Client
	settings map[string]any
}

func NewMeiliSearchDriver(endpoint, key string, settings map[string]any) (*MeiliSearchDriver, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("site search: invalid Meilisearch endpoint")
	}
	client := httpclient.BaseURL(strings.TrimRight(endpoint, "/")).AcceptJSON().Timeout(30 * time.Second).
		CheckRedirect(func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse })
	if key != "" {
		client = client.Token(key)
	}
	return &MeiliSearchDriver{client: client, settings: maps.Clone(settings)}, nil
}

func (d *MeiliSearchDriver) task(ctx context.Context, method, path string, body any) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	request := d.client
	if body != nil {
		request = request.JSON(body)
	}
	response, err := request.EnsureSuccessful().Send(ctx, method, path)
	if err != nil {
		return err
	}
	task, err := response.JSON[struct {
		UID *int `json:"taskUid"`
	}]()
	if err != nil {
		return err
	}
	if task.UID == nil {
		return fmt.Errorf("site search: Meilisearch did not return a task UID")
	}
	for {
		status, err := d.client.GetJSON[struct {
			Status string `json:"status"`
			Error  any    `json:"error"`
		}](ctx, fmt.Sprintf("/tasks/%d", *task.UID))
		if err != nil {
			return err
		}
		switch status.Status {
		case "succeeded":
			return nil
		case "failed", "canceled":
			return fmt.Errorf("site search: Meilisearch task %d %s: %v", *task.UID, status.Status, status.Error)
		case "enqueued", "processing":
		default:
			return fmt.Errorf("site search: unrecognized Meilisearch task status %q", status.Status)
		}
		timer := time.NewTimer(25 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (d *MeiliSearchDriver) CreateIndex(ctx context.Context, name string) error {
	if err := d.task(ctx, http.MethodPost, "/indexes", map[string]any{"uid": name, "primaryKey": "id"}); err != nil {
		return err
	}
	settings := map[string]any{"searchableAttributes": []string{"entry", "pageTitle", "h1", "description", "url", "extra"}}
	maps.Copy(settings, d.settings)
	return d.task(ctx, http.MethodPatch, "/indexes/"+url.PathEscape(name)+"/settings", settings)
}

func (d *MeiliSearchDriver) UpdateDocuments(ctx context.Context, name string, documents []Document) error {
	documents = append([]Document(nil), documents...)
	for i := range documents {
		if documents[i].ID == "" {
			documents[i].ID = str.UUID7()
		}
	}
	for len(documents) > 0 {
		count := min(1000, len(documents))
		if err := d.task(ctx, http.MethodPost, "/indexes/"+url.PathEscape(name)+"/documents", documents[:count]); err != nil {
			return err
		}
		documents = documents[count:]
	}
	return nil
}

func (d *MeiliSearchDriver) DeleteIndex(ctx context.Context, name string) error {
	response, err := d.client.Get(ctx, "/indexes/"+url.PathEscape(name))
	if err != nil {
		return err
	}
	if response.Status == http.StatusNotFound {
		return nil
	}
	if err := response.EnsureSuccessful(); err != nil {
		return err
	}
	return d.task(ctx, http.MethodDelete, "/indexes/"+url.PathEscape(name), nil)
}

func (d *MeiliSearchDriver) Search(ctx context.Context, name, query string, options SearchOptions) (Results, error) {
	limit, offset, err := options.bounds()
	if err != nil {
		return Results{}, err
	}
	parameters := map[string]any{"q": query, "limit": limit, "offset": offset, "attributesToHighlight": []string{"entry", "description"}}
	maps.Copy(parameters, options.Parameters)
	raw, err := d.client.JSON(parameters).PostJSON[struct {
		Hits               []Hit `json:"hits"`
		ProcessingTimeMs   int64 `json:"processingTimeMs"`
		EstimatedTotalHits int   `json:"estimatedTotalHits"`
		TotalHits          *int  `json:"totalHits"`
		Limit              int   `json:"limit"`
		Offset             int   `json:"offset"`
	}](ctx, "/indexes/"+url.PathEscape(name)+"/search")
	if err != nil {
		return Results{}, err
	}
	total := raw.EstimatedTotalHits
	if raw.TotalHits != nil {
		total = *raw.TotalHits
	}
	return Results{Hits: raw.Hits, ProcessingTimeInMs: raw.ProcessingTimeMs, TotalCount: total, Limit: raw.Limit, Offset: raw.Offset}, nil
}

func (d *MeiliSearchDriver) AllIndexNames(ctx context.Context) ([]string, error) {
	names := []string{}
	for offset := 0; ; offset += 1000 {
		page, err := d.client.QueryParam("limit", "1000").QueryParam("offset", fmt.Sprint(offset)).GetJSON[struct {
			Results []struct {
				UID string `json:"uid"`
			} `json:"results"`
			Total int `json:"total"`
		}](ctx, "/indexes")
		if err != nil {
			return nil, err
		}
		for _, index := range page.Results {
			names = append(names, index.UID)
		}
		if len(names) >= page.Total || len(page.Results) == 0 {
			return names, nil
		}
	}
}

func (d *MeiliSearchDriver) DocumentCount(ctx context.Context, name string) (int, error) {
	stats, err := d.client.GetJSON[struct {
		Count int `json:"numberOfDocuments"`
	}](ctx, "/indexes/"+url.PathEscape(name)+"/stats")
	return stats.Count, err
}

func (d *MeiliSearchDriver) IsProcessing(ctx context.Context, name string) (bool, error) {
	stats, err := d.client.GetJSON[struct {
		IsIndexing bool `json:"isIndexing"`
	}](ctx, "/indexes/"+url.PathEscape(name)+"/stats")
	return stats.IsIndexing, err
}

func (d *MeiliSearchDriver) FinalizeIndex(ctx context.Context, _ string) error { return ctx.Err() }
