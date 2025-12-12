package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/golang-jwt/jwt/v5"
)

type JWTVerifier struct {
	publicKey *rsa.PublicKey
	issuer    string
	audience  string
}

type Claims struct {
	TenantID string   `json:"tenant_id"`
	UserID   string   `json:"user_id"`
	Roles    []string `json:"roles"`
	jwt.RegisteredClaims
}

func NewJWTVerifier(publicKeyPath, issuer, audience string) (*JWTVerifier, error) {
	// Use default path if empty
	if publicKeyPath == "" {
		publicKeyPath = "./config/jwt-public.pem"
	}

	publicKey, err := loadPublicKey(publicKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load public key: %w", err)
	}

	return &JWTVerifier{
		publicKey: publicKey,
		issuer:    issuer,
		audience:  audience,
	}, nil
}

func (v *JWTVerifier) VerifyToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return v.publicKey, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		// Verify issuer and audience
		if claims.Issuer != v.issuer {
			return nil, fmt.Errorf("invalid issuer: %s", claims.Issuer)
		}
		// Verify audience - in jwt/v5, Audience is a []string
		audienceValid := false
		for _, aud := range claims.Audience {
			if aud == v.audience {
				audienceValid = true
				break
			}
		}
		if !audienceValid {
			return nil, fmt.Errorf("invalid audience")
		}
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

func loadPublicKey(path string) (*rsa.PublicKey, error) {
	// Проверяем переменную окружения сначала (для dev/docker)
	if publicKeyPEM := os.Getenv("GATEWAY_JWT_PUBLIC_KEY_PEM"); publicKeyPEM != "" {
		return parsePublicKeyFromString(publicKeyPEM)
	}

	// Проверяем файл
	if _, err := os.Stat(path); os.IsNotExist(err) {
		// Файл не существует - проверяем, доступна ли файловая система для записи
		cleanPath := filepath.Clean(path)
		keyDir := filepath.Dir(cleanPath)
		if keyDir == "." {
			keyDir = "config"
		}

		// Пробуем создать временный файл для проверки доступа на запись
		testFile := filepath.Join(keyDir, ".write-test")
		testF, testErr := os.Create(testFile)
		if testErr != nil {
			// Файловая система read-only - не пытаемся создавать ключи
			// Возвращаем понятную ошибку с инструкцией
			return nil, fmt.Errorf(
				"public key file not found at %s and filesystem is read-only. "+
					"Please generate keys on host using: go run ./services/go/gateway/cmd/generate-keys/main.go "+
					"or set GATEWAY_JWT_PUBLIC_KEY_PEM environment variable. "+
					"Error: %w", path, testErr)
		}
		
		// Пробуем записать данные в файл (проверка реальной записи)
		if _, writeErr := testF.WriteString("test"); writeErr != nil {
			testF.Close()
			os.Remove(testFile)
			// Файловая система read-only - не пытаемся создавать ключи
			return nil, fmt.Errorf(
				"public key file not found at %s and filesystem is read-only. "+
					"Please generate keys on host using: go run ./services/go/gateway/cmd/generate-keys/main.go "+
					"or set GATEWAY_JWT_PUBLIC_KEY_PEM environment variable. "+
					"Error: %w", path, writeErr)
		}
		
		// Пробуем синхронизировать (еще одна проверка записи)
		if syncErr := testF.Sync(); syncErr != nil {
			testF.Close()
			os.Remove(testFile)
			// Файловая система read-only - не пытаемся создавать ключи
			return nil, fmt.Errorf(
				"public key file not found at %s and filesystem is read-only. "+
					"Please generate keys on host using: go run ./services/go/gateway/cmd/generate-keys/main.go "+
					"or set GATEWAY_JWT_PUBLIC_KEY_PEM environment variable. "+
					"Error: %w", path, syncErr)
		}
		
		testF.Close()
		
		// Пробуем удалить файл (финальная проверка)
		if removeErr := os.Remove(testFile); removeErr != nil {
			// Не критично, но может указывать на проблемы
			// Все равно продолжаем, так как запись прошла успешно
		}

		// Файловая система writable - пробуем создать ключи
		if err := tryGenerateKeysIfWritable(path); err != nil {
			// Проверяем, не является ли ошибка ошибкой read-only файловой системы
			if isReadOnlyError(err) {
				return nil, fmt.Errorf(
					"public key file not found at %s and filesystem is read-only. "+
						"Please generate keys on host using: go run ./services/go/gateway/cmd/generate-keys/main.go "+
						"or set GATEWAY_JWT_PUBLIC_KEY_PEM environment variable. "+
						"Error: %w", path, err)
			}
			return nil, fmt.Errorf(
				"public key file not found at %s and failed to generate keys. "+
					"Please generate keys manually or set GATEWAY_JWT_PUBLIC_KEY_PEM environment variable. "+
					"Error: %w", path, err)
		}

		// Повторно проверяем файл после генерации
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return nil, fmt.Errorf("public key file not found at %s after attempted generation", path)
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read public key file: %w", err)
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

func parsePublicKeyFromString(pemString string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemString))
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block from string")
	}

	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse public key from string: %w", err)
	}

	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("not an RSA public key")
	}

	return rsaPub, nil
}

// tryGenerateKeysIfWritable пытается создать ключи, если директория доступна для записи (dev-режим)
func tryGenerateKeysIfWritable(publicKeyPath string) error {
	// Получаем директорию из пути
	cleanPath := filepath.Clean(publicKeyPath)
	keyDir := filepath.Dir(cleanPath)
	
	// Проверяем, доступна ли директория для записи
	if keyDir == "." {
		keyDir = "config"
	}
	
	// Пробуем создать директорию (если не существует)
	if err := os.MkdirAll(keyDir, 0755); err != nil {
		return fmt.Errorf("cannot create key directory: %w", err)
	}
	
	// Пробуем создать временный файл для проверки доступа на запись
	testFile := filepath.Join(keyDir, ".write-test")
	if testF, err := os.Create(testFile); err != nil {
		return fmt.Errorf("directory is not writable: %w", err)
	} else {
		testF.Close()
		os.Remove(testFile)
	}
	
	// Генерируем ключи
	return generateKeyPair(publicKeyPath)
}

// generateKeyPair генерирует пару RSA ключей (используется только в dev-режиме)
func generateKeyPair(publicKeyPath string) error {
	// Generate RSA key pair (2048 bits)
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("failed to generate private key: %w", err)
	}

	// Normalize and get directory from public key path
	cleanPath := filepath.Clean(publicKeyPath)
	keyDir := filepath.Dir(cleanPath)
	if keyDir == "." {
		keyDir = "config"
	}
	
	// Create directory if it doesn't exist
	if err := os.MkdirAll(keyDir, 0755); err != nil {
		return fmt.Errorf("failed to create key directory: %w", err)
	}

	// Generate private key path (same directory, different filename)
	privateKeyPath := filepath.Join(keyDir, "jwt-private.pem")
	
	// Use clean path for public key
	publicKeyPath = cleanPath

	// Encode private key to PEM
	privateKeyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	}

	privateKeyFile, err := os.Create(privateKeyPath)
	if err != nil {
		return fmt.Errorf("failed to create private key file: %w", err)
	}
	defer privateKeyFile.Close()

	if err := pem.Encode(privateKeyFile, privateKeyPEM); err != nil {
		return fmt.Errorf("failed to encode private key: %w", err)
	}

	// Encode public key to PEM
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return fmt.Errorf("failed to marshal public key: %w", err)
	}

	publicKeyPEM := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
	}

	publicKeyFile, err := os.Create(publicKeyPath)
	if err != nil {
		return fmt.Errorf("failed to create public key file: %w", err)
	}
	defer publicKeyFile.Close()

	if err := pem.Encode(publicKeyFile, publicKeyPEM); err != nil {
		return fmt.Errorf("failed to encode public key: %w", err)
	}

	return nil
}

// isReadOnlyError проверяет, является ли ошибка ошибкой read-only файловой системы
func isReadOnlyError(err error) bool {
	if err == nil {
		return false
	}
	
	// Проверяем системные ошибки через syscall
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		if errno, ok := pathErr.Err.(syscall.Errno); ok {
			// EROFS - Read-only file system
			if errno == syscall.EROFS {
				return true
			}
		}
	}
	
	// Проверяем текст ошибки (case-insensitive)
	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "read-only") ||
		strings.Contains(errStr, "read only") ||
		strings.Contains(errStr, "readonly") ||
		strings.Contains(errStr, "erofs")
}

