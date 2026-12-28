package silo

import (
	"context"
	"drps/server/config"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDiscoverAccounts(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v2/admin/users":
			_, _ = fmt.Fprint(w, `{"items":[{"id":"7","username":"alice","enabled":true}],"page":{"has_more":false}}`)
		case "/api/v2/admin/users/7/profiles":
			_, _ = fmt.Fprint(w, `{"items":[{"id":"p1","name":"Alice","is_primary":true},{"id":"p2","name":"Kids","is_primary":false}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewClient(server.URL, "sa_test", time.Second)
	accounts, err := client.DiscoverAccounts(context.Background())
	if err != nil {
		t.Fatalf("DiscoverAccounts() error = %v", err)
	}
	if len(accounts) != 1 {
		t.Fatalf("len(accounts) = %d, want 1", len(accounts))
	}
	if accounts[0].Username != "alice" || len(accounts[0].Profiles) != 2 {
		t.Fatalf("unexpected account: %#v", accounts[0])
	}
	if !accounts[0].Profiles[0].IsPrimary {
		t.Fatalf("expected primary profile")
	}
}

func TestBuildEpisodeActivity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/api/v2/admin/catalog/items" {
			http.NotFound(w, r)
			return
		}
		switch strings.Join(r.URL.Query()["content_ids"], ",") {
		case "episode:show-s01e02":
			_, _ = fmt.Fprint(w, `{"items":[{"content_id":"episode:show-s01e02","type":"episode","title":"Episode Title","year":2024,"imdb_id":"tt123","series_id":"series:show","series_title":"Show Title","season_number":1,"episode_number":2,"library_ids":["1"],"poster_url":"/api/v2/artwork/episode?exp=1&sig=e"}]}`)
		case "series:show":
			_, _ = fmt.Fprint(w, `{"items":[{"content_id":"series:show","type":"series","title":"Show Title","year":2020,"tmdb_id":"456","genres":["Drama","Sci-Fi"],"library_ids":["1"],"poster_url":"/api/v2/artwork/show?exp=1&sig=s"}]}`)
		default:
			_, _ = fmt.Fprint(w, `{"items":[]}`)
		}
	}))
	defer server.Close()

	client := NewClient(server.URL, "sa_test", time.Second)
	cache := &catalogCache{items: make(map[string]CatalogItem)}
	session := Session{
		SessionID:         "sess-1",
		UserID:            "7",
		ProfileID:         "p1",
		MediaItemID:       "episode:show-s01e02",
		MediaTitle:        "Episode Title",
		MediaType:         "episode",
		SeriesTitle:       "Show Title",
		SeasonNumber:      ptr(1),
		EpisodeNumber:     ptr(2),
		PosterURL:         "/api/v2/artwork/session?exp=1&sig=t",
		FileDuration:      ptr(1800),
		PositionSeconds:   60,
		PositionUpdatedAt: ptrTime(time.Now().Add(-5 * time.Second)),
		UpdatedAt:         time.Now(),
	}

	activity, err := buildActivity(context.Background(), client, cache, session, time.Now())
	if err != nil {
		t.Fatalf("buildActivity() error = %v", err)
	}
	if activity.MediaType != "episode" || activity.State != "playing" {
		t.Fatalf("unexpected activity: %#v", activity)
	}
	if activity.Item.Title != "Episode Title" || activity.Item.Index != 2 || activity.Item.DurationMs != 1800_000 {
		t.Fatalf("unexpected item: %#v", activity.Item)
	}
	if activity.ParentItem.Index != 1 {
		t.Fatalf("unexpected parent: %#v", activity.ParentItem)
	}
	if activity.GrandparentItem.Title != "Show Title" || activity.GrandparentItem.Year != 2020 {
		t.Fatalf("unexpected grandparent: %#v", activity.GrandparentItem)
	}
	if len(activity.GrandparentItem.Genres) != 2 || len(activity.GrandparentItem.Guids) != 1 || activity.GrandparentItem.Guids[0].Id != "tmdb://456" {
		t.Fatalf("unexpected grandparent metadata: %#v", activity.GrandparentItem)
	}
	if activity.ElapsedDurationMs < 64_000 || activity.ElapsedDurationMs > 66_000 {
		t.Fatalf("unexpected elapsed duration: %d", activity.ElapsedDurationMs)
	}
	thumbUrl, headers := activity.GetThumbUrl(activity.Item.Thumb)
	if thumbUrl != server.URL+"/api/v2/artwork/episode?exp=1&sig=e" || len(headers) != 0 {
		t.Fatalf("unexpected thumb URL: %q, headers: %#v", thumbUrl, headers)
	}
	if !libraryAllowed(activity, config.Server{WhitelistedLibraries: []string{"1"}}) {
		t.Fatalf("expected library 1 to be allowed")
	}
	if libraryAllowed(activity, config.Server{BlacklistedLibraries: []string{"1"}}) {
		t.Fatalf("expected library 1 to be blacklisted")
	}
}

func ptr[T any](v T) *T {
	return &v
}

func ptrTime(v time.Time) *time.Time {
	return &v
}
