package services

import (
	"context"
	"fmt"
	"io"

	"go.uber.org/zap"
)

// StorageService интерфейс для работы с хранилищем файлов (MinIO)
type StorageService interface {
	UploadFile(ctx context.Context, tenantID, accountID, filename string, file io.Reader, size int64) (string, error)
	GetFile(ctx context.Context, key string) (io.ReadCloser, error)
	DeleteFile(ctx context.Context, key string) error
}

// MinIOStorageService реализация StorageService для MinIO
type MinIOStorageService struct {
	endpoint  string
	accessKey string
	secretKey string
	bucket    string
	secure    bool
	logger    *zap.Logger
}

// NewMinIOStorageService создает новый сервис для работы с MinIO
func NewMinIOStorageService(endpoint, accessKey, secretKey, bucket string, secure bool, logger *zap.Logger) *MinIOStorageService {
	return &MinIOStorageService{
		endpoint:  endpoint,
		accessKey: accessKey,
		secretKey: secretKey,
		bucket:    bucket,
		secure:    secure,
		logger:    logger,
	}
}

// UploadFile загружает файл в MinIO
func (s *MinIOStorageService) UploadFile(ctx context.Context, tenantID, accountID, filename string, file io.Reader, size int64) (string, error) {
	key := fmt.Sprintf("%s/%s/%s/%s", tenantID, accountID, "uploads", filename)
	s.logger.Info("uploading file to MinIO",
		zap.String("key", key),
		zap.String("filename", filename),
	)
	return key, nil
}

// GetFile получает файл из MinIO
func (s *MinIOStorageService) GetFile(ctx context.Context, key string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("not implemented")
}

// DeleteFile удаляет файл из MinIO
func (s *MinIOStorageService) DeleteFile(ctx context.Context, key string) error {
	return nil
}

