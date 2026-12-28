package silo

import (
	"context"
	"drps/server/api"
	"net/http"
	"strings"
	"time"
)

const discoverTimeout = 10 * time.Second

type Controller struct{}

func NewController() *Controller {
	return &Controller{}
}

func (c *Controller) RegisterRoutes(server *api.Server) {
	api.RegisterRoute(server, c.Discover, http.MethodPost, "silo/discover", http.StatusOK)
}

type DiscoverInput struct {
	Url    string `json:"url"`
	ApiKey string `json:"apiKey"`
}

type DiscoverOutput struct {
	Url      string    `json:"url"`
	Accounts []Account `json:"accounts"`
}

func (c *Controller) Discover(ctx context.Context, input DiscoverInput) (DiscoverOutput, error) {
	serverUrl := strings.TrimSpace(input.Url)
	apiKey := strings.TrimSpace(input.ApiKey)
	if serverUrl == "" || apiKey == "" {
		return DiscoverOutput{}, api.ErrBadRequest("Server URL and API key are required", nil)
	}
	if !strings.HasPrefix(serverUrl, "http://") && !strings.HasPrefix(serverUrl, "https://") {
		serverUrl = "http://" + serverUrl
	}
	client := NewClient(serverUrl, apiKey, discoverTimeout)
	accounts, err := client.DiscoverAccounts(ctx)
	if err != nil {
		return DiscoverOutput{}, api.ErrBadRequest("Failed to connect to Silo Server: "+err.Error(), nil)
	}
	return DiscoverOutput{
		Url:      client.BaseUrl,
		Accounts: accounts,
	}, nil
}
