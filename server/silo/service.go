package silo

import (
	"context"
	"drps/server/config"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

const defaultPollInterval = 5 * time.Second

type Genre struct {
	Tag string `json:"tag"`
}

type Guid struct {
	Id string `json:"id"`
}

type Metadata struct {
	Type                string   `json:"type,omitzero"`
	LibrarySectionTitle string   `json:"librarySectionTitle,omitzero"`
	LibraryIDs          []string `json:"-"`
	Key                 string   `json:"key,omitzero"`
	RatingKey           string   `json:"ratingKey,omitzero"`
	Title               string   `json:"title,omitzero"`
	OriginalTitle       string   `json:"originalTitle,omitzero"`
	Year                int64    `json:"year,omitzero"`
	Index               int64    `json:"index,omitzero"`
	Thumb               string   `json:"thumb,omitzero"`
	DurationMs          int64    `json:"duration,omitzero"`
	Genres              []Genre  `json:"Genre,omitempty"`
	Guids               []Guid   `json:"Guid,omitempty"`
	SessionKey          string   `json:"sessionKey,omitzero"`
	GrandparentThumb    string   `json:"grandparentThumb,omitzero"`
	GrandparentTitle    string   `json:"grandparentTitle,omitzero"`
}

type Activity struct {
	MediaType         string                                            `json:"mediaType"`
	State             string                                            `json:"state"`
	ElapsedDurationMs int64                                             `json:"elapsedDurationMs"`
	Item              Metadata                                          `json:"item"`
	ParentItem        Metadata                                          `json:"parentItem,omitzero"`
	GrandparentItem   Metadata                                          `json:"grandparentItem,omitzero"`
	GetThumbUrl       func(endpoint string) (string, map[string]string) `json:"-"`
}

type Service struct {
	serverConfig  config.Server
	fatalShutdown context.CancelFunc
	logger        *prefixedLogger

	mu     sync.Mutex
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func NewService(serverConfig config.Server, fatalShutdown context.CancelFunc) *Service {
	return &Service{
		serverConfig:  serverConfig,
		fatalShutdown: fatalShutdown,
		logger:        newPrefixedLogger(serverConfig.Name),
	}
}

func (s *Service) Start(callback func(activity *Activity)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		return
	}
	var ctx context.Context
	ctx, s.cancel = context.WithCancel(context.Background())
	s.wg.Go(func() {
		var retries int
		for {
			err := s.run(ctx, callback)
			if ctx.Err() != nil {
				return
			}
			if err == nil {
				s.logger.Info("Reconnecting in %d seconds", s.serverConfig.RetryIntervalSeconds)
				retries = 0
			} else {
				s.logger.Error(err, "Failed to initialise")
				if s.serverConfig.MaxRetriesBeforeExit > -1 && retries >= s.serverConfig.MaxRetriesBeforeExit {
					s.logger.Error(nil, "Max retries exceeded, shutting down")
					s.fatalShutdown()
					return
				}
				s.logger.Info("Retrying in %d seconds", s.serverConfig.RetryIntervalSeconds)
				retries++
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Duration(s.serverConfig.RetryIntervalSeconds) * time.Second):
			}
		}
	})
}

func (s *Service) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel == nil {
		return
	}
	s.cancel()
	s.cancel = nil
	s.wg.Wait()
	s.logger.Info("Disconnected")
}

func (s *Service) run(ctx context.Context, callback func(activity *Activity)) error {
	client := NewClient(s.serverConfig.Url, s.serverConfig.ApiKey.Value(), time.Duration(s.serverConfig.RequestTimeoutSeconds)*time.Second)
	user, err := client.GetUser(ctx, s.serverConfig.UserId)
	if err != nil {
		return fmt.Errorf("fetch user: %w", err)
	}
	s.logger.Info("Monitoring Silo user %q (ID %s) at %s", user.Username, user.ID, s.serverConfig.Url)

	// Check that the target account can be listed before starting the poll loop.
	if _, err := client.GetSessions(ctx, s.serverConfig.UserId); err != nil {
		return fmt.Errorf("fetch sessions: %w", err)
	}

	pollInterval := time.Duration(s.serverConfig.PollIntervalSeconds) * time.Second
	if pollInterval <= 0 {
		pollInterval = defaultPollInterval
	}
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	cache := &catalogCache{items: make(map[string]CatalogItem)}
	var current *Activity

	poll := func() error {
		sessions, err := client.GetSessions(ctx, s.serverConfig.UserId)
		if err != nil {
			return fmt.Errorf("fetch sessions: %w", err)
		}
		candidates := make([]Session, 0, len(sessions))
		for _, session := range sessions {
			if session.MediaType != "movie" && session.MediaType != "episode" {
				continue
			}
			if s.serverConfig.ProfileId != "" && session.ProfileID != s.serverConfig.ProfileId {
				continue
			}
			candidates = append(candidates, session)
		}
		slices.SortStableFunc(candidates, func(a, b Session) int {
			if a.IsPaused != b.IsPaused {
				if !a.IsPaused {
					return -1
				}
				return 1
			}
			if !a.UpdatedAt.Equal(b.UpdatedAt) {
				if a.UpdatedAt.After(b.UpdatedAt) {
					return -1
				}
				return 1
			}
			return strings.Compare(a.SessionID, b.SessionID)
		})

		now := time.Now()
		var chosen *Activity
		for _, session := range candidates {
			activity, err := buildActivity(ctx, client, cache, session, now)
			if err != nil {
				return err
			}
			if !libraryAllowed(activity, s.serverConfig) {
				continue
			}
			chosen = activity
			break
		}

		if chosen == nil {
			if current != nil {
				stopped := *current
				stopped.State = "stopped"
				callback(&stopped)
				current = nil
			}
			return nil
		}
		callback(chosen)
		current = chosen
		return nil
	}

	if err := poll(); err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := poll(); err != nil {
				return err
			}
		}
	}
}

type catalogCache struct {
	items map[string]CatalogItem
}

func (c *catalogCache) get(ctx context.Context, client *Client, contentID string) (CatalogItem, bool, error) {
	if contentID == "" {
		return CatalogItem{}, false, nil
	}
	if item, ok := c.items[contentID]; ok {
		return item, true, nil
	}
	items, err := client.GetCatalogItems(ctx, []string{contentID})
	if err != nil {
		return CatalogItem{}, false, fmt.Errorf("fetch metadata for %q: %w", contentID, err)
	}
	item, ok := items[contentID]
	if !ok {
		return CatalogItem{}, false, nil
	}
	c.items[contentID] = item
	return item, true, nil
}

func buildActivity(ctx context.Context, client *Client, cache *catalogCache, session Session, now time.Time) (*Activity, error) {
	state := "playing"
	if session.IsPaused {
		state = "paused"
	}
	durationMs := int64(0)
	if session.FileDuration != nil && *session.FileDuration > 0 {
		durationMs = int64(*session.FileDuration) * 1000
	}
	elapsedSeconds := session.PositionSeconds
	if !session.IsPaused && session.PositionUpdatedAt != nil {
		if since := now.Sub(*session.PositionUpdatedAt).Seconds(); since > 0 {
			elapsedSeconds += since
		}
	}
	if elapsedSeconds < 0 {
		elapsedSeconds = 0
	}
	if session.FileDuration != nil && *session.FileDuration > 0 && elapsedSeconds > float64(*session.FileDuration) {
		elapsedSeconds = float64(*session.FileDuration)
	}

	activity := &Activity{
		MediaType:         session.MediaType,
		State:             state,
		ElapsedDurationMs: int64(elapsedSeconds * 1000),
		GetThumbUrl:       client.GetThumbUrl,
	}

	item, hasItem, err := cache.get(ctx, client, session.MediaItemID)
	if err != nil {
		return nil, err
	}

	switch session.MediaType {
	case "movie":
		metadata := Metadata{
			Type:       "movie",
			Title:      session.MediaTitle,
			Thumb:      session.PosterURL,
			DurationMs: durationMs,
			SessionKey: session.SessionID,
		}
		if hasItem {
			applyCatalogItem(&metadata, item)
			metadata.Type = "movie"
			if item.Title == "" {
				metadata.Title = session.MediaTitle
			}
			if item.PosterURL == "" {
				metadata.Thumb = session.PosterURL
			}
		}
		metadata.DurationMs = durationMs
		activity.Item = metadata

	case "episode":
		episodeMeta := Metadata{
			Type:       "episode",
			Title:      session.MediaTitle,
			Thumb:      session.PosterURL,
			DurationMs: durationMs,
			Index:      int64FromPtr(session.EpisodeNumber),
			SessionKey: session.SessionID,
		}
		seasonNumber := session.SeasonNumber
		seriesTitle := session.SeriesTitle
		seriesID := ""
		seriesPoster := session.PosterURL
		if hasItem {
			applyCatalogItem(&episodeMeta, item)
			episodeMeta.Type = "episode"
			if item.Title != "" {
				episodeMeta.Title = item.Title
			}
			if item.SeasonNumber != nil {
				seasonNumber = item.SeasonNumber
			}
			if item.EpisodeNumber != nil {
				episodeMeta.Index = int64(*item.EpisodeNumber)
			}
			if item.SeriesID != "" {
				seriesID = item.SeriesID
			}
			if item.SeriesTitle != "" {
				seriesTitle = item.SeriesTitle
			}
			if item.PosterURL != "" {
				seriesPoster = item.PosterURL
			}
		}
		if episodeMeta.Thumb == "" {
			episodeMeta.Thumb = seriesPoster
		}
		episodeMeta.DurationMs = durationMs

		seriesMeta := Metadata{
			Type:  "series",
			Title: seriesTitle,
			Thumb: seriesPoster,
		}
		if seriesID != "" {
			series, hasSeries, err := cache.get(ctx, client, seriesID)
			if err != nil {
				return nil, err
			}
			if hasSeries {
				applyCatalogItem(&seriesMeta, series)
				seriesMeta.Type = "series"
				if series.Title == "" {
					seriesMeta.Title = seriesTitle
				}
				if series.PosterURL == "" {
					seriesMeta.Thumb = seriesPoster
				}
			}
		}
		parentMeta := Metadata{
			Type:  "season",
			Index: int64FromPtr(seasonNumber),
		}
		if seasonNumber != nil {
			parentMeta.Title = fmt.Sprintf("Season %d", *seasonNumber)
		}

		activity.Item = episodeMeta
		activity.ParentItem = parentMeta
		activity.GrandparentItem = seriesMeta
	}

	return activity, nil
}

func int64FromPtr(value *int) int64 {
	if value == nil {
		return 0
	}
	return int64(*value)
}

func applyCatalogItem(metadata *Metadata, item CatalogItem) {
	if item.Title != "" {
		metadata.Title = item.Title
	}
	if item.Year != 0 {
		metadata.Year = int64(item.Year)
	}
	if item.ContentID != "" {
		metadata.Key = item.ContentID
		metadata.RatingKey = item.ContentID
	}
	if item.PosterURL != "" {
		metadata.Thumb = item.PosterURL
	}
	if len(item.Genres) > 0 {
		metadata.Genres = make([]Genre, 0, len(item.Genres))
		for _, genre := range item.Genres {
			metadata.Genres = append(metadata.Genres, Genre{Tag: genre})
		}
	}
	var guids []Guid
	if item.ImdbID != "" {
		guids = append(guids, Guid{Id: "imdb://" + item.ImdbID})
	}
	if item.TmdbID != "" {
		guids = append(guids, Guid{Id: "tmdb://" + item.TmdbID})
	}
	if item.TvdbID != "" {
		guids = append(guids, Guid{Id: "tvdb://" + item.TvdbID})
	}
	if len(guids) > 0 {
		metadata.Guids = guids
	}
	if len(item.LibraryIDs) > 0 {
		metadata.LibraryIDs = append([]string(nil), item.LibraryIDs...)
		metadata.LibrarySectionTitle = strings.Join(item.LibraryIDs, ", ")
	}
}

func libraryAllowed(activity *Activity, serverConfig config.Server) bool {
	libraryIDs := activity.Item.LibraryIDs
	if len(libraryIDs) == 0 {
		libraryIDs = activity.GrandparentItem.LibraryIDs
	}
	if len(libraryIDs) == 0 {
		return true
	}
	if len(serverConfig.BlacklistedLibraries) > 0 {
		if slices.IndexFunc(serverConfig.BlacklistedLibraries, func(libraryID string) bool {
			return slices.ContainsFunc(libraryIDs, func(id string) bool {
				return strings.EqualFold(id, libraryID)
			})
		}) != -1 {
			return false
		}
	}
	if len(serverConfig.WhitelistedLibraries) > 0 {
		for _, libraryID := range serverConfig.WhitelistedLibraries {
			if slices.ContainsFunc(libraryIDs, func(id string) bool {
				return strings.EqualFold(id, libraryID)
			}) {
				return true
			}
		}
		return false
	}
	return true
}
