// Copyright 2026 Rumen Damyanov <contact@rumenx.com>
// SPDX-License-Identifier: Apache-2.0

package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

type ListInfo struct {
	Name    string `json:"name"`
	Entries int    `json:"entries"`
}

type ListDetail struct {
	Name    string   `json:"name"`
	Entries []string `json:"entries"`
}

type HealthStatus struct {
	Status string `json:"status"`
}

func NewClient(baseURL, apiKey string, timeout time.Duration) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) GetLists() ([]ListInfo, error) {
	var lists []ListInfo
	err := c.doJSON("GET", "/api/v1/lists", nil, &lists)
	return lists, err
}

func (c *Client) GetList(name string) (*ListDetail, error) {
	var detail ListDetail
	err := c.doJSON("GET", "/api/v1/lists/"+name, nil, &detail)
	return &detail, err
}

func (c *Client) AddEntry(listName, ip string) error {
	body := fmt.Sprintf(`{"ip":"%s"}`, ip)
	return c.doJSON("POST", "/api/v1/lists/"+listName+"/entries", strings.NewReader(body), nil)
}

func (c *Client) RemoveEntry(listName, ip string) error {
	return c.doJSON("DELETE", "/api/v1/lists/"+listName+"/entries/"+ip, nil, nil)
}

func (c *Client) Reload() error {
	return c.doJSON("POST", "/api/v1/reload", nil, nil)
}

func (c *Client) Health() (*HealthStatus, error) {
	var status HealthStatus
	err := c.doJSON("GET", "/health", nil, &status)
	return &status, err
}

func (c *Client) doJSON(method, path string, body io.Reader, result any) error {
	req, err := http.NewRequest(method, c.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("User-Agent", "apache-waf-ui/1.0")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error %d: %s", resp.StatusCode, string(b))
	}

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}
