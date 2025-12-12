package clients

import (
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestParserClient_NewParserClient(t *testing.T) {
	logger := zap.NewNop()
	client, err := NewParserClient("http://localhost:8082", time.Second, logger)
	if err != nil {
		t.Fatalf("Failed to create ParserClient: %v", err)
	}
	if client == nil {
		t.Fatal("ParserClient is nil")
	}
}

// Note: Tests for UploadFile, GetResult, CommitResult methods should use
// httptest.Server to mock the Parser service responses.

