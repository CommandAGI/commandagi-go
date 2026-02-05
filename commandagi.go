// Package commandagi provides the official Go SDK for commandAGI.
// Command the AGI with taste.
package commandagi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	defaultBaseURL = "https://api.commandagi.com"
	userAgent      = "commandagi-go/0.1.0"
)

// Client is the commandAGI API client.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// Config holds configuration for the Client.
type Config struct {
	APIKey  string
	BaseURL string
	Timeout time.Duration
}

// NewClient creates a new commandAGI client.
func NewClient(cfg Config) (*Client, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("API key is required")
	}

	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	return &Client{
		apiKey:  cfg.APIKey,
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}, nil
}

// Profile represents a taste profile.
type Profile struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Version   string         `json:"version"`
	Branch    string         `json:"branch"`
	CreatedAt string         `json:"created_at"`
	UpdatedAt string         `json:"updated_at"`
	Stats     ProfileStats   `json:"stats"`
	Scoring   ProfileScoring `json:"scoring"`
}

// ProfileStats holds profile statistics.
type ProfileStats struct {
	TotalLabels      int      `json:"total_labels"`
	TotalComparisons int      `json:"total_comparisons"`
	Dimensions       []string `json:"dimensions"`
}

// ProfileScoring holds scoring model info.
type ProfileScoring struct {
	Model      string  `json:"model"`
	Confidence float64 `json:"confidence"`
}

// ProfileCreateParams holds parameters for creating a profile.
type ProfileCreateParams struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// ProfileUpdateParams holds parameters for updating a profile.
type ProfileUpdateParams struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
}

// EvalParams holds parameters for evaluating content.
type EvalParams struct {
	FrameURL   string   `json:"frame_url"`
	Dimensions []string `json:"dimensions,omitempty"`
}

// EvalResult holds the result of an evaluation.
type EvalResult struct {
	Score      float64            `json:"score"`
	Confidence float64            `json:"confidence"`
	Dimensions map[string]float64 `json:"dimensions,omitempty"`
}

// APIError represents an API error response.
type APIError struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Status  int    `json:"status"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s: %s", e.Error, e.Message)
}

func (c *Client) doRequest(method, path string, body interface{}, result interface{}) error {
	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequest(method, c.baseURL+path, reqBody)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		var apiErr APIError
		if err := json.Unmarshal(respBody, &apiErr); err != nil {
			return fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
		}
		apiErr.Status = resp.StatusCode
		return &apiErr
	}

	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("failed to unmarshal response: %w", err)
		}
	}

	return nil
}

// CreateProfile creates a new taste profile.
func (c *Client) CreateProfile(params ProfileCreateParams) (*Profile, error) {
	var profile Profile
	if err := c.doRequest("POST", "/v1/profiles", params, &profile); err != nil {
		return nil, err
	}
	return &profile, nil
}

// GetProfile retrieves a profile by ID.
func (c *Client) GetProfile(id string) (*Profile, error) {
	var profile Profile
	if err := c.doRequest("GET", "/v1/profiles/"+id, nil, &profile); err != nil {
		return nil, err
	}
	return &profile, nil
}

// UpdateProfile updates a profile.
func (c *Client) UpdateProfile(id string, params ProfileUpdateParams) (*Profile, error) {
	var profile Profile
	if err := c.doRequest("PATCH", "/v1/profiles/"+id, params, &profile); err != nil {
		return nil, err
	}
	return &profile, nil
}

// DeleteProfile deletes a profile.
func (c *Client) DeleteProfile(id string) error {
	return c.doRequest("DELETE", "/v1/profiles/"+id, nil, nil)
}

// ListProfiles lists all profiles.
func (c *Client) ListProfiles() ([]Profile, error) {
	var profiles []Profile
	if err := c.doRequest("GET", "/v1/profiles", nil, &profiles); err != nil {
		return nil, err
	}
	return profiles, nil
}

// Eval evaluates content against a profile.
func (c *Client) Eval(profileID string, params EvalParams) (*EvalResult, error) {
	var result EvalResult
	if err := c.doRequest("POST", "/v1/profiles/"+profileID+"/eval", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
