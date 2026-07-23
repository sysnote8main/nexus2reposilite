package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

// ReposiliteClient handles communication with Reposilite repository
type ReposiliteClient struct {
	baseURL    string
	username   string
	password   string
	httpClient *http.Client
}

// NewReposiliteClient creates a new Reposilite API client
func NewReposiliteClient(baseURL, username, password string) *ReposiliteClient {
	return &ReposiliteClient{
		baseURL:  strings.TrimRight(baseURL, "/"),
		username: username,
		password: password,
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

// UploadAsset uploads a file to Reposilite
// repoPath is the destination repository name
// artifactPath is the full path within the repository (e.g., "com/example/lib/1.0.0/lib-1.0.0.jar")
func (c *ReposiliteClient) UploadAsset(repoName, artifactPath string, data []byte) error {
	// Construct the upload URL: <base>/<repo>/<path>
	encodedPath := buildUploadPath(repoName, artifactPath)
	u, err := url.Parse(c.baseURL + "/" + encodedPath)
	if err != nil {
		return fmt.Errorf("invalid upload URL: %w", err)
	}

	req, err := http.NewRequest(http.MethodPut, u.String(), bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("failed to create upload request: %w", err)
	}

	req.SetBasicAuth(c.username, c.password)
	req.Header.Set("Content-Type", "application/octet-stream")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("upload request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("upload returned status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// buildUploadPath constructs a URL-safe path by joining repo name and artifact path
func buildUploadPath(repoName, artifactPath string) string {
	// Clean the path to remove leading slashes and normalize
	cleanPath := strings.TrimLeft(artifactPath, "/")
	joined := path.Join(repoName, cleanPath)

	// Re-encode the entire path as URL segments
	parts := strings.Split(joined, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}
