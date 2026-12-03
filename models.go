package sitesearch

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// SiteSearchConfig is a saved logical index and its latest crawl status.
type SiteSearchConfig struct {
	ID                  int64                   `json:"id"`
	Name                string                  `json:"name"`
	CrawlURL            string                  `json:"crawl_url" db:"crawl_url"`
	IndexBaseName       string                  `json:"index_base_name"`
	Enabled             bool                    `json:"enabled"`
	Driver              string                  `json:"driver"`
	Profile             string                  `json:"profile"`
	Extra               db.JSON[map[string]any] `json:"extra"`
	IndexName           string                  `json:"index_name"`
	PendingIndexName    string                  `json:"pending_index_name"`
	NumberOfURLsIndexed int                     `json:"number_of_urls_indexed" db:"number_of_urls_indexed"`
	URLsFound           int                     `json:"urls_found" db:"urls_found"`
	URLsFailed          int                     `json:"urls_failed" db:"urls_failed"`
	FinishReason        string                  `json:"finish_reason"`
	CrawlingStartedAt   *time.Time              `json:"crawling_started_at"`
	CrawlingEndedAt     *time.Time              `json:"crawling_ended_at"`
	CreatedAt           time.Time               `json:"created_at"`
	UpdatedAt           time.Time               `json:"updated_at"`
}

func (SiteSearchConfig) TableName() string { return "site_search_configs" }

// Store is the model customization boundary. All creation, lookup, jobs and
// status writes use this store. Adapters may preserve additional model fields.
type Store interface {
	Create(context.Context, *SiteSearchConfig) error
	Find(context.Context, int64) (SiteSearchConfig, error)
	FindByName(context.Context, string) (SiteSearchConfig, error)
	List(context.Context) ([]SiteSearchConfig, error)
	Save(context.Context, *SiteSearchConfig) error
}

type ModelStore struct{}

func (ModelStore) Create(ctx context.Context, site *SiteSearchConfig) error {
	return model.Create(ctx, site)
}
func (ModelStore) Find(ctx context.Context, id int64) (SiteSearchConfig, error) {
	return model.Find[SiteSearchConfig](ctx, id)
}
func (ModelStore) FindByName(ctx context.Context, name string) (SiteSearchConfig, error) {
	return model.Query[SiteSearchConfig]().WhereEq("name", name).First(ctx)
}
func (ModelStore) List(ctx context.Context) ([]SiteSearchConfig, error) {
	return model.Query[SiteSearchConfig]().OrderBy("id").Get(ctx)
}
func (ModelStore) Save(ctx context.Context, site *SiteSearchConfig) error {
	return model.Save(ctx, site)
}

func validateSite(name, rawURL string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("site search: an index name is required")
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return errors.New("site search: crawl URL must be an HTTP(S) URL without credentials")
	}
	return nil
}
