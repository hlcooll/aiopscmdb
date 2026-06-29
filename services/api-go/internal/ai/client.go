package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"aiops-cmdb/services/api-go/internal/domain"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 65 * time.Second,
		},
	}
}

func (c *Client) Diagnose(ctx context.Context, alert domain.Alert, fallback domain.DiagnosisSummary) (domain.DiagnosisSummary, error) {
	payload := map[string]any{
		"alert": map[string]any{
			"id":       alert.ID,
			"level":    alert.Level,
			"title":    alert.Title,
			"source":   alert.Source,
			"app":      alert.App,
			"owner":    alert.Owner,
			"asset_id": alert.AssetID,
			"raw":      alert.RawEvent,
		},
		"context": fallback.ContextSnapshot,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fallback, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/internal/ai/diagnose", bytes.NewReader(body))
	if err != nil {
		return fallback, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fallback, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fallback, fmt.Errorf("ai service returned %s", resp.Status)
	}

	var result domain.DiagnosisSummary
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fallback, err
	}
	return result, nil
}

func (c *Client) Chat(ctx context.Context, input domain.ChatRequest) (domain.ChatResponse, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return domain.ChatResponse{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/internal/ai/chat", bytes.NewReader(body))
	if err != nil {
		return domain.ChatResponse{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return domain.ChatResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return domain.ChatResponse{}, fmt.Errorf("ai service returned %s", resp.Status)
	}

	var result domain.ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return domain.ChatResponse{}, err
	}
	return result, nil
}

func (c *Client) Health(ctx context.Context) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/healthz", nil)
	if err != nil {
		return false
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}
