package handlers

import (
	"net/http"
	"strings"

	"gateway/internal/clients"
	"gateway/internal/middleware"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Handlers struct {
	coreClient     *clients.CoreClient
	parserClient   *clients.ParserClient
	analyticsClient *clients.AnalyticsClient
	logger         *zap.Logger
}

func New(coreClient *clients.CoreClient, parserClient *clients.ParserClient, analyticsClient *clients.AnalyticsClient, logger *zap.Logger) *Handlers {
	return &Handlers{
		coreClient:     coreClient,
		parserClient:   parserClient,
		analyticsClient: analyticsClient,
		logger:         logger,
	}
}

func (h *Handlers) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

// HealthLive returns liveness status
func (h *Handlers) HealthLive(c *gin.Context) {
	c.Status(http.StatusOK)
}

// HealthReady returns readiness status (checks Redis and downstream services)
func (h *Handlers) HealthReady(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ready",
	})
}

func (h *Handlers) CheckAdminRole(c *gin.Context) {
	roles := middleware.GetRoles(c)
	
	hasAdmin := false
	for _, role := range roles {
		if strings.EqualFold(role, "admin") {
			hasAdmin = true
			break
		}
	}
	
	if !hasAdmin {
		c.Status(http.StatusForbidden)
		return
	}
	
	c.Status(http.StatusOK)
}

func (h *Handlers) Register(c *gin.Context) {
	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Некорректный формат данных запроса",
			"details": []string{"Проверьте, что данные отправлены в формате JSON"},
		})
		return
	}

	ctx := c.Request.Context()
	result, err := h.coreClient.DoRequest(ctx, "POST", "/api/v1/auth/register", req, "", "")
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, result)
}

func getStringFromMap(m map[string]interface{}, key string) string {
	if val, ok := m[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func (h *Handlers) Login(c *gin.Context) {
	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Некорректный формат данных запроса",
			"details": []string{"Проверьте, что данные отправлены в формате JSON"},
		})
		return
	}

	h.logger.Info("login request received",
		zap.String("email", getEmailFromRequest(req)),
		zap.String("ip", c.ClientIP()),
	)

	// Proxy to Core auth service (no tenant/user ID needed for login)
	ctx := c.Request.Context()
	result, err := h.coreClient.DoRequest(ctx, "POST", "/api/v1/auth/login", req, "", "")
	if err != nil {
		h.handleError(c, err)
		return
	}

	if resMap, ok := result.(map[string]interface{}); ok {
		accessToken, _ := resMap["access_token"].(string)
		expiresIn := toInt(resMap["expires_in"], 3600)
		if accessToken != "" {
			h.setAuthCookie(c, accessToken, expiresIn)
		}
	}

	c.JSON(http.StatusOK, result)
}

func getEmailFromRequest(req map[string]interface{}) string {
	if email, ok := req["email"].(string); ok {
		return email
	}
	return "unknown"
}

func (h *Handlers) Refresh(c *gin.Context) {
	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
			"details": []string{err.Error()},
		})
		return
	}

	ctx := c.Request.Context()
	result, err := h.coreClient.DoRequest(ctx, "POST", "/api/v1/auth/refresh", req, "", "")
	if err != nil {
		h.handleError(c, err)
		return
	}

	if resMap, ok := result.(map[string]interface{}); ok {
		accessToken, _ := resMap["access_token"].(string)
		expiresIn := toInt(resMap["expires_in"], 3600)
		if accessToken != "" {
			h.setAuthCookie(c, accessToken, expiresIn)
		}
	}

	c.JSON(http.StatusOK, result)
}

// setAuthCookie ставит HttpOnly+Secure cookie с access_token
func (h *Handlers) setAuthCookie(c *gin.Context, token string, maxAgeSeconds int) {
	if token == "" {
		return
	}
	if maxAgeSeconds <= 0 {
		maxAgeSeconds = 3600
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("access_token", token, maxAgeSeconds, "/", "", true, true)
}

func toInt(v interface{}, def int) int {
	switch t := v.(type) {
	case int:
		return t
	case int32:
		return int(t)
	case int64:
		return int(t)
	case float64:
		return int(t)
	case float32:
		return int(t)
	default:
		return def
	}
}

func (h *Handlers) GetMe(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	
	result, err := h.coreClient.DoRequest(ctx, "GET", "/api/v1/auth/me", nil, tenantID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

// Banks
func (h *Handlers) ListBanks(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	
	result, err := h.coreClient.ListBanks(ctx, tenantID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) CreateBank(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
			"details": []string{err.Error()},
		})
		return
	}

	result, err := h.coreClient.CreateBank(ctx, tenantID, userID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, result)
}

func (h *Handlers) GetBankByID(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	id := c.Param("id")

	result, err := h.coreClient.GetBankByID(ctx, tenantID, userID, id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) UpdateBank(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	id := c.Param("id")

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
			"details": []string{err.Error()},
		})
		return
	}

	result, err := h.coreClient.UpdateBank(ctx, tenantID, userID, id, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) DeleteBank(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	id := c.Param("id")

	if err := h.coreClient.DeleteBank(ctx, tenantID, userID, id); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// Accounts
func (h *Handlers) ListAccounts(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	params := make(map[string]string)
	if limit := c.Query("limit"); limit != "" {
		params["limit"] = limit
	}
	if offset := c.Query("offset"); offset != "" {
		params["offset"] = offset
	}

	result, err := h.coreClient.ListAccounts(ctx, tenantID, userID, params)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) CreateAccount(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
			"details": []string{err.Error()},
		})
		return
	}

	result, err := h.coreClient.CreateAccount(ctx, tenantID, userID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, result)
}

func (h *Handlers) GetAccountByID(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	id := c.Param("id")

	result, err := h.coreClient.GetAccountByID(ctx, tenantID, userID, id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) UpdateAccount(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	id := c.Param("id")

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
			"details": []string{err.Error()},
		})
		return
	}

	result, err := h.coreClient.UpdateAccount(ctx, tenantID, userID, id, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) DeleteAccount(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	id := c.Param("id")

	if err := h.coreClient.DeleteAccount(ctx, tenantID, userID, id); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// Categories
func (h *Handlers) ListCategories(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	result, err := h.coreClient.ListCategories(ctx, tenantID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) CreateCategory(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
			"details": []string{err.Error()},
		})
		return
	}

	result, err := h.coreClient.CreateCategory(ctx, tenantID, userID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, result)
}

func (h *Handlers) GetCategoryByID(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	id := c.Param("id")

	result, err := h.coreClient.GetCategoryByID(ctx, tenantID, userID, id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) UpdateCategory(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	id := c.Param("id")

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
			"details": []string{err.Error()},
		})
		return
	}

	result, err := h.coreClient.UpdateCategory(ctx, tenantID, userID, id, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) DeleteCategory(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	id := c.Param("id")

	if err := h.coreClient.DeleteCategory(ctx, tenantID, userID, id); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handlers) ListSupercategories(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	result, err := h.coreClient.ListSupercategories(ctx, tenantID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) CreateSupercategory(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	if tenantID == "" {
		h.logger.Warn("tenant ID is empty in CreateSupercategory",
			zap.String("path", c.Request.URL.Path),
			zap.String("user_id", userID),
		)
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "tenant ID required",
		})
		return
	}

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("failed to bind JSON in CreateSupercategory",
			zap.Error(err),
			zap.String("tenant_id", tenantID),
		)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
			"details": []string{err.Error()},
		})
		return
	}

	h.logger.Debug("creating supercategory via gateway",
		zap.String("tenant_id", tenantID),
		zap.String("user_id", userID),
		zap.Any("request", req),
	)

	result, err := h.coreClient.CreateSupercategory(ctx, tenantID, userID, req)
	if err != nil {
		h.logger.Error("failed to create supercategory via core client",
			zap.Error(err),
			zap.String("tenant_id", tenantID),
			zap.Any("request", req),
		)
		h.handleError(c, err)
		return
	}

	h.logger.Debug("supercategory created successfully",
		zap.String("tenant_id", tenantID),
		zap.Any("result", result),
	)

	c.JSON(http.StatusCreated, result)
}

func (h *Handlers) GetSupercategoryByID(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	id := c.Param("id")

	result, err := h.coreClient.GetSupercategoryByID(ctx, tenantID, userID, id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) UpdateSupercategory(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	id := c.Param("id")

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
			"details": []string{err.Error()},
		})
		return
	}

	result, err := h.coreClient.UpdateSupercategory(ctx, tenantID, userID, id, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) DeleteSupercategory(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	id := c.Param("id")

	if err := h.coreClient.DeleteSupercategory(ctx, tenantID, userID, id); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// Transactions
func (h *Handlers) CreateTransaction(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
			"details": []string{err.Error()},
		})
		return
	}

	result, err := h.coreClient.CreateTransaction(ctx, tenantID, userID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, result)
}

func (h *Handlers) ListTransactions(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	h.logger.Info("ListTransactions called",
		zap.String("tenant_id", tenantID),
		zap.String("user_id", userID),
		zap.String("path", c.Request.URL.Path),
		zap.String("raw_query", c.Request.URL.RawQuery),
		zap.String("method", c.Request.Method),
	)

	params := make(map[string]string)
	if from := c.Query("date_from"); from != "" {
		params["from"] = from
	} else if from := c.Query("from"); from != "" {
		params["from"] = from
	}
	if to := c.Query("date_to"); to != "" {
		params["to"] = to
	} else if to := c.Query("to"); to != "" {
		params["to"] = to
	}
	if accountID := c.Query("account_id"); accountID != "" {
		params["account_id"] = accountID
	}
	if limit := c.Query("limit"); limit != "" {
		params["limit"] = limit
	}
	if offset := c.Query("offset"); offset != "" {
		params["offset"] = offset
	}

	h.logger.Info("calling core service ListTransactions",
		zap.Any("params", params),
	)

	result, err := h.coreClient.ListTransactions(ctx, tenantID, userID, params)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) GetTransaction(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	id := c.Param("id")

	result, err := h.coreClient.GetTransaction(ctx, tenantID, userID, id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) UpdateTransaction(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	id := c.Param("id")

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
			"details": []string{err.Error()},
		})
		return
	}

	result, err := h.coreClient.UpdateTransaction(ctx, tenantID, userID, id, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) DeleteTransaction(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	id := c.Param("id")

	if err := h.coreClient.DeleteTransaction(ctx, tenantID, userID, id); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handlers) BatchCreateTransactions(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
			"details": []string{err.Error()},
		})
		return
	}

	result, err := h.coreClient.BatchCreateTransactions(ctx, tenantID, userID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusAccepted, result)
}

// Parser
func (h *Handlers) UploadFile(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	ctx := c.Request.Context()

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "missing file",
			"details": []string{err.Error()},
		})
		return
	}

	accountID := c.PostForm("account_id")
	if accountID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "missing account_id",
		})
		return
	}

	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "failed to open file",
			"details": []string{err.Error()},
		})
		return
	}
	defer f.Close()

	result, err := h.parserClient.UploadFile(ctx, tenantID, f, file.Filename, accountID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, result)
}

func (h *Handlers) GetParserResult(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	ctx := c.Request.Context()
	jobID := c.Param("job_id")

	result, err := h.parserClient.GetResult(ctx, tenantID, jobID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) CommitParserResult(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	ctx := c.Request.Context()
	jobID := c.Param("job_id")

	result, err := h.parserClient.Commit(ctx, tenantID, jobID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusAccepted, result)
}

// Goals
func (h *Handlers) ListGoals(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	result, err := h.coreClient.ListGoals(ctx, tenantID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) CreateGoal(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
			"details": []string{err.Error()},
		})
		return
	}

	result, err := h.coreClient.CreateGoal(ctx, tenantID, userID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, result)
}

func (h *Handlers) GetGoalByID(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	id := c.Param("id")

	result, err := h.coreClient.GetGoalByID(ctx, tenantID, userID, id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) UpdateGoal(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	id := c.Param("id")

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
			"details": []string{err.Error()},
		})
		return
	}

	result, err := h.coreClient.UpdateGoal(ctx, tenantID, userID, id, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) DeleteGoal(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	id := c.Param("id")

	if err := h.coreClient.DeleteGoal(ctx, tenantID, userID, id); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handlers) GetGoalContributions(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	goalID := c.Param("id")

	result, err := h.coreClient.GetGoalContributions(ctx, tenantID, userID, goalID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

// Analytics
func (h *Handlers) GetAnalyticsSummary(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	params := make(map[string]string)
	if from := c.Query("date_from"); from != "" {
		params["from"] = from
	} else if from := c.Query("from"); from != "" {
		params["from"] = from
	}
	if to := c.Query("date_to"); to != "" {
		params["to"] = to
	} else if to := c.Query("to"); to != "" {
		params["to"] = to
	}
	if minAmount := c.Query("min_amount"); minAmount != "" {
		params["min_amount"] = minAmount
	}
	if maxAmount := c.Query("max_amount"); maxAmount != "" {
		params["max_amount"] = maxAmount
	}

	result, err := h.coreClient.GetAnalyticsSummary(ctx, tenantID, userID, params)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) GetCategoryAggregation(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	params := make(map[string]string)
	if from := c.Query("date_from"); from != "" {
		params["from"] = from
	} else if from := c.Query("from"); from != "" {
		params["from"] = from
	}
	if to := c.Query("date_to"); to != "" {
		params["to"] = to
	} else if to := c.Query("to"); to != "" {
		params["to"] = to
	}
	if minAmount := c.Query("min_amount"); minAmount != "" {
		params["min_amount"] = minAmount
	}
	if maxAmount := c.Query("max_amount"); maxAmount != "" {
		params["max_amount"] = maxAmount
	}

	result, err := h.coreClient.GetCategoryAggregation(ctx, tenantID, userID, params)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) GetMonthlyTrends(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	params := make(map[string]string)
	if from := c.Query("date_from"); from != "" {
		params["from"] = from
	} else if from := c.Query("from"); from != "" {
		params["from"] = from
	}
	if to := c.Query("date_to"); to != "" {
		params["to"] = to
	} else if to := c.Query("to"); to != "" {
		params["to"] = to
	}
	if minAmount := c.Query("min_amount"); minAmount != "" {
		params["min_amount"] = minAmount
	}
	if maxAmount := c.Query("max_amount"); maxAmount != "" {
		params["max_amount"] = maxAmount
	}

	result, err := h.coreClient.GetMonthlyTrends(ctx, tenantID, userID, params)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) GetTopCategories(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	params := make(map[string]string)
	if from := c.Query("date_from"); from != "" {
		params["from"] = from
	} else if from := c.Query("from"); from != "" {
		params["from"] = from
	}
	if to := c.Query("date_to"); to != "" {
		params["to"] = to
	} else if to := c.Query("to"); to != "" {
		params["to"] = to
	}
	if minAmount := c.Query("min_amount"); minAmount != "" {
		params["min_amount"] = minAmount
	}
	if maxAmount := c.Query("max_amount"); maxAmount != "" {
		params["max_amount"] = maxAmount
	}
	if limit := c.Query("limit"); limit != "" {
		params["limit"] = limit
	}
	if typeParam := c.Query("type"); typeParam != "" {
		params["type"] = typeParam
	}

	result, err := h.coreClient.GetTopCategories(ctx, tenantID, userID, params)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

// ListCalculators возвращает список доступных калькуляторов
func (h *Handlers) ListCalculators(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	result, err := h.coreClient.ListCalculators(ctx, tenantID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

// Calculate выполняет расчет через калькулятор
func (h *Handlers) Calculate(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()
	calculatorName := c.Param("name")

	var params map[string]interface{}
	if err := c.ShouldBindJSON(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	result, err := h.coreClient.Calculate(ctx, tenantID, userID, calculatorName, params)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

// Helper methods
func (h *Handlers) handleError(c *gin.Context, err error) {
	// Try to parse error as API error from Core service
	if apiErr, ok := err.(*clients.APIError); ok {
		h.logger.Warn("API error from Core",
			zap.Int("status_code", apiErr.StatusCode),
			zap.String("message", apiErr.Message),
			zap.String("path", c.Request.URL.Path),
			zap.String("method", c.Request.Method),
		)
		
		// Улучшаем сообщения для пользователей
		userMessage := apiErr.Message
		if apiErr.StatusCode == http.StatusBadRequest {
			// Для валидационных ошибок делаем сообщение более понятным
			if len(apiErr.Details) > 0 {
				userMessage = "Ошибка валидации данных"
			}
		} else if apiErr.StatusCode == http.StatusNotFound {
			userMessage = "Запрашиваемый ресурс не найден"
		} else if apiErr.StatusCode == http.StatusConflict {
			// Используем сообщение от сервера, если оно есть, иначе стандартное
			if apiErr.Message != "" && !strings.Contains(strings.ToLower(apiErr.Message), "conflict") {
				userMessage = apiErr.Message
			} else {
				userMessage = "Конфликт данных. Возможно, запись уже существует"
			}
		} else if apiErr.StatusCode == http.StatusUnauthorized {
			userMessage = "Требуется авторизация"
		} else if apiErr.StatusCode == http.StatusForbidden {
			userMessage = "Доступ запрещен"
		} else if apiErr.StatusCode == http.StatusInternalServerError {
			// Для внутренних ошибок используем сообщение от сервера, если оно есть
			if apiErr.Message != "" && !strings.Contains(strings.ToLower(apiErr.Message), "internal server error") {
				userMessage = apiErr.Message
			}
		}
		
		c.JSON(apiErr.StatusCode, gin.H{
			"error":   userMessage,
			"details": apiErr.Details,
		})
		return
	}

	errStr := err.Error()
	if strings.Contains(errStr, "dial tcp") || strings.Contains(errStr, "lookup") || strings.Contains(errStr, "connection refused") || strings.Contains(errStr, "no such host") {
		h.logger.Error("Core service unavailable",
			zap.Error(err),
			zap.String("path", c.Request.URL.Path),
			zap.String("method", c.Request.Method),
		)
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Сервис временно недоступен. Пожалуйста, попробуйте позже.",
			"details": []string{"Не удалось подключиться к сервису обработки данных"},
		})
		return
	}

	// Check for timeout errors (context deadline exceeded)
	if strings.Contains(errStr, "timeout") || strings.Contains(errStr, "deadline exceeded") || strings.Contains(errStr, "context deadline exceeded") {
		h.logger.Error("Request timeout",
			zap.Error(err),
			zap.String("path", c.Request.URL.Path),
			zap.String("method", c.Request.Method),
		)
		// Use 504 Gateway Timeout for downstream service timeouts
		// Use 408 Request Timeout for client request timeouts
		statusCode := http.StatusGatewayTimeout
		if strings.Contains(errStr, "request timeout") || strings.Contains(errStr, "client.Timeout") {
			statusCode = http.StatusRequestTimeout
		}
		c.JSON(statusCode, gin.H{
			"error": "Превышено время ожидания ответа. Пожалуйста, попробуйте позже.",
			"details": []string{"Сервис не ответил в установленное время"},
		})
		return
	}

	// Log unexpected errors
	h.logger.Error("Handler error",
		zap.Error(err),
		zap.String("path", c.Request.URL.Path),
		zap.String("method", c.Request.Method),
	)

	c.JSON(http.StatusInternalServerError, gin.H{
		"error": "Произошла внутренняя ошибка сервера. Пожалуйста, попробуйте позже или обратитесь в поддержку.",
		"details": []string{},
	})
}

// Analytics Service handlers (advanced analytics)

func (h *Handlers) GetAnalyticsUserSummary(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	params := make(map[string]string)
	if period := c.Query("period"); period != "" {
		params["period"] = period
	}

	result, err := h.analyticsClient.GetUserSummary(ctx, tenantID, userID, params)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) GetAnalyticsTrends(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	params := make(map[string]string)
	if period := c.Query("period"); period != "" {
		params["period"] = period
	}
	if category := c.Query("category"); category != "" {
		params["category"] = category
	}
	if trendType := c.Query("trend_type"); trendType != "" {
		params["trend_type"] = trendType
	}

	result, err := h.analyticsClient.GetTrends(ctx, tenantID, userID, params)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) GetAnalyticsBudget(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	params := make(map[string]string)
	if period := c.Query("period"); period != "" {
		params["period"] = period
	}
	if budgetAmount := c.Query("budget_amount"); budgetAmount != "" {
		params["budget_amount"] = budgetAmount
	}

	result, err := h.analyticsClient.GetBudget(ctx, tenantID, userID, params)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) GetAnalyticsForecast(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	params := make(map[string]string)
	if period := c.Query("period"); period != "" {
		params["period"] = period
	}
	if forecastDays := c.Query("forecast_days"); forecastDays != "" {
		params["forecast_days"] = forecastDays
	}

	result, err := h.analyticsClient.GetForecast(ctx, tenantID, userID, params)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handlers) GetAnalyticsAnomalies(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	params := make(map[string]string)
	if period := c.Query("period"); period != "" {
		params["period"] = period
	}

	result, err := h.analyticsClient.GetAnomalies(ctx, tenantID, userID, params)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

