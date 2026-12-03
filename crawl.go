package sitesearch

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/spatie/crawler-go"
	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/event"
	"go.laravel.com/queue"
	"go.laravel.com/str"
)

var ErrCrawlInProgress = errors.New("site search: a crawl for this configuration is already running")

type CrawlJob interface{ Handle(context.Context) error }
type CrawlJobFactory func(int64) CrawlJob

// CrawlSiteJob reloads the configuration through the configured Store in the worker.
type CrawlSiteJob struct {
	ConfigID           int64 `json:"config_id"`
	TimeoutNanoseconds int64 `json:"timeout_nanoseconds"`
}

func (j CrawlSiteJob) Handle(ctx context.Context) error { return From(ctx).Crawl(ctx, j.ConfigID) }
func (j CrawlSiteJob) JobOptions() queue.Options {
	timeout := time.Duration(j.TimeoutNanoseconds)
	if timeout == 0 {
		timeout = 5 * time.Minute
	}
	return queue.Options{Timeout: timeout}
}

func (s *Service) CrawlAll(ctx context.Context, synchronous bool) error {
	sites, err := s.Store.List(ctx)
	if err != nil {
		return err
	}
	for _, site := range sites {
		if !site.Enabled {
			continue
		}
		job := s.config.CrawlJob(site.ID)
		if synchronous {
			err = queue.DispatchSync(ctx, job)
		} else {
			_, err = queue.Dispatch(ctx, job)
		}
		if err != nil {
			return fmt.Errorf("site search: dispatch crawl for %q: %w", site.Name, err)
		}
	}
	return nil
}

func (s *Service) ProfileFor(site SiteSearchConfig) (Profile, error) {
	name := site.Profile
	if name == "" {
		name = s.config.DefaultProfile
	}
	factory := s.config.Profiles[name]
	if factory == nil {
		return nil, fmt.Errorf("site search: unknown profile %q", name)
	}
	return factory(site)
}

// Crawl builds a replacement index, promotes it, then deletes the previous index.
func (s *Service) Crawl(ctx context.Context, id int64) error {
	ctx, cancel := context.WithTimeout(ctx, s.config.CrawlTimeout)
	defer cancel()
	lock := cache.Lock(ctx, "site-search:crawl:"+strconv.FormatInt(id, 10), s.config.CrawlTimeout+time.Minute)
	acquired, err := lock.Run(ctx, func(ctx context.Context) error { return s.crawl(ctx, id) })
	if err == nil && !acquired {
		return ErrCrawlInProgress
	}
	return err
}

func (s *Service) crawl(ctx context.Context, id int64) (err error) {
	site, err := s.Store.Find(ctx, id)
	if err != nil {
		return err
	}
	if err := validateSite(site.Name, site.CrawlURL); err != nil {
		return err
	}
	driver, err := s.DriverFor(site)
	if err != nil {
		return err
	}
	profile, err := s.ProfileFor(site)
	if err != nil {
		return err
	}
	if err := event.Dispatch(ctx, IndexingStarted{Site: site}); err != nil {
		return err
	}
	prefix := strconv.FormatInt(site.ID, 10) + "-" + site.IndexBaseName + "-"
	names, err := driver.AllIndexNames(ctx)
	if err != nil {
		return err
	}
	for _, name := range names {
		if strings.HasPrefix(name, prefix) && name != site.IndexName {
			if err := driver.DeleteIndex(ctx, name); err != nil {
				return err
			}
		}
	}
	newName, oldName := prefix+str.UUID7(), site.IndexName
	started := date.Now(ctx)
	site.PendingIndexName, site.CrawlingStartedAt, site.CrawlingEndedAt = newName, &started, nil
	site.NumberOfURLsIndexed, site.URLsFound, site.URLsFailed, site.FinishReason = 0, 0, 0, ""
	if err := s.Store.Save(ctx, &site); err != nil {
		return err
	}
	promoted := false
	defer func() {
		if err == nil || promoted {
			return
		}
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		ended := date.Now(cleanup)
		site.IndexName, site.PendingIndexName, site.CrawlingEndedAt = oldName, "", &ended
		site.FinishReason = string(crawler.Interrupted)
		if saveErr := s.Store.Save(cleanup, &site); saveErr != nil {
			err = errors.Join(err, saveErr)
			return
		}
		err = errors.Join(err, driver.DeleteIndex(cleanup, newName))
	}()
	if err := driver.CreateIndex(ctx, newName); err != nil {
		return err
	}
	if err := event.Dispatch(ctx, NewIndexCreated{Site: site, IndexName: newName}); err != nil {
		return err
	}
	if err := s.crawlPages(ctx, &site, profile, driver); err != nil {
		return err
	}
	if site.NumberOfURLsIndexed == 0 && site.URLsFailed > 0 {
		return fmt.Errorf("site search: no URLs could be indexed (%d crawl failures)", site.URLsFailed)
	}
	if err := driver.FinalizeIndex(ctx, newName); err != nil {
		return err
	}
	ended := date.Now(ctx)
	next := site
	next.IndexName, next.PendingIndexName, next.CrawlingEndedAt = newName, "", &ended
	if err := s.Store.Save(ctx, &next); err != nil {
		return err
	}
	promoted = true
	if oldName != "" {
		if err := driver.DeleteIndex(ctx, oldName); err != nil {
			return err
		}
	}
	return event.Dispatch(ctx, IndexingEnded{Site: next})
}

func (s *Service) crawlPages(ctx context.Context, site *SiteSearchConfig, profile Profile, driver Driver) error {
	work, cancel := context.WithCancel(ctx)
	defer cancel()
	var callbackErr error
	record := func(err error) {
		if err != nil {
			callbackErr = errors.Join(callbackErr, err)
			cancel()
		}
	}
	engine, err := crawler.New(site.CrawlURL, func(cfg *crawler.Config) {
		internal := crawler.InternalURLs{BaseURL: site.CrawlURL}
		cfg.Profile = crawler.ProfileFunc(func(rawURL string) bool {
			return internal.ShouldCrawl(rawURL) && strings.HasPrefix(rawURL, site.CrawlURL) &&
				!matchesPath(s.config.DoNotCrawlURLs, rawURL) && profile.ShouldCrawl(rawURL)
		})
		profile.ConfigureCrawler(cfg)
		cfg.Observers = append(cfg.Observers, crawler.Callbacks{
			OnCrawled: func(response *crawler.Response, progress crawler.Progress) {
				if callbackErr != nil || !profile.ShouldIndex(response) {
					return
				}
				indexer := profile.IndexerFor(response)
				if indexer == nil {
					return
				}
				page, err := indexer.Index(work, response.URL, response.Body)
				if err != nil {
					record(err)
					return
				}
				if page == nil {
					return
				}
				documents := make([]Document, 0, len(page.Entries))
				for _, entry := range page.Entries {
					document := page.Document
					document.ID, document.Entry, document.Anchor = str.UUID7(), entry.Text, entry.Anchor
					documents = append(documents, document)
				}
				if err := driver.UpdateDocuments(work, site.PendingIndexName, documents); err != nil {
					record(err)
					return
				}
				site.NumberOfURLsIndexed++
				record(event.Dispatch(work, IndexedURL{Site: *site, URL: page.URL, Response: response, Progress: progress}))
			},
			OnFailed: func(failure crawler.Failure, progress crawler.Progress) {
				record(event.Dispatch(work, FailedToCrawlURL{Site: *site, Failure: failure, Progress: progress}))
			},
			OnFinished: func(reason crawler.FinishReason, progress crawler.Progress) {
				site.URLsFound, site.URLsFailed, site.FinishReason = progress.URLsFound, progress.URLsFailed, string(reason)
				record(event.Dispatch(ctx, CrawlFinished{Site: *site, Reason: reason, Progress: progress}))
			},
		})
	})
	if err != nil {
		return err
	}
	_, err = engine.Start(work)
	return errors.Join(callbackErr, err)
}
