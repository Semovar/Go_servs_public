package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.uber.org/zap"
)

// AnalyticsClient клиент для Analytics Service
type AnalyticsClient struct {
	baseURL    string
	httpClient *http.Client
	logger     *zap.Logger
}

// NewAnalyticsClient создает новый клиент для Analytics Service
func NewAnalyticsClient(baseURL string, timeout time.Duration, logger *zap.Logger) (*AnalyticsClient, error) {
	if baseURL == "" {
		return nil, fmt.Errorf("analytics service base URL is required")
	}

	return &AnalyticsClient{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: timeout,
		},
		logger: logger,
	}, nil
}

// DoRequest выполняет HTTP запрос к Analytics Service
func (c *AnalyticsClient) DoRequest(
	ctx context.Context,
	method string,
	path string,
	body interface{},
	tenantID string,
	userID string,
) (interface{}, error) {
	reqURL := c.baseURL + path

	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = strings.NewReader(string(jsonData))
	}

	req, err := http.NewRequestWithContext(ctx, method, reqURL, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Headers
	req.Header.Set("Content-Type", "application/json")
	if tenantID != "" {
		req.Header.Set("X-Tenant-ID", tenantID)
	}
	if userID != "" {
		req.Header.Set("X-User-ID", userID)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("analytics service error: status %d, body: %s", resp.StatusCode, string(respBody))
	}

	var result interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return result, nil
}

// GetUserSummary получает сводку пользователя с трендами
func (c *AnalyticsClient) GetUserSummary(ctx context.Context, tenantID, userID string, params map[string]string) (interface{}, error) {
	path := "/api/v1/analytics/user-summary"
	if len(params) > 0 {
		query := make([]string, 0, len(params))
		for k, v := range params {
			if v != "" {
				query = append(query, fmt.Sprintf("%s=%s", k, url.QueryEscape(v)))
			}
		}
		if len(query) > 0 {
			path += "?" + strings.Join(query, "&")
		}
	}

	// Add user_id to query if not in params
	if userID != "" {
		if !strings.Contains(path, "user_id=") {
			separator := "?"
			if strings.Contains(path, "?") {
				separator = "&"
			}
			path += separator + "user_id=" + url.QueryEscape(userID)
		}
	}

	return c.DoRequest(ctx, "GET", path, nil, tenantID, userID)
}

// GetTrends получает тренды для пользователя
func (c *AnalyticsClient) GetTrends(ctx context.Context, tenantID, userID string, params map[string]string) (interface{}, error) {
	path := "/api/v1/analytics/trends"
	if len(params) > 0 {
		query := make([]string, 0, len(params))
		for k, v := range params {
			if v != "" {
				query = append(query, fmt.Sprintf("%s=%s", k, url.QueryEscape(v)))
			}
		}
		if len(query) > 0 {
			path += "?" + strings.Join(query, "&")
		}
	}

	if userID != "" {
		separator := "?"
		if strings.Contains(path, "?") {
			separator = "&"
		}
		path += separator + "user_id=" + url.QueryEscape(userID)
	}

	return c.DoRequest(ctx, "GET", path, nil, tenantID, userID)
}

// GetBudget получает статус бюджета
func (c *AnalyticsClient) GetBudget(ctx context.Context, tenantID, userID string, params map[string]string) (interface{}, error) {
	path := "/api/v1/analytics/budget"
	if len(params) > 0 {
		query := make([]string, 0, len(params))
		for k, v := range params {
			if v != "" {
				query = append(query, fmt.Sprintf("%s=%s", k, url.QueryEscape(v)))
			}
		}
		if len(query) > 0 {
			path += "?" + strings.Join(query, "&")
		}
	}

	if userID != "" {
		separator := "?"
		if strings.Contains(path, "?") {
			separator = "&"
		}
		path += separator + "user_id=" + url.QueryEscape(userID)
	}

	return c.DoRequest(ctx, "GET", path, nil, tenantID, userID)
}

// GetForecast получает прогноз для пользователя
func (c *AnalyticsClient) GetForecast(ctx context.Context, tenantID, userID string, params map[string]string) (interface{}, error) {
	path := "/api/v1/analytics/forecast"
	if len(params) > 0 {
		query := make([]string, 0, len(params))
		for k, v := range params {
			if v != "" {
				query = append(query, fmt.Sprintf("%s=%s", k, url.QueryEscape(v)))
			}
		}
		if len(query) > 0 {
			path += "?" + strings.Join(query, "&")
		}
	}

	if userID != "" {
		separator := "?"
		if strings.Contains(path, "?") {
			separator = "&"
		}
		path += separator + "user_id=" + url.QueryEscape(userID)
	}

	return c.DoRequest(ctx, "GET", path, nil, tenantID, userID)
}

// GetAnomalies получает обнаруженные аномалии
func (c *AnalyticsClient) GetAnomalies(ctx context.Context, tenantID, userID string, params map[string]string) (interface{}, error) {
	path := "/api/v1/analytics/anomalies"
	if len(params) > 0 {
		query := make([]string, 0, len(params))
		for k, v := range params {
			if v != "" {
				query = append(query, fmt.Sprintf("%s=%s", k, url.QueryEscape(v)))
			}
		}
		if len(query) > 0 {
			path += "?" + strings.Join(query, "&")
		}
	}

	if userID != "" {
		separator := "?"
		if strings.Contains(path, "?") {
			separator = "&"
		}
		path += separator + "user_id=" + url.QueryEscape(userID)
	}

	return c.DoRequest(ctx, "GET", path, nil, tenantID, userID)
}


