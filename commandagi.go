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
	defaultBaseURL = "https://commandagi.com"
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
	ID            string   `json:"id"`
	ProjectID     string   `json:"projectId"`
	Name          string   `json:"name"`
	Seed          string   `json:"seed"`
	Version       int      `json:"version,omitempty"`
	Constraints   []any    `json:"constraints,omitempty"`
	Exemplars     []any    `json:"exemplars,omitempty"`
	Comparisons   []any    `json:"comparisons,omitempty"`
	PromptSummary *string  `json:"promptSummary,omitempty"`
	CreatedAt     *string  `json:"createdAt,omitempty"`
	UpdatedAt     *string  `json:"updatedAt,omitempty"`
}

// ProfileCreateParams holds parameters for creating a profile.
type ProfileCreateParams struct {
	ProjectID string `json:"projectId"`
	Name      string `json:"name"`
	Seed      string `json:"seed,omitempty"`
}

// ProfileUpdateParams holds parameters for updating a profile.
type ProfileUpdateParams struct {
	Name          string `json:"name,omitempty"`
	Seed          string `json:"seed,omitempty"`
	Constraints   []any  `json:"constraints,omitempty"`
	Exemplars     []any  `json:"exemplars,omitempty"`
	Comparisons   []any  `json:"comparisons,omitempty"`
	PromptSummary string `json:"promptSummary,omitempty"`
}

// ProfileListResponse wraps the list profiles response.
type ProfileListResponse struct {
	Profiles []Profile `json:"profiles"`
}

// EvalParams holds parameters for evaluating content.
type EvalParams struct {
	FrameURL  string    `json:"frameUrl"`
	Embedding []float64 `json:"embedding,omitempty"`
}

// EvalResult holds the result of an evaluation.
type EvalResult struct {
	Score      float64     `json:"score"`
	Confidence float64     `json:"confidence"`
	Details    EvalDetails `json:"details"`
}

// EvalDetails holds detailed scoring information.
type EvalDetails struct {
	LatentScore        *float64 `json:"latentScore"`
	ConstraintMatch    int      `json:"constraintMatch"`
	ExemplarSimilarity *float64 `json:"exemplarSimilarity"`
}

// ExportResult holds the result of a full profile export.
type ExportResult struct {
	ID            string         `json:"id"`
	ProjectID     string         `json:"projectId"`
	Name          string         `json:"name"`
	Seed          *string        `json:"seed"`
	Version       int            `json:"version"`
	Constraints   []any          `json:"constraints"`
	Exemplars     []any          `json:"exemplars"`
	Comparisons   []any          `json:"comparisons"`
	PromptSummary *string        `json:"promptSummary"`
	Metadata      ExportMetadata `json:"metadata"`
}

// ExportMetadata holds export metadata.
type ExportMetadata struct {
	CreatedAt  *string `json:"createdAt"`
	UpdatedAt  *string `json:"updatedAt"`
	ExportedAt string  `json:"exportedAt"`
	Version    string  `json:"version"`
}

// ExportMinimalResult holds the result of a minimal profile export.
type ExportMinimalResult struct {
	ID         string                 `json:"id"`
	Name       string                 `json:"name"`
	Seed       *string                `json:"seed"`
	Snapshot   ExportMinimalSnapshot  `json:"snapshot"`
	ExportedAt string                 `json:"exportedAt"`
}

// ExportMinimalSnapshot holds the snapshot counts.
type ExportMinimalSnapshot struct {
	PromptSummary   *string `json:"promptSummary"`
	ExemplarCount   int     `json:"exemplarCount"`
	ComparisonCount int     `json:"comparisonCount"`
	ConstraintCount int     `json:"constraintCount"`
}

// DeleteResult holds the response from deleting a profile.
type DeleteResult struct {
	Success bool `json:"success"`
}

// APIError represents an API error response.
type APIError struct {
	ErrorType string `json:"error"`
	Message   string `json:"message"`
	Status    int    `json:"-"`
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("%s: %s", e.ErrorType, e.Message)
	}
	return e.ErrorType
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
	if err := c.doRequest("POST", "/api/v1/profiles", params, &profile); err != nil {
		return nil, err
	}
	return &profile, nil
}

// GetProfile retrieves a profile by ID.
func (c *Client) GetProfile(id string) (*Profile, error) {
	var profile Profile
	if err := c.doRequest("GET", "/api/v1/profiles/"+id, nil, &profile); err != nil {
		return nil, err
	}
	return &profile, nil
}

// UpdateProfile updates a profile.
func (c *Client) UpdateProfile(id string, params ProfileUpdateParams) (*Profile, error) {
	var profile Profile
	if err := c.doRequest("PATCH", "/api/v1/profiles/"+id, params, &profile); err != nil {
		return nil, err
	}
	return &profile, nil
}

// DeleteProfile deletes a profile.
func (c *Client) DeleteProfile(id string) error {
	var result DeleteResult
	return c.doRequest("DELETE", "/api/v1/profiles/"+id, nil, &result)
}

// ListProfiles lists all profiles for the authenticated user.
// Optionally filter by projectID (pass empty string for all).
func (c *Client) ListProfiles(projectID string) ([]Profile, error) {
	path := "/api/v1/profiles"
	if projectID != "" {
		path += "?projectId=" + projectID
	}
	var resp ProfileListResponse
	if err := c.doRequest("GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Profiles, nil
}

// Eval evaluates content against a profile.
func (c *Client) Eval(profileID string, params EvalParams) (*EvalResult, error) {
	var result EvalResult
	if err := c.doRequest("POST", "/api/v1/profiles/"+profileID+"/eval", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Export exports a profile in full format.
func (c *Client) Export(profileID string) (*ExportResult, error) {
	var result ExportResult
	if err := c.doRequest("GET", "/api/v1/profiles/"+profileID+"/export?format=json", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ExportMinimal exports a profile in minimal format.
func (c *Client) ExportMinimal(profileID string) (*ExportMinimalResult, error) {
	var result ExportMinimalResult
	if err := c.doRequest("GET", "/api/v1/profiles/"+profileID+"/export?format=minimal", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
