package silo

import (
	"context"
	"drps/server/logger"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	maxRespBodyBytes = 8 * 1024 * 1024 // 8 MB
	userAgent        = "discord-rich-presence-silo"
	pageLimit        = 200
)

type Client struct {
	BaseUrl    string
	ApiKey     string
	httpClient *http.Client
}

func NewClient(baseUrl string, apiKey string, timeout time.Duration) *Client {
	return &Client{
		BaseUrl:    strings.TrimRight(baseUrl, "/"),
		ApiKey:     apiKey,
		httpClient: &http.Client{Timeout: timeout},
	}
}

func httpGetJson[T any](ctx context.Context, c *Client, path string, query url.Values) (T, error) {
	var result T
	baseUrl, err := url.Parse(c.BaseUrl)
	if err != nil {
		return result, fmt.Errorf("parse base URL: %w", err)
	}
	baseUrl.Path = strings.TrimRight(baseUrl.Path, "/") + path
	baseUrl.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseUrl.String(), nil)
	if err != nil {
		return result, fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.ApiKey)
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return result, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, maxRespBodyBytes))
		logger.Debug("GET %s, HTTP %d, %s, %s", baseUrl.String(), resp.StatusCode, resp.Header, string(bodyBytes))
		return result, fmt.Errorf("HTTP status %s", resp.Status)
	}
	if err := json.UnmarshalRead(io.LimitReader(resp.Body, maxRespBodyBytes), &result); err != nil {
		return result, fmt.Errorf("unmarshal: %w", err)
	}
	return result, nil
}

type pageInfo struct {
	NextCursor string `json:"next_cursor"`
	HasMore    bool   `json:"has_more"`
}

type collection[T any] struct {
	Items []T       `json:"items"`
	Page  *pageInfo `json:"page"`
}

type AdminUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Enabled  bool   `json:"enabled"`
}

type Profile struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	IsPrimary bool   `json:"is_primary"`
}

type Account struct {
	ID       string    `json:"id"`
	Username string    `json:"username"`
	Profiles []Profile `json:"profiles"`
}

func (c *Client) GetUser(ctx context.Context, userID string) (*AdminUser, error) {
	user, err := httpGetJson[*AdminUser](ctx, c, "/api/v2/admin/users/"+url.PathEscape(userID), nil)
	if err != nil {
		return nil, fmt.Errorf("fetch user: %w", err)
	}
	return user, nil
}

func (c *Client) GetProfiles(ctx context.Context, userID string) ([]Profile, error) {
	resp, err := httpGetJson[collection[Profile]](ctx, c, "/api/v2/admin/users/"+url.PathEscape(userID)+"/profiles", nil)
	if err != nil {
		return nil, fmt.Errorf("fetch profiles: %w", err)
	}
	return resp.Items, nil
}

func (c *Client) DiscoverAccounts(ctx context.Context) ([]Account, error) {
	var accounts []Account
	cursor := ""
	for {
		query := url.Values{"limit": {strconv.Itoa(pageLimit)}}
		if cursor != "" {
			query.Set("cursor", cursor)
		}
		resp, err := httpGetJson[collection[AdminUser]](ctx, c, "/api/v2/admin/users", query)
		if err != nil {
			return nil, fmt.Errorf("fetch users: %w", err)
		}
		for _, user := range resp.Items {
			profiles, err := c.GetProfiles(ctx, user.ID)
			if err != nil {
				return nil, err
			}
			accounts = append(accounts, Account{
				ID:       user.ID,
				Username: user.Username,
				Profiles: profiles,
			})
		}
		if resp.Page == nil || !resp.Page.HasMore || resp.Page.NextCursor == "" {
			break
		}
		cursor = resp.Page.NextCursor
	}
	return accounts, nil
}

type Session struct {
	SessionID         string     `json:"session_id"`
	UserID            string     `json:"user_id"`
	Username          string     `json:"username"`
	ProfileID         string     `json:"profile_id"`
	ProfileName       string     `json:"profile_name"`
	MediaItemID       string     `json:"media_item_id"`
	MediaTitle        string     `json:"media_title"`
	MediaType         string     `json:"media_type"`
	SeriesTitle       string     `json:"series_title"`
	SeasonNumber      *int       `json:"season_number"`
	EpisodeNumber     *int       `json:"episode_number"`
	PosterURL         string     `json:"poster_url"`
	PlayMethod        string     `json:"play_method"`
	FileDuration      *int       `json:"file_duration"`
	StartedAt         time.Time  `json:"started_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	PositionSeconds   float64    `json:"position_seconds"`
	PositionUpdatedAt *time.Time `json:"position_updated_at"`
	IsPaused          bool       `json:"is_paused"`
}

func (c *Client) GetSessions(ctx context.Context, userID string) ([]Session, error) {
	var sessions []Session
	cursor := ""
	for {
		query := url.Values{
			"limit":   {strconv.Itoa(pageLimit)},
			"user_id": {userID},
		}
		if cursor != "" {
			query.Set("cursor", cursor)
		}
		resp, err := httpGetJson[collection[Session]](ctx, c, "/api/v2/admin/sessions", query)
		if err != nil {
			return nil, fmt.Errorf("fetch sessions: %w", err)
		}
		sessions = append(sessions, resp.Items...)
		if resp.Page == nil || !resp.Page.HasMore || resp.Page.NextCursor == "" {
			break
		}
		cursor = resp.Page.NextCursor
	}
	return sessions, nil
}

type CatalogItem struct {
	ContentID     string   `json:"content_id"`
	Type          string   `json:"type"`
	Title         string   `json:"title"`
	Year          int      `json:"year"`
	ImdbID        string   `json:"imdb_id"`
	TmdbID        string   `json:"tmdb_id"`
	TvdbID        string   `json:"tvdb_id"`
	SeriesID      string   `json:"series_id"`
	SeriesTitle   string   `json:"series_title"`
	SeasonNumber  *int     `json:"season_number"`
	EpisodeNumber *int     `json:"episode_number"`
	Genres        []string `json:"genres"`
	LibraryIDs    []string `json:"library_ids"`
	PosterURL     string   `json:"poster_url"`
}

func (c *Client) GetCatalogItems(ctx context.Context, contentIDs []string) (map[string]CatalogItem, error) {
	result := make(map[string]CatalogItem, len(contentIDs))
	if len(contentIDs) == 0 {
		return result, nil
	}
	const chunkSize = 200
	for start := 0; start < len(contentIDs); start += chunkSize {
		end := min(start+chunkSize, len(contentIDs))
		query := url.Values{"limit": {strconv.Itoa(pageLimit)}}
		for _, id := range contentIDs[start:end] {
			query.Add("content_ids", id)
		}
		resp, err := httpGetJson[collection[CatalogItem]](ctx, c, "/api/v2/admin/catalog/items", query)
		if err != nil {
			return nil, fmt.Errorf("fetch catalog items: %w", err)
		}
		for _, item := range resp.Items {
			result[item.ContentID] = item
		}
	}
	return result, nil
}

// GetThumbUrl resolves a signed poster path returned by Silo into an absolute URL.
// Silo's admin poster links authorize themselves, so no credentials are needed.
func (c *Client) GetThumbUrl(thumb string) (string, map[string]string) {
	if thumb == "" {
		return "", nil
	}
	thumbUrl, err := url.Parse(thumb)
	if err != nil {
		return thumb, nil
	}
	if thumbUrl.IsAbs() {
		return thumb, nil
	}
	baseUrl, err := url.Parse(c.BaseUrl + "/")
	if err != nil {
		return thumb, nil
	}
	return baseUrl.ResolveReference(thumbUrl).String(), nil
}
