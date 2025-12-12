package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"

	"go.uber.org/zap"
)

type ParserClient struct {
	baseURL string
	client  *http.Client
	logger  *zap.Logger
}

func NewParserClient(baseURL string, timeout time.Duration, logger *zap.Logger) (*ParserClient, error) {
	return &ParserClient{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: timeout,
		},
		logger: logger,
	}, nil
}

func (c *ParserClient) UploadFile(ctx context.Context, tenantID string, file io.Reader, filename, accountID string) (interface{}, error) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// Add file
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return nil, fmt.Errorf("failed to create form file: %w", err)
	}

	if _, err := io.Copy(part, file); err != nil {
		return nil, fmt.Errorf("failed to copy file: %w", err)
	}

	// Add account_id
	if err := writer.WriteField("account_id", accountID); err != nil {
		return nil, fmt.Errorf("failed to write account_id field: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("failed to close writer: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/v1/parser/upload", &buf)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	if tenantID != "" {
		req.Header.Set("X-Tenant-ID", tenantID)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	return c.parseResponse(resp)
}

func (c *ParserClient) GetResult(ctx context.Context, tenantID, jobID string) (interface{}, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/api/v1/parser/result/"+jobID, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if tenantID != "" {
		req.Header.Set("X-Tenant-ID", tenantID)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	return c.parseResponse(resp)
}

func (c *ParserClient) Commit(ctx context.Context, tenantID, jobID string) (interface{}, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/v1/parser/commit/"+jobID, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if tenantID != "" {
		req.Header.Set("X-Tenant-ID", tenantID)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	return c.parseResponse(resp)
}

func (c *ParserClient) parseResponse(resp *http.Response) (interface{}, error) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		var errResp map[string]interface{}
		if err := json.Unmarshal(body, &errResp); err == nil {
			message, _ := errResp["error"].(string)
			details, _ := errResp["details"].([]interface{})
			
			detailsStr := make([]string, len(details))
			for i, d := range details {
				detailsStr[i] = fmt.Sprint(d)
			}

			return nil, &APIError{
				StatusCode: resp.StatusCode,
				Message:    message,
				Details:    detailsStr,
			}
		}
		return nil, &APIError{
			StatusCode: resp.StatusCode,
			Message:    fmt.Sprintf("API error: status %d", resp.StatusCode),
			Details:    []string{string(body)},
		}
	}

	var result interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return result, nil
}

