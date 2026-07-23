package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// NexusClient handles communication with Nexus Repository Manager 3 REST API
type NexusClient struct {
	baseURL    string
	username   string
	password   string
	httpClient *http.Client
}

// NewNexusClient creates a new Nexus API client
func NewNexusClient(baseURL, username, password string) *NexusClient {
	return &NexusClient{
		baseURL:  strings.TrimRight(baseURL, "/"),
		username: username,
		password: password,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// FetchAllAssets retrieves all assets from a repository using pagination,
// and saves them to BoltDB via the provided storage
func (c *NexusClient) FetchAllAssets(repository string, storage *Storage, progress func(fetched, total int)) error {
	continuationToken := ""
	fetched := 0

	for {
		resp, err := c.fetchPage(repository, continuationToken)
		if err != nil {
			return fmt.Errorf("failed to fetch assets page: %w", err)
		}

		for _, item := range resp.Items {
			if err := storage.SaveAsset(item); err != nil {
				return fmt.Errorf("failed to save asset %s: %w", item.Path, err)
			}
			fetched++
			if progress != nil {
				progress(fetched, 0)
			}
		}

		if resp.ContinuationToken == "" {
			break
		}
		continuationToken = resp.ContinuationToken
	}

	return nil
}

func (c *NexusClient) fetchPage(repository, continuationToken string) (*NexusAssetsResponse, error) {
	u, err := url.Parse(c.baseURL + "/service/rest/v1/assets")
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	q := u.Query()
	q.Set("repository", repository)
	if continuationToken != "" {
		q.Set("continuationToken", continuationToken)
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.SetBasicAuth(c.username, c.password)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("Nexus API returned status %d: %s", resp.StatusCode, string(body))
	}

	var result NexusAssetsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// DownloadAsset downloads the content of an asset from Nexus
func (c *NexusClient) DownloadAsset(downloadURL string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, downloadURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create download request: %w", err)
	}

	req.SetBasicAuth(c.username, c.password)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("download returned status %d: %s", resp.StatusCode, string(body))
	}

	return io.ReadAll(resp.Body)
}
