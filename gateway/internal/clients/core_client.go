package clients

import (
	"bytes"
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

// APIError represents an error response from the API
type APIError struct {
	StatusCode int
	Message    string
	Details    []string
}

func (e *APIError) Error() string {
	return e.Message
}

type CoreClient struct {
	baseURL string
	client  *http.Client
	logger  *zap.Logger
}

func NewCoreClient(baseURL string, timeout time.Duration, logger *zap.Logger) (*CoreClient, error) {
	if baseURL == "" {
		return nil, fmt.Errorf("core service base URL is required but was empty")
	}
	return &CoreClient{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: timeout,
		},
		logger: logger,
	}, nil
}

func (c *CoreClient) doRequestRaw(ctx context.Context, method, path string, body interface{}, tenantID, userID string) (*http.Response, error) {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	fullURL := c.baseURL + path
	c.logger.Debug("making request to core service",
		zap.String("method", method),
		zap.String("url", fullURL),
		zap.String("path", path),
		zap.String("base_url", c.baseURL),
	)

	req, err := http.NewRequestWithContext(ctx, method, fullURL, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if tenantID != "" {
		req.Header.Set("X-Tenant-ID", tenantID)
	}
	if userID != "" {
		req.Header.Set("X-User-ID", userID)
	}
	
	// Передаем роли из контекста (если есть)
	if roles, ok := ctx.Value("roles").([]string); ok && len(roles) > 0 {
		rolesHeader := strings.Join(roles, ",")
		req.Header.Set("X-User-Roles", rolesHeader)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		// Check if context was cancelled (timeout or client disconnect)
		if ctx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("request timeout: %w", err)
		}
		if ctx.Err() == context.Canceled {
			return nil, fmt.Errorf("request cancelled: %w", err)
		}
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}

	return resp, nil
}

func (c *CoreClient) DoRequest(ctx context.Context, method, path string, body interface{}, tenantID, userID string) (interface{}, error) {
	resp, err := c.doRequestRaw(ctx, method, path, body, tenantID, userID)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return c.parseResponse(resp)
}

func (c *CoreClient) CreateTransaction(ctx context.Context, tenantID, userID string, transaction interface{}) (interface{}, error) {
	return c.DoRequest(ctx, "POST", "/api/v1/transactions", transaction, tenantID, userID)
}

func (c *CoreClient) BatchCreateTransactions(ctx context.Context, tenantID, userID string, batch interface{}) (interface{}, error) {
	return c.DoRequest(ctx, "POST", "/api/v1/transactions/batch", batch, tenantID, userID)
}

func (c *CoreClient) ListTransactions(ctx context.Context, tenantID, userID string, params map[string]string) (interface{}, error) {
	path := "/api/v1/transactions"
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

	return c.DoRequest(ctx, "GET", path, nil, tenantID, userID)
}

func (c *CoreClient) GetTransaction(ctx context.Context, tenantID, userID, id string) (interface{}, error) {
	return c.DoRequest(ctx, "GET", fmt.Sprintf("/api/v1/transactions/%s", id), nil, tenantID, userID)
}

func (c *CoreClient) UpdateTransaction(ctx context.Context, tenantID, userID, id string, patch interface{}) (interface{}, error) {
	return c.DoRequest(ctx, "PATCH", fmt.Sprintf("/api/v1/transactions/%s", id), patch, tenantID, userID)
}

func (c *CoreClient) DeleteTransaction(ctx context.Context, tenantID, userID, id string) error {
	resp, err := c.doRequestRaw(ctx, "DELETE", fmt.Sprintf("/api/v1/transactions/%s", id), nil, tenantID, userID)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}

func (c *CoreClient) ListAccounts(ctx context.Context, tenantID, userID string, params map[string]string) (interface{}, error) {
	path := "/api/v1/accounts"
	if len(params) > 0 {
		path += "?"
		first := true
		for k, v := range params {
			if !first {
				path += "&"
			}
			path += fmt.Sprintf("%s=%s", k, v)
			first = false
		}
	}

	return c.DoRequest(ctx, "GET", path, nil, tenantID, userID)
}

func (c *CoreClient) CreateAccount(ctx context.Context, tenantID, userID string, account interface{}) (interface{}, error) {
	return c.DoRequest(ctx, "POST", "/api/v1/accounts", account, tenantID, userID)
}

func (c *CoreClient) GetAccountByID(ctx context.Context, tenantID, userID, accountID string) (interface{}, error) {
	return c.DoRequest(ctx, "GET", fmt.Sprintf("/api/v1/accounts/%s", accountID), nil, tenantID, userID)
}

func (c *CoreClient) UpdateAccount(ctx context.Context, tenantID, userID, accountID string, account interface{}) (interface{}, error) {
	return c.DoRequest(ctx, "PUT", fmt.Sprintf("/api/v1/accounts/%s", accountID), account, tenantID, userID)
}

func (c *CoreClient) DeleteAccount(ctx context.Context, tenantID, userID, accountID string) error {
	_, err := c.DoRequest(ctx, "DELETE", fmt.Sprintf("/api/v1/accounts/%s", accountID), nil, tenantID, userID)
	return err
}

func (c *CoreClient) ListBanks(ctx context.Context, tenantID, userID string) (interface{}, error) {
	return c.DoRequest(ctx, "GET", "/api/v1/banks", nil, tenantID, userID)
}

func (c *CoreClient) CreateBank(ctx context.Context, tenantID, userID string, bank interface{}) (interface{}, error) {
	return c.DoRequest(ctx, "POST", "/api/v1/banks", bank, tenantID, userID)
}

func (c *CoreClient) GetBankByID(ctx context.Context, tenantID, userID, bankID string) (interface{}, error) {
	return c.DoRequest(ctx, "GET", fmt.Sprintf("/api/v1/banks/%s", bankID), nil, tenantID, userID)
}

func (c *CoreClient) UpdateBank(ctx context.Context, tenantID, userID, bankID string, bank interface{}) (interface{}, error) {
	return c.DoRequest(ctx, "PUT", fmt.Sprintf("/api/v1/banks/%s", bankID), bank, tenantID, userID)
}

func (c *CoreClient) DeleteBank(ctx context.Context, tenantID, userID, bankID string) error {
	_, err := c.DoRequest(ctx, "DELETE", fmt.Sprintf("/api/v1/banks/%s", bankID), nil, tenantID, userID)
	return err
}

func (c *CoreClient) ListCategories(ctx context.Context, tenantID, userID string) (interface{}, error) {
	return c.DoRequest(ctx, "GET", "/api/v1/categories", nil, tenantID, userID)
}

func (c *CoreClient) CreateCategory(ctx context.Context, tenantID, userID string, category interface{}) (interface{}, error) {
	return c.DoRequest(ctx, "POST", "/api/v1/categories", category, tenantID, userID)
}

func (c *CoreClient) GetCategoryByID(ctx context.Context, tenantID, userID, categoryID string) (interface{}, error) {
	return c.DoRequest(ctx, "GET", fmt.Sprintf("/api/v1/categories/%s", categoryID), nil, tenantID, userID)
}

func (c *CoreClient) UpdateCategory(ctx context.Context, tenantID, userID, categoryID string, category interface{}) (interface{}, error) {
	return c.DoRequest(ctx, "PUT", fmt.Sprintf("/api/v1/categories/%s", categoryID), category, tenantID, userID)
}

func (c *CoreClient) DeleteCategory(ctx context.Context, tenantID, userID, categoryID string) error {
	_, err := c.DoRequest(ctx, "DELETE", fmt.Sprintf("/api/v1/categories/%s", categoryID), nil, tenantID, userID)
	return err
}

func (c *CoreClient) ListSupercategories(ctx context.Context, tenantID, userID string) (interface{}, error) {
	return c.DoRequest(ctx, "GET", "/api/v1/supercategories", nil, tenantID, userID)
}

func (c *CoreClient) CreateSupercategory(ctx context.Context, tenantID, userID string, supercategory interface{}) (interface{}, error) {
	return c.DoRequest(ctx, "POST", "/api/v1/supercategories", supercategory, tenantID, userID)
}

func (c *CoreClient) GetSupercategoryByID(ctx context.Context, tenantID, userID, supercategoryID string) (interface{}, error) {
	return c.DoRequest(ctx, "GET", fmt.Sprintf("/api/v1/supercategories/%s", supercategoryID), nil, tenantID, userID)
}

func (c *CoreClient) UpdateSupercategory(ctx context.Context, tenantID, userID, supercategoryID string, supercategory interface{}) (interface{}, error) {
	return c.DoRequest(ctx, "PUT", fmt.Sprintf("/api/v1/supercategories/%s", supercategoryID), supercategory, tenantID, userID)
}

func (c *CoreClient) DeleteSupercategory(ctx context.Context, tenantID, userID, supercategoryID string) error {
	_, err := c.DoRequest(ctx, "DELETE", fmt.Sprintf("/api/v1/supercategories/%s", supercategoryID), nil, tenantID, userID)
	return err
}

func (c *CoreClient) ListGoals(ctx context.Context, tenantID, userID string) (interface{}, error) {
	return c.DoRequest(ctx, "GET", "/api/v1/goals", nil, tenantID, userID)
}

func (c *CoreClient) CreateGoal(ctx context.Context, tenantID, userID string, goal interface{}) (interface{}, error) {
	return c.DoRequest(ctx, "POST", "/api/v1/goals", goal, tenantID, userID)
}

func (c *CoreClient) GetGoalByID(ctx context.Context, tenantID, userID, goalID string) (interface{}, error) {
	return c.DoRequest(ctx, "GET", fmt.Sprintf("/api/v1/goals/%s", goalID), nil, tenantID, userID)
}

func (c *CoreClient) UpdateGoal(ctx context.Context, tenantID, userID, goalID string, goal interface{}) (interface{}, error) {
	return c.DoRequest(ctx, "PUT", fmt.Sprintf("/api/v1/goals/%s", goalID), goal, tenantID, userID)
}

func (c *CoreClient) DeleteGoal(ctx context.Context, tenantID, userID, goalID string) error {
	_, err := c.DoRequest(ctx, "DELETE", fmt.Sprintf("/api/v1/goals/%s", goalID), nil, tenantID, userID)
	return err
}

func (c *CoreClient) GetGoalContributions(ctx context.Context, tenantID, userID, goalID string) (interface{}, error) {
	return c.DoRequest(ctx, "GET", fmt.Sprintf("/api/v1/goals/%s/contributions", goalID), nil, tenantID, userID)
}

func (c *CoreClient) GetAnalyticsSummary(ctx context.Context, tenantID, userID string, params map[string]string) (interface{}, error) {
	path := "/api/v1/analytics/summary"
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

	return c.DoRequest(ctx, "GET", path, nil, tenantID, userID)
}

func (c *CoreClient) GetCategoryAggregation(ctx context.Context, tenantID, userID string, params map[string]string) (interface{}, error) {
	path := "/api/v1/analytics/categories"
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

	return c.DoRequest(ctx, "GET", path, nil, tenantID, userID)
}

func (c *CoreClient) GetMonthlyTrends(ctx context.Context, tenantID, userID string, params map[string]string) (interface{}, error) {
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

	return c.DoRequest(ctx, "GET", path, nil, tenantID, userID)
}

func (c *CoreClient) GetTopCategories(ctx context.Context, tenantID, userID string, params map[string]string) (interface{}, error) {
	path := "/api/v1/analytics/top-categories"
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

	return c.DoRequest(ctx, "GET", path, nil, tenantID, userID)
}

func (c *CoreClient) parseResponse(resp *http.Response) (interface{}, error) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		var errResp map[string]interface{}
		if err := json.Unmarshal(body, &errResp); err == nil {
			// Extract error message and details from response
			message := "API error"
			if msg, ok := errResp["error"].(string); ok {
				message = msg
			} else if msg, ok := errResp["message"].(string); ok {
				message = msg
			}

			var details []string
			if det, ok := errResp["details"].([]interface{}); ok {
				details = make([]string, len(det))
				for i, d := range det {
					if str, ok := d.(string); ok {
						details[i] = str
					}
				}
			}

			return nil, &APIError{
				StatusCode: resp.StatusCode,
				Message:    message,
				Details:    details,
			}
		}
		// If we can't parse JSON, return generic error with status code
		return nil, &APIError{
			StatusCode: resp.StatusCode,
			Message:    fmt.Sprintf("API error: %s", string(body)),
			Details:    []string{},
		}
	}

	// For 204 No Content, return nil without trying to parse JSON
	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}

	// Skip JSON parsing if body is empty
	if len(body) == 0 {
		return nil, nil
	}

	var result interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return result, nil
}

// ListCalculators возвращает список доступных калькуляторов
func (c *CoreClient) ListCalculators(ctx context.Context, tenantID, userID string) (interface{}, error) {
	return c.DoRequest(ctx, "GET", "/api/v1/calculators", nil, tenantID, userID)
}

// Calculate выполняет расчет через калькулятор
func (c *CoreClient) Calculate(ctx context.Context, tenantID, userID, calculatorName string, params map[string]interface{}) (interface{}, error) {
	path := fmt.Sprintf("/api/v1/calculators/%s", calculatorName)
	return c.DoRequest(ctx, "POST", path, params, tenantID, userID)
}

