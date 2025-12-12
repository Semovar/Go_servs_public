package handlers

import (
	"core/internal/middleware"
	"core/internal/services"
	"core/internal/validation"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AuthHandler struct {
	service *services.AuthService
	logger  *zap.Logger
}

func NewAuthHandler(service *services.AuthService, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{
		service: service,
		logger:  logger,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email      string `json:"email"`
		Password   string `json:"password"`
		TenantName string `json:"tenant_name,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	if req.Email == "" || req.Password == "" {
		respondError(w, http.StatusBadRequest, "email and password are required", nil)
		return
	}

	// Validate email format
	if !validation.ValidateEmail(req.Email) {
		h.logger.Warn("invalid email format during registration",
			zap.String("email", req.Email),
			zap.String("ip", getClientIP(r)),
		)
		respondError(w, http.StatusBadRequest, "invalid email format", nil)
		return
	}

	// Validate password
	if valid, msg := validation.ValidatePassword(req.Password); !valid {
		h.logger.Warn("invalid password during registration",
			zap.String("email", req.Email),
			zap.String("ip", getClientIP(r)),
			zap.String("reason", msg),
		)
		respondError(w, http.StatusBadRequest, msg, nil)
		return
	}

	// Use email as tenant name if not provided
	if req.TenantName == "" {
		req.TenantName = req.Email
	}

	tokens, err := h.service.Register(r.Context(), req.Email, req.Password, req.TenantName)
	if err != nil {
		errStr := err.Error()
		// Проверяем различные типы ошибок
		if strings.Contains(errStr, "user with email") && strings.Contains(errStr, "already exists") {
			h.logger.Warn("registration attempt with existing email",
				zap.String("email", req.Email),
				zap.String("ip", getClientIP(r)),
			)
			respondError(w, http.StatusConflict, "user with this email already exists", err)
			return
		}
		// Проверяем ошибку дублирования tenant name
		if strings.Contains(errStr, "duplicate key value violates unique constraint") && strings.Contains(errStr, "tenants_name_key") {
			h.logger.Warn("registration attempt with existing tenant name",
				zap.String("email", req.Email),
				zap.String("tenant_name", req.TenantName),
				zap.String("ip", getClientIP(r)),
			)
			respondError(w, http.StatusConflict, "tenant with this name already exists. Please use a different tenant name or email", err)
			return
		}
		h.logger.Error("failed to register user",
			zap.String("email", req.Email),
			zap.String("ip", getClientIP(r)),
			zap.Error(err),
		)
		respondError(w, http.StatusInternalServerError, "failed to register", err)
		return
	}

	h.logger.Info("user registered successfully",
		zap.String("email", req.Email),
		zap.String("ip", getClientIP(r)),
	)

	respondJSON(w, http.StatusCreated, tokens)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	if req.Email == "" || req.Password == "" {
		respondError(w, http.StatusBadRequest, "email and password are required", nil)
		return
	}

	// Validate email format
	if !validation.ValidateEmail(req.Email) {
		h.logger.Warn("invalid email format during login",
			zap.String("email", req.Email),
			zap.String("ip", getClientIP(r)),
		)
		respondError(w, http.StatusBadRequest, "invalid email format", nil)
		return
	}

	h.logger.Info("attempting login",
		zap.String("email", req.Email),
		zap.String("ip", getClientIP(r)),
	)

	tokens, err := h.service.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		errMsg := err.Error()
		if errMsg == "invalid credentials" || errMsg == "user not found" {
			h.logger.Warn("failed login attempt",
				zap.String("email", req.Email),
				zap.String("ip", getClientIP(r)),
				zap.String("reason", errMsg),
			)
			// Не раскрываем, существует ли пользователь (безопасность)
			respondError(w, http.StatusUnauthorized, "invalid credentials", err)
			return
		}
		h.logger.Error("login error",
			zap.String("email", req.Email),
			zap.String("ip", getClientIP(r)),
			zap.Error(err),
			zap.String("error_type", fmt.Sprintf("%T", err)),
		)
		respondError(w, http.StatusInternalServerError, "failed to login", err)
		return
	}

	h.logger.Info("user logged in successfully",
		zap.String("email", req.Email),
		zap.String("ip", getClientIP(r)),
	)

	respondJSON(w, http.StatusOK, tokens)
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	if req.RefreshToken == "" {
		respondError(w, http.StatusBadRequest, "refresh_token is required", nil)
		return
	}

	tokens, err := h.service.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		if err.Error() == "invalid refresh token" || err.Error() == "refresh token expired" {
			respondError(w, http.StatusUnauthorized, err.Error(), err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to refresh token", err)
		return
	}

	respondJSON(w, http.StatusOK, tokens)
}

func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context (set by TenantMiddleware or auth middleware)
	tenantID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "tenant ID required", nil)
		return
	}

	// For now, we'll need to get user ID from a header or JWT
	// This should be set by Gateway after JWT verification
	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		respondError(w, http.StatusUnauthorized, "user ID required", nil)
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid user ID", err)
		return
	}

	user, err := h.service.GetUserProfile(r.Context(), userID)
	if err != nil {
		respondError(w, http.StatusNotFound, "user not found", err)
		return
	}

	// Verify tenant matches
	if user.TenantID != tenantID {
		respondError(w, http.StatusForbidden, "access denied", nil)
		return
	}

	// Return user profile without password hash
	profile := map[string]interface{}{
		"id":         user.ID.String(),
		"email":      user.Email,
		"tenant_id":  user.TenantID.String(),
		"created_at": user.CreatedAt.Format(time.RFC3339),
	}

	respondJSON(w, http.StatusOK, profile)
}

// getClientIP extracts the client IP from the request
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (for proxies)
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		return forwarded
	}

	// Check X-Real-IP header
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	// Fallback to RemoteAddr
	ip := r.RemoteAddr
	// Remove port if present
	if idx := len(ip) - 1; idx >= 0 && ip[idx] == ']' {
		// IPv6 address
		return ip
	}
	if idx := len(ip) - 1; idx >= 0 && ip[idx] >= '0' && ip[idx] <= '9' {
		// Has port, remove it
		for i := len(ip) - 1; i >= 0; i-- {
			if ip[i] == ':' {
				return ip[:i]
			}
		}
	}
	return ip
}

