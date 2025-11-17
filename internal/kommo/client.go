package kommo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/hashicorp/go-retryablehttp"
	"github.com/sony/gobreaker"
)

type Client struct {
	baseURL          string
	clientID         string
	clientSecret     string
	redirectURI      string
	accessToken      string
	refreshToken     string
	tgCustomFieldID  int
	leadPipelineID   int
	leadStatusID     int
	useLongTermToken bool
	httpClient       *retryablehttp.Client
	circuitBreaker   *gobreaker.CircuitBreaker
}

type Config struct {
	BaseURL          string
	ClientID         string
	ClientSecret     string
	RedirectURI      string
	AccessToken      string
	RefreshToken     string
	TGCustomFieldID  int
	LeadPipelineID   int
	LeadStatusID     int
	UseLongTermToken bool
}

func NewClient(cfg Config) *Client {
	retryClient := retryablehttp.NewClient()
	retryClient.RetryMax = 5
	retryClient.RetryWaitMin = 250 * time.Millisecond
	retryClient.RetryWaitMax = 10 * time.Second
	retryClient.Backoff = retryablehttp.LinearJitterBackoff
	// silence retryablehttp debug logs
	retryClient.Logger = nil

	cb := gobreaker.NewCircuitBreaker(gobreaker.Settings{
		Name:        "kommo",
		MaxRequests: 5,
		Interval:    30 * time.Second,
		Timeout:     10 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures > 5
		},
	})

	return &Client{
		baseURL:          cfg.BaseURL,
		clientID:         cfg.ClientID,
		clientSecret:     cfg.ClientSecret,
		redirectURI:      cfg.RedirectURI,
		accessToken:      cfg.AccessToken,
		refreshToken:     cfg.RefreshToken,
		tgCustomFieldID:  cfg.TGCustomFieldID,
		leadPipelineID:   cfg.LeadPipelineID,
		leadStatusID:     cfg.LeadStatusID,
		useLongTermToken: cfg.UseLongTermToken,
		httpClient:       retryClient,
		circuitBreaker:   cb,
	}
}

func (c *Client) doRequest(method, endpoint string, body interface{}) (*http.Response, error) {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal body: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, c.baseURL+endpoint, reqBody)
	if err != nil {
		return nil, fmt.Errorf("new request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.accessToken)
	req.Header.Set("Content-Type", "application/json")

	retryReq, err := retryablehttp.FromRequest(req)
	if err != nil {
		return nil, fmt.Errorf("from request: %w", err)
	}

	resp, err := c.circuitBreaker.Execute(func() (interface{}, error) {
		return c.httpClient.Do(retryReq)
	})

	if err != nil {
		return nil, err
	}

	httpResp := resp.(*http.Response)

	if httpResp.StatusCode == 401 {
		if c.useLongTermToken {
			bodyBytes, _ := io.ReadAll(httpResp.Body)
			httpResp.Body.Close()
			return nil, fmt.Errorf("unauthorized: long-term token expired or invalid: %s", string(bodyBytes))
		}

		if err := c.refreshAccessToken(); err != nil {
			return nil, fmt.Errorf("refresh token: %w", err)
		}

		req.Header.Set("Authorization", "Bearer "+c.accessToken)
		retryReq, _ := retryablehttp.FromRequest(req)
		httpResp, err = c.httpClient.Do(retryReq)
		if err != nil {
			return nil, err
		}
	}

	if httpResp.StatusCode >= 400 {
		bodyBytes, _ := io.ReadAll(httpResp.Body)
		httpResp.Body.Close()
		return nil, fmt.Errorf("kommo API error: status %d, body: %s", httpResp.StatusCode, string(bodyBytes))
	}

	return httpResp, nil
}

func (c *Client) refreshAccessToken() error {
	endpoint := "/oauth2/access_token"
	body := map[string]string{
		"client_id":     c.clientID,
		"client_secret": c.clientSecret,
		"grant_type":    "refresh_token",
		"refresh_token": c.refreshToken,
		"redirect_uri":  c.redirectURI,
	}

	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal body: %w", err)
	}

	req, err := http.NewRequest("POST", c.baseURL+endpoint, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("new request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("refresh token failed with status %d", resp.StatusCode)
	}

	var result struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}

	c.accessToken = result.AccessToken
	if result.RefreshToken != "" {
		c.refreshToken = result.RefreshToken
	}

	return nil
}


