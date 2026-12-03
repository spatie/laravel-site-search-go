package sitesearch_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	sitesearch "github.com/spatie/laravel-site-search-go"
	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/str"
)

func TestMeiliSearchPropagatesWriteFailures(t *testing.T) {
	for _, test := range []struct {
		name   string
		answer httpclienttest.Answer
		want   string
	}{
		{name: "failed task", answer: httpclienttest.JSON(map[string]any{"status": "failed", "error": map[string]any{"message": "Invalid settings"}}), want: "Invalid settings"},
		{name: "HTTP failure", answer: httpclienttest.Status(401), want: "401"},
		{name: "malformed task", answer: httpclienttest.JSON(map[string]any{"status": "unknown"}), want: "unrecognized"},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := laraveltest.New(t, laravel.Options{})
			httpclienttest.New(client).PreventStrayRequests().
				Respond("search.test/indexes", httpclienttest.JSON(map[string]any{"taskUid": 42})).
				Respond("search.test/tasks/42", test.answer)
			driver, err := sitesearch.NewMeiliSearchDriver("https://search.test", "", nil)
			if err != nil {
				t.Fatal(err)
			}
			err = driver.CreateIndex(client.Context(), "docs")
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("wanted %q in error, got %v", test.want, err)
			}
		})
	}
}

func TestMeiliSearchRespectsCancellationWhileWaitingForTask(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{})
	ctx, cancel := context.WithCancel(client.Context())
	defer cancel()
	httpclienttest.New(client).PreventStrayRequests().
		Respond("search.test/indexes", httpclienttest.JSON(map[string]any{"taskUid": 42})).
		Respond("search.test/tasks/42", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
			cancel()
			return httpclienttest.JSON(map[string]any{"status": "processing"})
		}))
	driver, err := sitesearch.NewMeiliSearchDriver("https://search.test", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := driver.CreateIndex(ctx, "docs"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
}

func TestMeiliSearchRealServer(t *testing.T) {
	endpoint := os.Getenv("SITE_SEARCH_TEST_MEILISEARCH_URL")
	if endpoint == "" {
		t.Skip("set SITE_SEARCH_TEST_MEILISEARCH_URL to test a real server")
	}
	client := laraveltest.New(t, laravel.Options{})
	ctx := client.Context()
	driver, err := sitesearch.NewMeiliSearchDriver(endpoint, "", map[string]any{"synonyms": map[string]any{"Macintosh": []string{"computer"}}})
	if err != nil {
		t.Fatal(err)
	}
	name := "site-search-test-" + str.UUID7()
	if err := driver.CreateIndex(ctx, name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := driver.DeleteIndex(context.WithoutCancel(ctx), name); err != nil {
			t.Error(err)
		}
	})
	if err := driver.UpdateDocuments(ctx, name, []sitesearch.Document{{ID: "one", URL: "https://example.com/docs", Entry: "I am a computer", Anchor: "intro", Extra: map[string]any{"authorName": "Freek"}}}); err != nil {
		t.Fatal(err)
	}
	results, err := driver.Search(ctx, name, "macintosh", sitesearch.SearchOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if results.TotalCount != 1 || len(results.Hits) != 1 || results.Hits[0].Entry != "I am a computer" || results.Hits[0].Extra["authorName"] != "Freek" {
		t.Fatalf("unexpected search: %+v", results)
	}
	count, err := driver.DocumentCount(ctx, name)
	if err != nil || count != 1 {
		t.Fatalf("document count: %d %v", count, err)
	}
	names, err := driver.AllIndexNames(ctx)
	if err != nil || !strings.Contains(strings.Join(names, ","), name) {
		t.Fatalf("index names: %v %v", names, err)
	}
	processing, err := driver.IsProcessing(ctx, name)
	if err != nil || processing {
		t.Fatalf("unfinished writes: %v %v", processing, err)
	}
	if err := driver.DeleteIndex(ctx, name); err != nil {
		t.Fatal(err)
	}
	_, err = driver.DocumentCount(ctx, name)
	var status *httpclient.StatusError
	if !errors.As(err, &status) || status.Response.Status != 404 {
		t.Fatalf("deleted index still available: %v", err)
	}
}
