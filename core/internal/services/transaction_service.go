package services

import (
	"context"
	"core/internal/events"
	"core/internal/models"
	"core/internal/repository"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type TransactionService struct {
	repo         repository.TransactionRepository
	accountRepo  repository.AccountRepository
	goalRepo     repository.GoalRepository
	batchJobRepo repository.BatchJobRepository
	outboxRepo   repository.OutboxRepository
	eventProducer *events.Producer
	logger       *zap.Logger
}

func NewTransactionService(
	repo repository.TransactionRepository,
	accountRepo repository.AccountRepository,
	goalRepo repository.GoalRepository,
	batchJobRepo repository.BatchJobRepository,
	outboxRepo repository.OutboxRepository,
	eventProducer *events.Producer,
	logger *zap.Logger,
) *TransactionService {
	return &TransactionService{
		repo:          repo,
		accountRepo:   accountRepo,
		goalRepo:      goalRepo,
		batchJobRepo:  batchJobRepo,
		outboxRepo:    outboxRepo,
		eventProducer: eventProducer,
		logger:        logger,
	}
}

func (s *TransactionService) Create(ctx context.Context, tenantID uuid.UUID, req *models.TransactionCreate) (*models.Transaction, error) {
	exists, err := s.accountRepo.Exists(ctx, tenantID, req.AccountID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, fmt.Errorf("account not found")
	}

	// Check for existing transaction with external_id
	if req.ExternalID != nil && *req.ExternalID != "" {
		existing, err := s.repo.GetByExternalID(ctx, tenantID, *req.ExternalID)
		if err == nil && existing != nil {
			return existing, nil
		}
	}

	transactionTime := req.TransactionTime
	if transactionTime == "" {
		transactionTime = "00:00:00"
	}

	// Create transaction
	tx := &models.Transaction{
		ID:              uuid.New(),
		TenantID:        tenantID,
		ExternalID:      req.ExternalID,
		AccountID:       req.AccountID,
		CategoryID:      req.CategoryID,
		Amount:          req.Amount,
		TransactionDate: req.TransactionDate,
		TransactionTime: transactionTime,
		Description:     req.Description,
		Receipt:         req.Receipt,
		Currency:        req.Currency,
		ExchangeRate:    req.ExchangeRate,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := s.repo.Create(ctx, tx); err != nil {
		return nil, err
	}

	// Update goals if account is linked to a goal
	goals, err := s.goalRepo.GetByAccountID(ctx, tenantID, req.AccountID)
	if len(goals) > 0 {
		for _, goal := range goals {
			_ = s.goalRepo.UpdateBalance(ctx, tenantID, goal.ID, req.Amount)
			contribution := models.GoalContribution{
				ID:                 uuid.New(),
				GoalID:             goal.ID,
				ContributionDate:   req.TransactionDate,
				ContributionAmount: req.Amount,
			}
			_ = s.goalRepo.AddContribution(ctx, tenantID, goal.ID, contribution)
		}
	}

	// Publish event to outbox
	eventPayload := s.transactionToEventPayload(tx, events.EventTypeTransactionCreated, nil)
	event := &models.OutboxEvent{
		ID:            uuid.New(),
		Topic:         "transactions.created",
		Payload:       eventPayload,
		CreatedAt:     time.Now(),
		RetryCount:    0,
		SchemaVersion: events.EventSchemaVersionV1,
		EventKey:      tx.TenantID.String(),
	}
	_ = s.outboxRepo.Create(ctx, event)

	return tx, nil
}

func (s *TransactionService) BatchCreate(ctx context.Context, tenantID uuid.UUID, clientRequestID string, transactions []*models.TransactionCreate) (string, error) {
	if s.batchJobRepo != nil {
		existingJob, err := s.batchJobRepo.GetByClientRequestID(ctx, tenantID, clientRequestID)
		if err == nil && existingJob != nil {
			return existingJob.ID.String(), nil
		}
	}

	jobID := uuid.New()
	job := &models.BatchJob{
		ID:              jobID,
		TenantID:        tenantID,
		ClientRequestID: clientRequestID,
		Status:          "processing",
		TransactionCount: len(transactions),
		CreatedAt:       time.Now(),
	}

	txs := make([]*models.Transaction, 0, len(transactions))
	for _, req := range transactions {
		transactionTime := req.TransactionTime
		if transactionTime == "" {
			transactionTime = "00:00:00"
		}
		
		tx := &models.Transaction{
			ID:              uuid.New(),
			TenantID:        tenantID,
			ExternalID:      req.ExternalID,
			AccountID:       req.AccountID,
			CategoryID:      req.CategoryID,
			Amount:          req.Amount,
			TransactionDate: req.TransactionDate,
			TransactionTime: transactionTime,
			Description:     req.Description,
			Receipt:         req.Receipt,
			Currency:        req.Currency,
			ExchangeRate:    req.ExchangeRate,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}
		txs = append(txs, tx)
	}

	if s.batchJobRepo != nil {
		_ = s.batchJobRepo.Create(ctx, job)
	}

	if err := s.repo.CreateBatch(ctx, tenantID, txs); err != nil {
		if s.batchJobRepo != nil {
			_ = s.batchJobRepo.UpdateStatus(ctx, jobID, "failed", 0)
		}
		panic(fmt.Sprintf("failed to create batch transactions: %v", err))
	}

	if s.batchJobRepo != nil {
		_ = s.batchJobRepo.UpdateStatus(ctx, jobID, "completed", len(txs))
	}

	for _, tx := range txs {
		eventPayload := s.transactionToEventPayload(tx, events.EventTypeTransactionCreated, nil)
		event := &models.OutboxEvent{
			ID:            uuid.New(),
			Topic:         "transactions.created",
			Payload:       eventPayload,
			CreatedAt:     time.Now(),
			RetryCount:    0,
			SchemaVersion: events.EventSchemaVersionV1,
			EventKey:      tx.TenantID.String(),
		}
		_ = s.outboxRepo.Create(ctx, event)
	}

	return jobID.String(), nil
}

func (s *TransactionService) Update(ctx context.Context, tenantID, id uuid.UUID, patch *models.TransactionPatch) (*models.Transaction, error) {
	tx, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	if patch.Confirmed != nil && *patch.Confirmed {
		if tx.PredictedCategoryID != nil {
			if patch.CategoryID == nil {
				patch.CategoryID = tx.PredictedCategoryID
			}
		}
	}

	updated, err := s.repo.Update(ctx, tenantID, id, *patch)
	if err != nil {
		return nil, err
	}

	// Publish update event
	eventPayload := s.transactionToEventPayload(updated, events.EventTypeTransactionUpdated, patch.Confirmed)
	event := &models.OutboxEvent{
		ID:            uuid.New(),
		Topic:         "transactions.updated",
		Payload:       eventPayload,
		CreatedAt:     time.Now(),
		RetryCount:    0,
		SchemaVersion: events.EventSchemaVersionV1,
		EventKey:      updated.TenantID.String(),
	}
	_ = s.outboxRepo.Create(ctx, event)

	// If confirmed, publish retrain event
	if patch.Confirmed != nil && *patch.Confirmed {
		eventPayload := s.transactionToEventPayload(updated, events.EventTypeMLRetrainRequest, patch.Confirmed)
		retrainEvent := &models.OutboxEvent{
			ID:            uuid.New(),
			Topic:         "ml.retrain.request",
			Payload:       eventPayload,
			CreatedAt:     time.Now(),
			RetryCount:    0,
			SchemaVersion: events.EventSchemaVersionV1,
			EventKey:      updated.TenantID.String(),
		}
		_ = s.outboxRepo.Create(ctx, retrainEvent)
	}

	return updated, nil
}

func (s *TransactionService) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	return s.repo.Delete(ctx, tenantID, id)
}

func (s *TransactionService) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Transaction, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

// UpdatePredictedCategory updates only the predicted category and confidence
func (s *TransactionService) UpdatePredictedCategory(
	ctx context.Context,
	tenantID, transactionID uuid.UUID,
	predictedCategoryID *uuid.UUID,
	predictedConfidence *float64,
) (*models.Transaction, error) {
	patch := &models.TransactionPatch{
		PredictedCategoryID: predictedCategoryID,
		PredictedConfidence:  predictedConfidence,
	}
	return s.Update(ctx, tenantID, transactionID, patch)
}

func (s *TransactionService) List(ctx context.Context, tenantID uuid.UUID, filter models.TransactionFilter) ([]*models.Transaction, int, error) {
	return s.repo.List(ctx, tenantID, filter)
}

func (s *TransactionService) transactionToEventPayload(tx *models.Transaction, eventType string, confirmed *bool) map[string]interface{} {
	payloadData := map[string]interface{}{
		"id":               tx.ID.String(),
		"tenant_id":        tx.TenantID.String(),
		"account_id":       tx.AccountID.String(),
		"amount":           tx.Amount,
		"currency":         tx.Currency,
		"description":      tx.Description,
		"transaction_date": tx.TransactionDate.Format("2006-01-02"),
		"transaction_time": tx.TransactionTime,
		"created_at":       tx.CreatedAt.Format(time.RFC3339),
	}

	if tx.CategoryID != nil {
		payloadData["category_id"] = tx.CategoryID.String()
		if confirmed == nil {
			confirmed = boolPtr(true)
		}
	} else {
		payloadData["category_id"] = nil
	}
	
	if confirmed != nil {
		payloadData["confirmed"] = *confirmed
	} else {
		payloadData["confirmed"] = tx.CategoryID != nil
	}
	
	if tx.PredictedCategoryID != nil {
		payloadData["predicted_category_id"] = tx.PredictedCategoryID.String()
	} else {
		payloadData["predicted_category_id"] = nil
	}
	if tx.PredictedConfidence != nil {
		payloadData["predicted_confidence"] = *tx.PredictedConfidence
	} else {
		payloadData["predicted_confidence"] = nil
	}

	envelope := events.NewEventEnvelope(eventType, tx.TenantID, payloadData)
	return envelope.ToMap()
}

func boolPtr(b bool) *bool {
	return &b
}

