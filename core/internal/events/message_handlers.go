package events

import (
	"context"
	"core/internal/models"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// TransactionsClassifiedHandler handles transactions.classified events from ML service
type TransactionsClassifiedHandler struct {
	transactionUpdater TransactionUpdater
	logger             *zap.Logger
}

func NewTransactionsClassifiedHandler(
	transactionUpdater TransactionUpdater,
	logger *zap.Logger,
) *TransactionsClassifiedHandler {
	return &TransactionsClassifiedHandler{
		transactionUpdater: transactionUpdater,
		logger:             logger,
	}
}

func (h *TransactionsClassifiedHandler) HandleMessage(ctx context.Context, topic string, payload map[string]interface{}) error {
	// Extract payload from event envelope
	eventPayload, ok := payload["payload"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid event payload structure")
	}

	// Extract transaction ID
	transactionIDStr, ok := eventPayload["transaction_id"].(string)
	if !ok {
		return fmt.Errorf("missing transaction_id in payload")
	}

	transactionID, err := uuid.Parse(transactionIDStr)
	if err != nil {
		return fmt.Errorf("invalid transaction_id: %w", err)
	}

	// Extract tenant ID
	tenantIDStr, ok := eventPayload["tenant_id"].(string)
	if !ok {
		return fmt.Errorf("missing tenant_id in payload")
	}

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		return fmt.Errorf("invalid tenant_id: %w", err)
	}

	// Extract predicted category ID (optional)
	var predictedCategoryID *uuid.UUID
	if catIDStr, ok := eventPayload["predicted_category_id"].(string); ok && catIDStr != "" {
		catID, err := uuid.Parse(catIDStr)
		if err == nil {
			predictedCategoryID = &catID
		}
	}

	// Extract predicted confidence (optional)
	var predictedConfidence *float64
	if conf, ok := eventPayload["predicted_confidence"].(float64); ok {
		predictedConfidence = &conf
	}

	// Use service method to update
	_, err = h.transactionUpdater.UpdatePredictedCategory(ctx, tenantID, transactionID, predictedCategoryID, predictedConfidence)
	if err != nil {
		return fmt.Errorf("failed to update transaction: %w", err)
	}

	h.logger.Info("transaction classified",
		zap.String("transaction_id", transactionID.String()),
		zap.String("tenant_id", tenantID.String()),
		zap.Any("predicted_category_id", predictedCategoryID),
		zap.Any("predicted_confidence", predictedConfidence),
	)

	return nil
}

// ParserCSVParsedHandler handles parser.csv.parsed events from Parser service
type ParserCSVParsedHandler struct {
	transactionCreator TransactionCreator
	logger             *zap.Logger
}

func NewParserCSVParsedHandler(
	transactionCreator TransactionCreator,
	logger *zap.Logger,
) *ParserCSVParsedHandler {
	return &ParserCSVParsedHandler{
		transactionCreator: transactionCreator,
		logger:             logger,
	}
}

func (h *ParserCSVParsedHandler) HandleMessage(ctx context.Context, topic string, payload map[string]interface{}) error {
	// Extract payload from event envelope
	eventPayload, ok := payload["payload"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid event payload structure")
	}

	// Extract tenant ID
	tenantIDStr, ok := eventPayload["tenant_id"].(string)
	if !ok {
		return fmt.Errorf("missing tenant_id in payload")
	}

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		return fmt.Errorf("invalid tenant_id: %w", err)
	}

	// Extract transactions array
	transactions, ok := eventPayload["transactions"].([]interface{})
	if !ok {
		return fmt.Errorf("missing transactions array in payload")
	}

	// Extract account ID
	accountIDStr, ok := eventPayload["account_id"].(string)
	if !ok {
		return fmt.Errorf("missing account_id in payload")
	}

	accountID, err := uuid.Parse(accountIDStr)
	if err != nil {
		return fmt.Errorf("invalid account_id: %w", err)
	}

	// Batch processing: собираем все транзакции для создания батчем
	var txCreates []*models.TransactionCreate
	var validTransactions []map[string]interface{}

	// Парсим все транзакции
	for _, txData := range transactions {
		txMap, ok := txData.(map[string]interface{})
		if !ok {
			h.logger.Warn("invalid transaction data format", zap.Any("tx", txData))
			continue
		}

		// Parse amount
		amount, ok := txMap["amount"].(float64)
		if !ok {
			h.logger.Warn("missing or invalid amount", zap.Any("tx", txMap))
			continue
		}

		// Parse description
		var description *string
		if desc, ok := txMap["description"].(string); ok && desc != "" {
			description = &desc
		}

		// Parse date
		dateStr, ok := txMap["date"].(string)
		if !ok {
			h.logger.Warn("missing date", zap.Any("tx", txMap))
			continue
		}

		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			date, err = time.Parse(time.RFC3339, dateStr)
			if err != nil {
				h.logger.Warn("invalid date format", zap.String("date", dateStr), zap.Error(err))
				continue
			}
		}

		// Parse currency (default to RUB)
		currency := "RUB"
		if curr, ok := txMap["currency"].(string); ok && curr != "" {
			currency = curr
		}

		// Parse external_id if present
		var externalID *string
		if extID, ok := txMap["external_id"].(string); ok && extID != "" {
			externalID = &extID
		}

		// Parse time if present (default to 00:00:00 if not provided)
		transactionTime := "00:00:00"
		if timeStr, ok := txMap["time"].(string); ok && timeStr != "" {
			transactionTime = timeStr
		}

		// Parse category_id if present
		var categoryID *uuid.UUID
		if catIDStr, ok := txMap["category_id"].(string); ok && catIDStr != "" {
			catID, err := uuid.Parse(catIDStr)
			if err == nil {
				categoryID = &catID
			} else {
				h.logger.Warn("invalid category_id format", zap.String("category_id", catIDStr), zap.Error(err))
			}
		}

		// Convert to TransactionCreate model
		txCreate := &models.TransactionCreate{
			AccountID:       accountID,
			Amount:          amount,
			Description:     description,
			TransactionDate: date,
			TransactionTime: transactionTime,
			Currency:        currency,
			ExternalID:      externalID,
			CategoryID:      categoryID,
		}

		txCreates = append(txCreates, txCreate)
		validTransactions = append(validTransactions, txMap)
	}

	// Batch create transactions (транзакционно)
	if len(txCreates) > 0 {
		// Используем BatchCreate для транзакционного создания
		// Генерируем уникальный client_request_id для идемпотентности
		clientRequestID := fmt.Sprintf("parser-%s-%d", accountID.String(), time.Now().UnixNano())
		
		jobID, err := h.transactionCreator.BatchCreate(ctx, tenantID, clientRequestID, txCreates)
		if err != nil {
			return fmt.Errorf("failed to batch create transactions: %w", err)
		}

		h.logger.Info("batch created transactions from CSV",
			zap.String("job_id", jobID),
			zap.String("tenant_id", tenantID.String()),
			zap.String("account_id", accountID.String()),
			zap.Int("count", len(txCreates)),
		)
	}

	return nil
}

