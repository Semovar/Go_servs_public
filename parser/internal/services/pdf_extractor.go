package services

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"go.uber.org/zap"
)

// PDFExtractor извлекает текст из PDF файлов
type PDFExtractor struct {
	logger *zap.Logger
}

// NewPDFExtractor создает новый экстрактор PDF
func NewPDFExtractor(logger *zap.Logger) *PDFExtractor {
	return &PDFExtractor{
		logger: logger,
	}
}

// ExtractText извлекает текст из PDF файла (для выписок)
// Использует внешний инструмент pdftotext (poppler-utils) или возвращает ошибку
func (e *PDFExtractor) ExtractText(reader io.Reader) (string, error) {
	// Читаем весь файл в память
	data, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("failed to read PDF: %w", err)
	}

	// Создаем временный файл
	tmpFile, err := os.CreateTemp("", "parser-*.pdf")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	// Записываем данные во временный файл
	if _, err := tmpFile.Write(data); err != nil {
		return "", fmt.Errorf("failed to write temp file: %w", err)
	}
	tmpFile.Close()

	// Используем pdftotext для извлечения текста
	// Пробуем полный путь, затем просто имя команды
	pdftotextPath := "/usr/bin/pdftotext"
	if _, err := os.Stat(pdftotextPath); os.IsNotExist(err) {
		// Если полного пути нет, пробуем найти в PATH
		pdftotextPath = "pdftotext"
	}

	cmd := exec.Command(pdftotextPath, "-layout", tmpFile.Name(), "-")
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Логируем детали ошибки для отладки
		e.logger.Error("pdftotext execution failed",
			zap.String("path", pdftotextPath),
			zap.String("tmp_file", tmpFile.Name()),
			zap.String("error", err.Error()),
			zap.String("output", string(output)),
		)
		// Если pdftotext не установлен, возвращаем ошибку
		return "", fmt.Errorf("pdftotext not available (install poppler-utils): %w", err)
	}

	return string(output), nil
}

// ExtractReceiptData извлекает данные из чека PDF
// Ищет "Итого" и сумму рядом с ним
func (e *PDFExtractor) ExtractReceiptData(reader io.Reader) (*ReceiptData, error) {
	text, err := e.ExtractText(reader)
	if err != nil {
		return nil, err
	}

	receipt := &ReceiptData{
		FullText: text,
		Lines:    strings.Split(text, "\n"),
	}

	// Ищем "Итого" или "Total" и сумму рядом
	// Паттерны: "Итого: 1234.56", "ИТОГО 1234,56", "Total: 1234.56"
	totalPatterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)(?:итого|total)[:\s]*([\d\s]+[.,]\d{2})`),
		regexp.MustCompile(`(?i)(?:итого|total)[:\s]*([\d\s]+)`),
		regexp.MustCompile(`(?i)([\d\s]+[.,]\d{2})\s*(?:итого|total)`),
	}

	for _, pattern := range totalPatterns {
		matches := pattern.FindStringSubmatch(text)
		if len(matches) > 1 {
			amountStr := strings.ReplaceAll(matches[1], " ", "")
			amountStr = strings.ReplaceAll(amountStr, ",", ".")
			// Парсим сумму
			var amount float64
			if _, err := fmt.Sscanf(amountStr, "%f", &amount); err == nil {
				receipt.Total = &amount
				break
			}
		}
	}

	// Ищем дату (формат ДД.ММ.ГГГГ или ДД/ММ/ГГГГ)
	datePattern := regexp.MustCompile(`(\d{1,2}[./-]\d{1,2}[./-]\d{2,4})`)
	dateMatch := datePattern.FindStringSubmatch(text)
	if len(dateMatch) > 1 {
		receipt.Date = &dateMatch[1]
	}

	// Извлекаем товары (строки до "ИТОГО" с ценами)
	var items []string
	for _, line := range receipt.Lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Если встретили "ИТОГО", прекращаем сбор товаров
		if regexp.MustCompile(`(?i)(?:итого|total)`).MatchString(line) {
			break
		}

		// Если в строке есть цена (число с точкой/запятой и двумя знаками)
		if regexp.MustCompile(`\d+[.,]\d{2}`).MatchString(line) {
			items = append(items, line)
		}
	}

	receipt.Items = items

	return receipt, nil
}

// ReceiptData представляет данные из чека
type ReceiptData struct {
	FullText string   `json:"full_text"`
	Lines    []string `json:"lines"`
	Total    *float64 `json:"total,omitempty"`
	Date     *string  `json:"date,omitempty"`
	Items    []string `json:"items,omitempty"`
}

// OCRService интерфейс для будущей реализации OCR
// Позволяет распознавать текст с изображений чеков
type OCRService interface {
	// RecognizeReceipt распознает текст с изображения чека
	RecognizeReceipt(imageData []byte) ([]string, error)
}

// ReceiptParser парсит данные из чека в транзакцию
type ReceiptParser struct {
	ocrService OCRService // Опционально, для будущего OCR
	logger     *zap.Logger
}

// NewReceiptParser создает новый парсер чеков
func NewReceiptParser(ocrService OCRService, logger *zap.Logger) *ReceiptParser {
	return &ReceiptParser{
		ocrService: ocrService,
		logger:     logger,
	}
}

// ParseReceipt парсит данные чека в транзакцию
func (p *ReceiptParser) ParseReceipt(receipt *ReceiptData) (*ReceiptTransaction, error) {
	if receipt.Total == nil {
		return nil, fmt.Errorf("total amount not found in receipt")
	}

	tx := &ReceiptTransaction{
		Amount:      *receipt.Total,
		Description: "Покупка по чеку",
		Currency:    "RUB",
	}

	// Если есть дата, используем её
	if receipt.Date != nil {
		tx.Date = *receipt.Date
	}

	// Формируем описание из товаров
	if len(receipt.Items) > 0 {
		itemsDesc := strings.Join(receipt.Items[:min(5, len(receipt.Items))], ", ")
		if len(receipt.Items) > 5 {
			itemsDesc += "..."
		}
		tx.Description = itemsDesc
	}

	return tx, nil
}

// ReceiptTransaction представляет транзакцию из чека
type ReceiptTransaction struct {
	Amount      float64 `json:"amount"`
	Description string  `json:"description"`
	Date        string  `json:"date"` // YYYY-MM-DD или DD.MM.YYYY
	Currency    string  `json:"currency"`
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

