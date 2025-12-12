package parsers

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"parser/internal/models"
)

// TBankParser парсит CSV выгрузки Т-Банка
type TBankParser struct{}

// NewTBankParser создает новый парсер Т-Банка
func NewTBankParser() *TBankParser {
	return &TBankParser{}
}

// Parse парсит CSV файл Т-Банка
func (p *TBankParser) Parse(reader io.Reader) (*ParseResult, error) {
	// Создаем CSV reader с настройками для Т-Банка
	csvReader := csv.NewReader(reader)
	csvReader.Comma = ';'
	csvReader.LazyQuotes = true
	csvReader.TrimLeadingSpace = true

	// Читаем заголовки
	headers, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV headers: %w", err)
	}

	// Находим индексы нужных колонок
	headerMap := make(map[string]int)
	for i, header := range headers {
		headerMap[strings.TrimSpace(header)] = i
	}

	// Проверяем наличие обязательных колонок
	requiredCols := []string{"Дата операции", "Сумма операции", "Описание"}
	for _, col := range requiredCols {
		if _, ok := headerMap[col]; !ok {
			return nil, fmt.Errorf("missing required column: %s", col)
		}
	}

	// Индексы колонок
	dateIdx := headerMap["Дата операции"]
	amountIdx := headerMap["Сумма операции"]
	descIdx := headerMap["Описание"]
	mccIdx := -1
	cardIdx := -1

	if idx, ok := headerMap["MCC"]; ok {
		mccIdx = idx
	}
	if idx, ok := headerMap["Номер карты"]; ok {
		cardIdx = idx
	}

	transactions := []models.ParsedTransaction{}
	accountNumbers := make(map[string]bool)
	dateFormat := "02.01.2006 15:04:05"

	// Читаем строки
	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read CSV record: %w", err)
		}

		if len(record) <= dateIdx || len(record) <= amountIdx || len(record) <= descIdx {
			continue // Пропускаем неполные строки
		}

		// Парсим дату
		dateStr := strings.TrimSpace(record[dateIdx])
		dt, err := time.Parse(dateFormat, dateStr)
		if err != nil {
			// Пробуем альтернативный формат
			dt, err = time.Parse("02.01.2006", dateStr)
			if err != nil {
				continue // Пропускаем строки с невалидной датой
			}
		}

		// Парсим сумму
		amountStr := strings.TrimSpace(record[amountIdx])
		// Заменяем запятую на точку для парсинга
		amountStr = strings.ReplaceAll(amountStr, ",", ".")
		amount, err := strconv.ParseFloat(amountStr, 64)
		if err != nil {
			continue // Пропускаем строки с невалидной суммой
		}

		// Описание
		description := strings.TrimSpace(record[descIdx])

		// Добавляем MCC если есть
		if mccIdx >= 0 && mccIdx < len(record) && strings.TrimSpace(record[mccIdx]) != "" {
			description += fmt.Sprintf(" (MCC: %s)", strings.TrimSpace(record[mccIdx]))
		}

		// Номер карты
		var accountNumber string
		if cardIdx >= 0 && cardIdx < len(record) {
			accountNumber = strings.TrimSpace(record[cardIdx])
			if accountNumber != "" {
				accountNumbers[accountNumber] = true
			}
		}

		// Формируем время
		timeStr := dt.Format("15:04:05")

		transactions = append(transactions, models.ParsedTransaction{
			Amount:      amount,
			Description: description,
			Date:        dt.Format("2006-01-02"),
			Time:        &timeStr,
			Currency:    "RUB", // По умолчанию RUB для Т-Банка
		})
	}

	// Преобразуем map в slice
	accountList := make([]string, 0, len(accountNumbers))
	for acc := range accountNumbers {
		if acc != "" {
			accountList = append(accountList, acc)
		}
	}

	return &ParseResult{
		Transactions:  transactions,
		AccountNumbers: accountList,
	}, nil
}

