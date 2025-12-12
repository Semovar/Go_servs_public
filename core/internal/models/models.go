package models

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Transaction представляет транзакцию
type Transaction struct {
	ID                   uuid.UUID  `json:"id" db:"id"`
	TenantID             uuid.UUID  `json:"tenant_id" db:"tenant_id"`
	ExternalID           *string    `json:"external_id,omitempty" db:"external_id"`
	AccountID            uuid.UUID  `json:"account_id" db:"account_id"`
	CategoryID           *uuid.UUID `json:"category_id,omitempty" db:"category_id"`
	Amount               float64    `json:"amount" db:"amount"`
	TransactionDate      time.Time  `json:"transaction_date" db:"transaction_date"`
	TransactionTime      string     `json:"transaction_time" db:"transaction_time"`
	Description          *string    `json:"description,omitempty" db:"description"`
	Receipt              *string    `json:"receipt,omitempty" db:"receipt"`
	Currency             string     `json:"currency" db:"currency"`
	ExchangeRate         float64    `json:"exchange_rate" db:"exchange_rate"`
	PredictedCategoryID  *uuid.UUID `json:"predicted_category_id,omitempty" db:"predicted_category_id"`
	PredictedConfidence  *float64   `json:"predicted_confidence,omitempty" db:"predicted_confidence"`
	CreatedAt            time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at" db:"updated_at"`
}

// TransactionCreate представляет запрос на создание транзакции
type TransactionCreate struct {
	ExternalID      *string    `json:"external_id,omitempty"`
	AccountID       uuid.UUID  `json:"account_id"`
	CategoryID      *uuid.UUID `json:"category_id,omitempty"`
	Amount          float64    `json:"amount"`
	TransactionDate time.Time  `json:"transaction_date"`
	TransactionTime string     `json:"transaction_time"`
	Description     *string    `json:"description,omitempty"`
	Receipt         *string    `json:"receipt,omitempty"`
	Currency        string     `json:"currency"`
	ExchangeRate    float64    `json:"exchange_rate"`
}

// TransactionPatch представляет обновление транзакции
type TransactionPatch struct {
	CategoryID         *uuid.UUID `json:"category_id,omitempty"`
	Description        *string    `json:"description,omitempty"`
	Confirmed          *bool      `json:"confirmed,omitempty"`
	PredictedCategoryID *uuid.UUID `json:"predicted_category_id,omitempty"`
	PredictedConfidence *float64   `json:"predicted_confidence,omitempty"`
}

// TransactionFilter представляет фильтры для списка транзакций
type TransactionFilter struct {
	From      *time.Time
	To        *time.Time
	AccountID *uuid.UUID
	Limit     int
	Offset    int
}

// AnalyticsFilter представляет фильтры для аналитики
type AnalyticsFilter struct {
	From      *time.Time
	To        *time.Time
	MinAmount *float64
	MaxAmount *float64
}

// Account представляет счет
type Account struct {
	ID          uuid.UUID `json:"id" db:"id"`
	TenantID    uuid.UUID `json:"tenant_id" db:"tenant_id"`
	AccountName string    `json:"account_name" db:"account_name"`
	BankID      uuid.UUID `json:"bank_id" db:"bank_id"`
	AccountType string    `json:"account_type" db:"account_type"`
	CreditLimit *float64  `json:"credit_limit,omitempty" db:"credit_limit"`
	InterestRate *float64 `json:"interest_rate,omitempty" db:"interest_rate"`
	Description *string   `json:"description,omitempty" db:"description"`
	Currency    string    `json:"currency" db:"currency"`
}

// Bank представляет банк (личный список для каждого tenant)
type Bank struct {
	ID       uuid.UUID `json:"id" db:"id"`
	TenantID uuid.UUID `json:"tenant_id" db:"tenant_id"`
	Name     string    `json:"name" db:"name"`
}

// Category представляет категорию
type Category struct {
	ID             uuid.UUID  `json:"id" db:"id"`
	TenantID       uuid.UUID  `json:"tenant_id" db:"tenant_id"`
	Name           string     `json:"name" db:"name"`
	Type           string     `json:"type" db:"type"`
	Description    *string    `json:"description,omitempty" db:"description"`
	SupercategoryID *uuid.UUID `json:"supercategory_id,omitempty" db:"supercategory_id"`
	GlobalEntityID int64      `json:"-" db:"global_entity_id"` // Не экспортируем в JSON, но нужно для БД
}

// Supercategory представляет надкатегорию
type Supercategory struct {
	ID            uuid.UUID `json:"id" db:"id"`
	TenantID      uuid.UUID `json:"tenant_id" db:"tenant_id"`
	Name          string    `json:"name" db:"name"`
	Description   *string   `json:"description,omitempty" db:"description"`
	GlobalEntityID int64    `json:"-" db:"global_entity_id"` // Не экспортируем в JSON, но нужно для БД
}

// Goal представляет цель
type Goal struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	TenantID      uuid.UUID  `json:"tenant_id" db:"tenant_id"`
	Name          string     `json:"name" db:"name"`
	TargetAmount  float64    `json:"target_amount" db:"target_amount"`
	StartDate     time.Time  `json:"start_date" db:"start_date"`
	EndDate       *time.Time `json:"end_date,omitempty" db:"end_date"`
	CurrentBalance float64   `json:"current_balance" db:"current_balance"`
	AccountID     *uuid.UUID `json:"account_id,omitempty" db:"account_id"`
	InterestRate  *float64   `json:"interest_rate,omitempty" db:"interest_rate"`
	Description   *string    `json:"description,omitempty" db:"description"`
}

// GoalCreate представляет запрос на создание цели
type GoalCreate struct {
	Name         string     `json:"name"`
	TargetAmount float64    `json:"target_amount"`
	StartDate    time.Time  `json:"start_date"`
	EndDate      *time.Time `json:"end_date,omitempty"`
	AccountID    *uuid.UUID `json:"account_id,omitempty"`
	InterestRate *float64   `json:"interest_rate,omitempty"`
	Description  *string    `json:"description,omitempty"`
}

// UnmarshalJSON кастомный парсинг для поддержки формата даты YYYY-MM-DD
func (g *GoalCreate) UnmarshalJSON(data []byte) error {
	// Временная структура для парсинга
	type Alias GoalCreate
	aux := &struct {
		StartDate string  `json:"start_date"`
		EndDate   *string `json:"end_date,omitempty"`
		*Alias
	}{
		Alias: (*Alias)(g),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	// Парсим start_date (обязательное поле)
	if aux.StartDate != "" {
		parsed, err := parseDate(aux.StartDate)
		if err != nil {
			return fmt.Errorf("invalid start_date format: %w", err)
		}
		g.StartDate = parsed
	}

	// Парсим end_date (опциональное поле)
	if aux.EndDate != nil && *aux.EndDate != "" {
		parsed, err := parseDate(*aux.EndDate)
		if err != nil {
			return fmt.Errorf("invalid end_date format: %w", err)
		}
		g.EndDate = &parsed
	}

	return nil
}

// parseDate парсит дату в формате YYYY-MM-DD или RFC3339
func parseDate(dateStr string) (time.Time, error) {
	// Пробуем сначала формат YYYY-MM-DD
	if t, err := time.Parse("2006-01-02", dateStr); err == nil {
		return t, nil
	}
	// Пробуем RFC3339
	if t, err := time.Parse(time.RFC3339, dateStr); err == nil {
		return t, nil
	}
	// Пробуем RFC3339Nano
	if t, err := time.Parse(time.RFC3339Nano, dateStr); err == nil {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("unable to parse date: %s", dateStr)
}

// GoalContribution представляет пополнение цели
type GoalContribution struct {
	ID                 uuid.UUID `json:"id" db:"id"`
	GoalID             uuid.UUID `json:"goal_id" db:"goal_id"`
	ContributionDate   time.Time `json:"contribution_date" db:"contribution_date"`
	ContributionAmount float64   `json:"contribution_amount" db:"contribution_amount"`
}

// BatchJob представляет задачу батч-обработки
type BatchJob struct {
	ID              uuid.UUID  `json:"id" db:"id"`
	TenantID        uuid.UUID  `json:"tenant_id" db:"tenant_id"`
	ClientRequestID string     `json:"client_request_id" db:"client_request_id"`
	Status          string     `json:"status" db:"status"`
	TransactionCount int       `json:"transaction_count" db:"transaction_count"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	CompletedAt     *time.Time `json:"completed_at,omitempty" db:"completed_at"`
}

// OutboxEvent представляет событие для отправки в Kafka
type OutboxEvent struct {
	ID           uuid.UUID              `json:"id" db:"id"`
	Topic        string                 `json:"topic" db:"topic"`
	Payload      map[string]interface{} `json:"payload" db:"payload"`
	CreatedAt    time.Time              `json:"created_at" db:"created_at"`
	SentAt       *time.Time             `json:"sent_at,omitempty" db:"sent_at"`
	RetryCount   int                    `json:"retry_count" db:"retry_count"`
	SchemaVersion string                `json:"schema_version,omitempty" db:"schema_version"`
	EventKey     string                 `json:"event_key,omitempty" db:"event_key"` // Для партиционирования
}

// DLQEvent представляет событие в Dead Letter Queue
type DLQEvent struct {
	ID            uuid.UUID              `json:"id" db:"id"`
	OriginalEventID uuid.UUID           `json:"original_event_id" db:"original_event_id"`
	Topic         string                 `json:"topic" db:"topic"`
	Payload       map[string]interface{} `json:"payload" db:"payload"`
	ErrorMessage  string                 `json:"error_message" db:"error_message"`
	RetryCount    int                    `json:"retry_count" db:"retry_count"`
	MaxRetries    int                    `json:"max_retries" db:"max_retries"`
	CreatedAt     time.Time              `json:"created_at" db:"created_at"`
	LastRetryAt   *time.Time             `json:"last_retry_at,omitempty" db:"last_retry_at"`
	TenantID      *uuid.UUID             `json:"tenant_id,omitempty" db:"tenant_id"`
}

// AnalyticsSummary представляет аналитическую сводку
type AnalyticsSummary struct {
	TotalIncome  float64 `json:"total_income"`
	TotalExpense float64 `json:"total_expense"`
	Balance      float64 `json:"balance"`
}

// CategoryAggregation представляет агрегацию по категориям
type CategoryAggregation struct {
	CategoryID   uuid.UUID `json:"category_id"`
	CategoryName string    `json:"category_name"`
	Amount       float64   `json:"amount"`
	Count        int       `json:"count"`
}

// MonthlyTrend представляет данные по месяцам
type MonthlyTrend struct {
	Year    int     `json:"year"`
	Month   int     `json:"month"`
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
	Balance float64 `json:"balance"`
	Count   int     `json:"count"`
}

// CategoryTrend представляет тренд по категории
type CategoryTrend struct {
	CategoryID   uuid.UUID      `json:"category_id"`
	CategoryName string         `json:"category_name"`
	Months       []MonthlyValue `json:"months"`
	Total        float64        `json:"total"`
	Average      float64        `json:"average"`
}

// MonthlyValue значение за месяц
type MonthlyValue struct {
	Year   int     `json:"year"`
	Month  int     `json:"month"`
	Amount float64 `json:"amount"`
	Count  int     `json:"count"`
}

// TopCategory топовая категория
type TopCategory struct {
	CategoryID   uuid.UUID `json:"category_id"`
	CategoryName string    `json:"category_name"`
	Amount       float64   `json:"amount"`
	Count        int       `json:"count"`
	Percentage   float64   `json:"percentage"`
}

// AccountAggregation представляет агрегацию по счетам
type AccountAggregation struct {
	AccountID   uuid.UUID `json:"account_id"`
	AccountName string    `json:"account_name"`
	BankName    string    `json:"bank_name"`
	Amount      float64   `json:"amount"`
	Count       int       `json:"count"`
	Income      float64   `json:"income"`
	Expense     float64   `json:"expense"`
}

// BankAggregation представляет агрегацию по банкам
type BankAggregation struct {
	BankID   uuid.UUID `json:"bank_id"`
	BankName string    `json:"bank_name"`
	Amount   float64   `json:"amount"`
	Count    int       `json:"count"`
	Income   float64   `json:"income"`
	Expense  float64   `json:"expense"`
}


// Tenant представляет организацию/пользователя
type Tenant struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// User представляет пользователя системы
type User struct {
	ID           uuid.UUID `json:"id" db:"id"`
	TenantID     uuid.UUID `json:"tenant_id" db:"tenant_id"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	Roles        []string  `json:"roles" db:"roles"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// RefreshToken представляет refresh токен
type RefreshToken struct {
	ID        uuid.UUID `json:"id" db:"id"`
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	TokenHash string    `json:"-" db:"token_hash"`
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

