package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gateway/internal/clients"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func setupTestRouter(h *Handlers) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	// Health endpoint
	router.GET("/healthz", h.Health)
	
	// Auth endpoints
	auth := router.Group("/api/v1/auth")
	{
		auth.POST("/register", h.Register)
		auth.POST("/login", h.Login)
		auth.POST("/refresh", h.Refresh)
		auth.GET("/me", h.GetMe)
	}
	
	return router
}

func TestHandlers_Health(t *testing.T) {
	logger := zap.NewNop()
	// Health endpoint doesn't use clients, so we can use nil
	coreClient, _ := clients.NewCoreClient("http://localhost:8081", time.Second, logger)
	parserClient, _ := clients.NewParserClient("http://localhost:8082", time.Second, logger)
	
	h := New(coreClient, parserClient, logger)
	router := setupTestRouter(h)
	
	req, _ := http.NewRequest("GET", "/healthz", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "ok", response["status"])
}

func TestHandlers_Register_InvalidJSON(t *testing.T) {
	logger := zap.NewNop()
	coreClient, _ := clients.NewCoreClient("http://localhost:8081", time.Second, logger)
	parserClient, _ := clients.NewParserClient("http://localhost:8082", time.Second, logger)
	
	h := New(coreClient, parserClient, logger)
	router := setupTestRouter(h)
	
	// Test with invalid JSON
	req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusBadRequest, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "invalid request body", response["error"])
}

func TestHandlers_Login_InvalidJSON(t *testing.T) {
	logger := zap.NewNop()
	coreClient, _ := clients.NewCoreClient("http://localhost:8081", time.Second, logger)
	parserClient, _ := clients.NewParserClient("http://localhost:8082", time.Second, logger)
	
	h := New(coreClient, parserClient, logger)
	router := setupTestRouter(h)
	
	// Test with invalid JSON
	req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusBadRequest, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "invalid request body", response["error"])
}

// Note: To test handlers that require client responses (Register, Login, etc.),
// you should use httptest.Server to mock the Core/Parser services,
// or create interfaces for the clients and use mocks.
// See integration tests for examples with real services.

