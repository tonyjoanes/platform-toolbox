package azure

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const apiVersion = "7.1"

// Client is an authenticated Azure DevOps REST API client.
type Client struct {
	org        string
	project    string
	httpClient *http.Client
	authHeader string
}

// NewClient creates a new Azure DevOps client authenticated via PAT.
func NewClient(org, project, pat string) *Client {
	// Basic auth: empty username + PAT as password, base64 encoded
	encoded := base64.StdEncoding.EncodeToString([]byte(":" + pat))
	return &Client{
		org:        org,
		project:    project,
		authHeader: "Basic " + encoded,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// baseURL returns the base API URL for the configured org/project.
func (c *Client) baseURL() string {
	return fmt.Sprintf("https://dev.azure.com/%s/%s/_apis", c.org, c.project)
}

// get performs an authenticated GET request and decodes the JSON response into dest.
func (c *Client) get(path string, dest any) error {
	url := fmt.Sprintf("%s%s?api-version=%s", c.baseURL(), path, apiVersion)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("building request: %w", err)
	}

	req.Header.Set("Authorization", c.authHeader)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("executing request to %s: %w", url, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response body: %w", err)
	}

	if resp.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("authentication failed — check your AZURE_DEVOPS_PAT token and that it has 'Read' access to Build pipelines")
	}
	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("resource not found — verify --org (%q) and --project (%q) are correct", c.org, c.project)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Azure DevOps API returned HTTP %d: %s", resp.StatusCode, string(body))
	}

	if err := json.Unmarshal(body, dest); err != nil {
		return fmt.Errorf("decoding response: %w", err)
	}

	return nil
}
