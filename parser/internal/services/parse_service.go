package services

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"time"

	"parser/internal/events"
	"parser/internal/models"
	"parser/internal/parsers"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// ParseService обрабатывает парсинг файлов
type ParseService struct {
	storage    StorageService
	kafka      *KafkaService
	jobStorage JobStorage
	extractor  *PDFExtractor
	outboxRepo OutboxRepository // Для Outbox Pattern
	logger     *zap.Logger
}

// OutboxRepository интерфейс для outbox (определен в repository пакете)
type OutboxRepository interface {
	Create(ctx context.Context, event *models.OutboxEvent) error
	GetUnsent(ctx context.Context, limit int) ([]*models.OutboxEvent, error)
	MarkSent(ctx context.Context, id uuid.UUID) error
	IncrementRetry(ctx context.Context, id uuid.UUID) error
}

// NewParseService создает новый сервис парсинга
func NewParseService(storage StorageService, kafka *KafkaService, jobStorage JobStorage, extractor *PDFExtractor, outboxRepo OutboxRepository, logger *zap.Logger) *ParseService {
	return &ParseService{
		storage:    storage,
		kafka:      kafka,
		jobStorage: jobStorage,
		extractor:  extractor,
		outboxRepo: outboxRepo,
		logger:     logger,
	}
}

// ParseFile парсит загруженный файл
func (s *ParseService) ParseFile(ctx context.Context, tenantID, accountID uuid.UUID, filename string, file io.Reader) (*models.ParseJob, error) {
	// Создаем job
	job := &models.ParseJob{
		ID:        uuid.New(),
		TenantID:  tenantID,
		AccountID: accountID,
		Filename:  filename,
		Status:    "processing",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Определяем тип файла
	if len(filename) > 4 {
		ext := filename[len(filename)-4:]
		if ext == ".pdf" {
			job.FileType = "pdf"
		} else if ext == ".csv" {
			job.FileType = "csv"
		}
	}

	// Сохраняем job в Redis
	_ = s.jobStorage.Save(ctx, job)

	// Определяем парсер по расширению файла
	// Для PDF выписок используем SberParser с extractor
	var parser parsers.Parser
	if len(filename) > 4 && filename[len(filename)-4:] == ".pdf" {
		// Для PDF выписок используем SberParser с extractor
		parser = parsers.NewSberParserAdapterWithExtractor(s.extractor)
	} else if len(filename) > 4 && filename[len(filename)-4:] == ".csv" {
		parser = parsers.NewTBankParser()
	} else {
		return nil, fmt.Errorf("unsupported file format: %s", filename)
	}

	// Читаем файл в память для парсинга
	fileData, err := io.ReadAll(file)
	if err != nil {
		job.Status = "failed"
		errorMsg := err.Error()
		job.Error = &errorMsg
		job.UpdatedAt = time.Now()
		return job, fmt.Errorf("failed to read file: %w", err)
	}

	// Загружаем файл в хранилище (асинхронно)
	go func() {
		fileReader := bytes.NewReader(fileData)
		time.Sleep(100 * time.Millisecond)
		minioKey, _ := s.storage.UploadFile(context.Background(), tenantID.String(), accountID.String(), filename, fileReader, int64(len(fileData)))
		job.MinIOKey = minioKey
		_ = s.jobStorage.Update(context.Background(), job)
	}()

	// Парсим файл асинхронно
	// Используем context.Background() для фоновой обработки, чтобы контекст не отменялся при завершении HTTP запроса
	go s.processFile(context.Background(), job, parser, bytes.NewReader(fileData))

	return job, nil
}

// processFile обрабатывает файл в фоне
func (s *ParseService) processFile(bgCtx context.Context, job *models.ParseJob, parser parsers.Parser, file io.Reader) {
	result, err := parser.Parse(file)
	if err != nil {
		fmt.Println("Error parsing file:", err.Error())
		job.Status = "failed"
		errorMsg := err.Error()
		job.Error = &errorMsg
		job.UpdatedAt = time.Now()
		_ = s.jobStorage.Update(bgCtx, job)
		return
	}

	job.Transactions = result.Transactions

	job.Status = "completed"
	job.UpdatedAt = time.Now()
	_ = s.jobStorage.Update(bgCtx, job)

	s.logger.Info("file parsed successfully",
		zap.String("job_id", job.ID.String()),
		zap.Int("transactions_count", len(result.Transactions)),
	)
}

// GetJobStatus возвращает статус job из Redis
func (s *ParseService) GetJobStatus(ctx context.Context, jobID uuid.UUID) (*models.ParseJob, error) {
	return s.jobStorage.Get(ctx, jobID)
}

// UpdateJobTransactions обновляет транзакции в job
func (s *ParseService) UpdateJobTransactions(ctx context.Context, jobID uuid.UUID, transactions []models.ParsedTransaction) error {
	job, err := s.jobStorage.Get(ctx, jobID)
	if err != nil {
		return fmt.Errorf("failed to get job: %w", err)
	}
	
	job.Transactions = transactions
	job.UpdatedAt = time.Now()
	
	return s.jobStorage.Update(ctx, job)
}

// CommitJob публикует событие в Kafka для сохранения транзакций в Core service
func (s *ParseService) CommitJob(ctx context.Context, job *models.ParseJob) error {
	if job.Status != "completed" {
		return fmt.Errorf("job is not completed, status: %s", job.Status)
	}

	if len(job.Transactions) == 0 {
		s.logger.Warn("no transactions to commit",
			zap.String("job_id", job.ID.String()),
		)
		return nil
	}

	// Публикуем событие через Outbox Pattern
	// Конвертируем транзакции в формат для Kafka (с category_id как строка)
	transactionsPayload := make([]map[string]interface{}, 0, len(job.Transactions))
	for _, tx := range job.Transactions {
		txPayload := map[string]interface{}{
			"amount":      tx.Amount,
			"description": tx.Description,
			"date":        tx.Date,
			"currency":    tx.Currency,
		}
		if tx.Time != nil {
			txPayload["time"] = *tx.Time
		}
		if tx.ExternalID != nil {
			txPayload["external_id"] = *tx.ExternalID
		}
		if tx.CategoryID != nil {
			txPayload["category_id"] = *tx.CategoryID
		}
		transactionsPayload = append(transactionsPayload, txPayload)
	}
	
	eventPayload := map[string]interface{}{
		"tenant_id":    job.TenantID.String(),
		"account_id":   job.AccountID.String(),
		"transactions": transactionsPayload,
	}
	
	envelope := events.NewEventEnvelope(events.EventTypeParserCSVParsed, job.TenantID, eventPayload)
	
	outboxEvent := &models.OutboxEvent{
		ID:            uuid.New(),
		Topic:         "parser.csv.parsed",
		Payload:       envelope.ToMap(),
		CreatedAt:     time.Now(),
		RetryCount:    0,
		SchemaVersion: events.EventSchemaVersionV1,
		EventKey:      job.TenantID.String(), // Для партиционирования
	}
	
	if err := s.outboxRepo.Create(ctx, outboxEvent); err != nil {
		s.logger.Error("failed to create outbox event",
			zap.String("job_id", job.ID.String()),
			zap.Error(err),
		)
		return fmt.Errorf("failed to create outbox event: %w", err)
	}

	s.logger.Info("job committed, event created in outbox",
		zap.String("job_id", job.ID.String()),
		zap.Int("transactions_count", len(job.Transactions)),
	)

	return nil
}

