package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"parser/internal/models"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// JobStorage интерфейс для хранения jobs
type JobStorage interface {
	Save(ctx context.Context, job *models.ParseJob) error
	Get(ctx context.Context, jobID uuid.UUID) (*models.ParseJob, error)
	Update(ctx context.Context, job *models.ParseJob) error
	Delete(ctx context.Context, jobID uuid.UUID) error
}

// RedisJobStorage реализация JobStorage на Redis
type RedisJobStorage struct {
	client *redis.Client
	ttl    time.Duration // TTL для jobs (например, 24 часа)
	logger *zap.Logger
}

// NewRedisJobStorage создает новое хранилище jobs в Redis
func NewRedisJobStorage(redisAddr string, password string, db int, ttl time.Duration, logger *zap.Logger) (*RedisJobStorage, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: password,
		DB:       db,
	})

	// Проверяем соединение
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisJobStorage{
		client: client,
		ttl:    ttl,
		logger: logger,
	}, nil
}

// key генерирует ключ для job в Redis
func (s *RedisJobStorage) key(jobID uuid.UUID) string {
	return fmt.Sprintf("parser:job:%s", jobID.String())
}

// Save сохраняет job в Redis
func (s *RedisJobStorage) Save(ctx context.Context, job *models.ParseJob) error {
	data, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("failed to marshal job: %w", err)
	}

	key := s.key(job.ID)
	if err := s.client.Set(ctx, key, data, s.ttl).Err(); err != nil {
		return fmt.Errorf("failed to save job to Redis: %w", err)
	}

	s.logger.Debug("saved job to Redis",
		zap.String("job_id", job.ID.String()),
		zap.String("status", job.Status),
	)

	return nil
}

// Get получает job из Redis
func (s *RedisJobStorage) Get(ctx context.Context, jobID uuid.UUID) (*models.ParseJob, error) {
	key := s.key(jobID)
	data, err := s.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, fmt.Errorf("job not found: %s", jobID.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get job from Redis: %w", err)
	}

	var job models.ParseJob
	if err := json.Unmarshal(data, &job); err != nil {
		return nil, fmt.Errorf("failed to unmarshal job: %w", err)
	}

	return &job, nil
}

// Update обновляет job в Redis
func (s *RedisJobStorage) Update(ctx context.Context, job *models.ParseJob) error {
	// Обновляем TTL при обновлении
	return s.Save(ctx, job)
}

// Delete удаляет job из Redis
func (s *RedisJobStorage) Delete(ctx context.Context, jobID uuid.UUID) error {
	key := s.key(jobID)
	if err := s.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete job from Redis: %w", err)
	}

	s.logger.Debug("deleted job from Redis",
		zap.String("job_id", jobID.String()),
	)

	return nil
}

// Close закрывает соединение с Redis
func (s *RedisJobStorage) Close() error {
	return s.client.Close()
}

