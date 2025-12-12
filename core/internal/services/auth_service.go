package services

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"os"
	"time"

	"core/internal/models"
	"core/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo           repository.AuthRepository
	privateKey     *rsa.PrivateKey
	publicKey      *rsa.PublicKey
	jwtIssuer      string
	jwtAudience    string
	accessTokenTTL time.Duration
	refreshTokenTTL time.Duration
	logger         *zap.Logger
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	TenantID     string `json:"tenant_id"`
}

type Claims struct {
	TenantID string   `json:"tenant_id"`
	UserID   string   `json:"user_id"`
	Roles    []string `json:"roles"`
	jwt.RegisteredClaims
}

func NewAuthService(
	repo repository.AuthRepository,
	privateKeyPath, publicKeyPath, issuer, audience string,
	accessTokenTTL, refreshTokenTTL time.Duration,
	logger *zap.Logger,
) (*AuthService, error) {
	logger.Info("initializing auth service",
		zap.String("private_key_path", privateKeyPath),
		zap.String("public_key_path", publicKeyPath),
		zap.String("issuer", issuer),
		zap.String("audience", audience),
	)

	// Load private key
	privateKey, err := loadPrivateKey(privateKeyPath)
	if err != nil {
		logger.Error("failed to load private key",
			zap.String("path", privateKeyPath),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to load private key: %w", err)
	}

	// Load public key
	publicKey, err := loadPublicKey(publicKeyPath)
	if err != nil {
		logger.Error("failed to load public key",
			zap.String("path", publicKeyPath),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to load public key: %w", err)
	}

	logger.Info("auth service initialized successfully")

	return &AuthService{
		repo:            repo,
		privateKey:      privateKey,
		publicKey:       publicKey,
		jwtIssuer:       issuer,
		jwtAudience:     audience,
		accessTokenTTL:  accessTokenTTL,
		refreshTokenTTL: refreshTokenTTL,
		logger:          logger,
	}, nil
}

func (s *AuthService) Register(ctx context.Context, email, password, tenantName string) (*TokenPair, error) {
	// Check if user already exists
	_, err := s.repo.GetUserByEmail(ctx, email)
	if err == nil {
		return nil, fmt.Errorf("user with email %s already exists", email)
	}

	// Create tenant
	tenantID := uuid.New()
	tenant := &models.Tenant{
		ID:        tenantID,
		Name:      tenantName,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.repo.CreateTenant(ctx, tenant); err != nil {
		return nil, fmt.Errorf("failed to create tenant: %w", err)
	}

	// Hash password
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	userID := uuid.New()
	user := &models.User{
		ID:           userID,
		TenantID:     tenantID,
		Email:        email,
		PasswordHash: string(passwordHash),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Generate tokens
	return s.generateTokenPair(ctx, userID, tenantID)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*TokenPair, error) {
	// Get user by email
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Clean up expired refresh tokens
	_ = s.repo.DeleteExpiredRefreshTokens(ctx, user.ID)

	// Generate tokens
	return s.generateTokenPair(ctx, user.ID, user.TenantID)
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*TokenPair, error) {
	// Hash the provided token to compare with stored hash
	tokenHash := hashToken(refreshToken)

	// Get refresh token from DB
	storedToken, err := s.repo.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token")
	}

	// Check if token expired
	if time.Now().After(storedToken.ExpiresAt) {
		_ = s.repo.DeleteRefreshToken(ctx, storedToken.ID)
		return nil, fmt.Errorf("refresh token expired")
	}

	// Get user
	user, err := s.repo.GetUserByID(ctx, storedToken.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// Delete old refresh token
	_ = s.repo.DeleteRefreshToken(ctx, storedToken.ID)

	// Generate new tokens
	return s.generateTokenPair(ctx, user.ID, user.TenantID)
}

func (s *AuthService) GetUserProfile(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *AuthService) generateTokenPair(ctx context.Context, userID, tenantID uuid.UUID) (*TokenPair, error) {
	now := time.Now()

	// Получаем пользователя для извлечения ролей
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	// Если роли не установлены, используем по умолчанию ["user"]
	roles := user.Roles
	if len(roles) == 0 {
		roles = []string{"user"}
	}

	// Generate access token
	accessClaims := &Claims{
		TenantID: tenantID.String(),
		UserID:   userID.String(),
		Roles:    roles,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.jwtIssuer,
			Audience:  []string{s.jwtAudience},
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodRS256, accessClaims)
	accessTokenString, err := accessToken.SignedString(s.privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to sign access token: %w", err)
	}

	// Generate refresh token (random string)
	refreshTokenBytes := make([]byte, 32)
	if _, err := rand.Read(refreshTokenBytes); err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}
	refreshTokenString := base64.URLEncoding.EncodeToString(refreshTokenBytes)

	// Hash and store refresh token
	refreshTokenHash := hashToken(refreshTokenString)
	refreshTokenID := uuid.New()
	refreshToken := &models.RefreshToken{
		ID:        refreshTokenID,
		UserID:    userID,
		TokenHash: refreshTokenHash,
		ExpiresAt: now.Add(s.refreshTokenTTL),
		CreatedAt: now,
	}
	if err := s.repo.CreateRefreshToken(ctx, refreshToken); err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
		TokenType:    "Bearer",
		ExpiresIn:    int(s.accessTokenTTL.Seconds()),
		TenantID:     tenantID.String(),
	}, nil
}

func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return base64.URLEncoding.EncodeToString(hash[:])
}

func loadPrivateKey(path string) (*rsa.PrivateKey, error) {
	if path == "" {
		path = "./config/jwt-private.pem"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	// Try PKCS8 format first (most common)
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err == nil {
		if rsaKey, ok := key.(*rsa.PrivateKey); ok {
			return rsaKey, nil
		}
		return nil, fmt.Errorf("private key is not RSA")
	}

	// Fall back to PKCS1 format
	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key (tried PKCS8 and PKCS1): %w", err)
	}

	return privateKey, nil
}

func loadPublicKey(path string) (*rsa.PublicKey, error) {
	if path == "" {
		path = "./config/jwt-public.pem"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse public key: %w", err)
	}

	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("not an RSA public key")
	}

	return rsaPub, nil
}

