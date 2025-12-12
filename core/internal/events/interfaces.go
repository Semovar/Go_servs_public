package events

import (
	"context"
	"core/internal/models"

	"github.com/google/uuid"
)

// TransactionUpdater интерфейс для обновления транзакций
// Используется для разрыва циклической зависимости между events и services
type TransactionUpdater interface {
	UpdatePredictedCategory(
		ctx context.Context,
		tenantID, transactionID uuid.UUID,
		predictedCategoryID *uuid.UUID,
		predictedConfidence *float64,
	) (*models.Transaction, error)
}

// TransactionCreator интерфейс для создания транзакций
type TransactionCreator interface {
	Create(ctx context.Context, tenantID uuid.UUID, transaction *models.TransactionCreate) (*models.Transaction, error)
	BatchCreate(ctx context.Context, tenantID uuid.UUID, clientRequestID string, transactions []*models.TransactionCreate) (string, error)
}

