package clients

import (
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestNewCoreClient(t *testing.T) {
	logger := zap.NewNop()
	client, err := NewCoreClient("http://localhost:8081", time.Second, logger)
	if err != nil {
		t.Fatalf("Failed to create CoreClient: %v", err)
	}
	if client == nil {
		t.Fatal("CoreClient is nil")
	}
	if client.baseURL != "http://localhost:8081" {
		t.Errorf("Expected baseURL to be 'http://localhost:8081', got '%s'", client.baseURL)
	}
}

func TestNewParserClient(t *testing.T) {
	logger := zap.NewNop()
	client, err := NewParserClient("http://localhost:8082", time.Second, logger)
	if err != nil {
		t.Fatalf("Failed to create ParserClient: %v", err)
	}
	if client == nil {
		t.Fatal("ParserClient is nil")
	}
	if client.baseURL != "http://localhost:8082" {
		t.Errorf("Expected baseURL to be 'http://localhost:8082', got '%s'", client.baseURL)
	}
}

// Note: Integration tests for DoRequest methods should use httptest.Server
// to mock the actual HTTP responses from Core/Parser services.

