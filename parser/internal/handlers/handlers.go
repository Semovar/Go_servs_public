package handlers

import (
	"net/http"
	"parser/internal/middleware"
	"parser/internal/models"
	"parser/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type Handlers struct {
	parseService *services.ParseService
	logger       *zap.Logger
}

func NewHandlers(parseService *services.ParseService, logger *zap.Logger) *Handlers {
	return &Handlers{
		parseService: parseService,
		logger:       logger,
	}
}

// UploadFile обрабатывает загрузку файла
func (h *Handlers) UploadFile(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "tenant ID required",
		})
		return
	}

	tenantUUID, err := uuid.Parse(tenantID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid tenant ID",
		})
		return
	}

	// Получаем файл
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "missing file",
		})
		return
	}

	// Получаем account_id
	accountIDStr := c.PostForm("account_id")
	if accountIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "account_id is required",
		})
		return
	}

	accountID, err := uuid.Parse(accountIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid account_id",
		})
		return
	}

	// Открываем файл
	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to open file",
		})
		return
	}
	defer src.Close()

	// Парсим файл
	job, err := h.parseService.ParseFile(c.Request.Context(), tenantUUID, accountID, file.Filename, src)
	if err != nil {
		h.logger.Error("failed to parse file",
			zap.String("filename", file.Filename),
			zap.Error(err),
		)
		status := http.StatusInternalServerError
		if err.Error() == "unsupported file format: "+file.Filename {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Job уже сохранен в Redis через parseService

	c.JSON(http.StatusCreated, gin.H{
		"job_id": job.ID.String(),
		"status": job.Status,
	})
}

// GetResult возвращает результат парсинга
func (h *Handlers) GetResult(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "tenant ID required",
		})
		return
	}

	jobIDStr := c.Param("job_id")
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid job_id",
		})
		return
	}

	// Получаем job из Redis
	job, err := h.parseService.GetJobStatus(c.Request.Context(), jobID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "job not found",
		})
		return
	}

	// Проверяем tenant_id
	if job.TenantID.String() != tenantID {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "access denied",
		})
		return
	}

	result := models.ParseResultResponse{
		JobID:       job.ID.String(),
		TenantID:    job.TenantID.String(),
		AccountID:   job.AccountID.String(),
		Status:      job.Status,
		Transactions: job.Transactions, // Включаем транзакции если они есть
		Error:       job.Error,
		CreatedAt:   job.CreatedAt,
		UpdatedAt:   job.UpdatedAt,
	}

	c.JSON(http.StatusOK, result)
}

// Commit подтверждает результат парсинга (публикует в Kafka)
func (h *Handlers) Commit(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "tenant ID required",
		})
		return
	}

	jobIDStr := c.Param("job_id")
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid job_id",
		})
		return
	}

	// Получаем job из Redis
	job, err := h.parseService.GetJobStatus(c.Request.Context(), jobID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "job not found",
		})
		return
	}

	// Проверяем tenant_id
	if job.TenantID.String() != tenantID {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "access denied",
		})
		return
	}

	// Проверяем статус
	if job.Status != "completed" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "job is not completed",
			"status": job.Status,
		})
		return
	}

	// Проверяем, есть ли обновленные транзакции с категориями в теле запроса
	var requestBody map[string]interface{}
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&requestBody); err == nil {
			// Если есть транзакции в запросе, обновляем job
			if transactions, ok := requestBody["transactions"].([]interface{}); ok {
				updatedTransactions := make([]models.ParsedTransaction, 0, len(transactions))
				for _, txData := range transactions {
					txMap, ok := txData.(map[string]interface{})
					if !ok {
						continue
					}
					
					// Конвертируем обратно в ParsedTransaction
					tx := models.ParsedTransaction{
						Amount:      txMap["amount"].(float64),
						Description: txMap["description"].(string),
						Date:        txMap["date"].(string),
						Currency:    txMap["currency"].(string),
					}
					
					if timeStr, ok := txMap["time"].(string); ok && timeStr != "" {
						tx.Time = &timeStr
					}
					if extID, ok := txMap["external_id"].(string); ok && extID != "" {
						tx.ExternalID = &extID
					}
					if catID, ok := txMap["category_id"].(string); ok && catID != "" {
						tx.CategoryID = &catID
					}
					
					updatedTransactions = append(updatedTransactions, tx)
				}
				
				if len(updatedTransactions) > 0 {
					job.Transactions = updatedTransactions
					// Обновляем job в Redis
					if err := h.parseService.UpdateJobTransactions(c.Request.Context(), jobID, updatedTransactions); err != nil {
						h.logger.Warn("failed to update job transactions", zap.Error(err))
					}
				}
			}
		}
	}

	// Публикуем событие в Kafka для сохранения транзакций в Core service
	if err := h.parseService.CommitJob(c.Request.Context(), job); err != nil {
		h.logger.Error("failed to commit job",
			zap.String("job_id", jobID.String()),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to commit job",
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message": "result committed",
		"job_id":  job.ID.String(),
	})
}

// Health проверка здоровья сервиса
func (h *Handlers) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

