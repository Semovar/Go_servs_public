package parsers

import (
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"parser/internal/models"
)

// SberParser парсит PDF выписки Сбербанка
type SberParser struct{}

// NewSberParser создает новый парсер Сбербанка
func NewSberParser() *SberParser {
	return &SberParser{}
}

// ParseText парсит текст из PDF файла Сбербанка
func (p *SberParser) ParseText(text string) (*ParseResult, error) {
	// Извлекаем номер счета из шапки
	accountNumber := extractAccountFromHeader(text)

	// Разбиваем на строки
	lines := strings.Split(text, "\n")
	var cleanLines []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			cleanLines = append(cleanLines, line)
		}
	}

	transactions := []models.ParsedTransaction{}
	i := 0

	for i < len(cleanLines) {
		line := cleanLines[i]
		parsed := parseSberLine(line)

		if parsed == nil {
			i++
			continue
		}

		if parsed.Type == "transaction" {
			// Если это НЕ перевод, берем следующую строку как описание
			if !parsed.IsTransfer && i+1 < len(cleanLines) {
				nextLine := cleanLines[i+1]
				nextParsed := parseSberLine(nextLine)
				// Проверяем, что следующая строка - не новая транзакция
				if nextParsed == nil || nextParsed.Type != "transaction" {
					parsed.Description += " | " + strings.TrimSpace(nextLine)
					i++ // Пропускаем строку с описанием
				}
			}

			transactions = append(transactions, models.ParsedTransaction{
				Amount:      parsed.Amount,
				Description: parsed.Description,
				Date:        parsed.Date,
				Time:        &parsed.Time,
				Currency:    "RUB", // По умолчанию RUB для Сбербанка
			})
		}

		i++
	}

	return &ParseResult{
		Transactions: transactions,
		AccountNumbers: []string{accountNumber},
	}, nil
}

// ParseResult представляет результат парсинга
type ParseResult struct {
	Transactions  []models.ParsedTransaction
	AccountNumbers []string
}

// parsedLine представляет распарсенную строку
type parsedLine struct {
	Type        string
	Date        string
	Time        string
	Amount      float64
	Description string
	Code        string
	IsTransfer  bool
	Comment     string
}

// extractAccountFromHeader извлекает номер счета/карты из шапки выписки
func extractAccountFromHeader(text string) string {
	// Ищем шаблон типа "•••• 1470| 40817 810 2 6710 2720053"
	pattern := regexp.MustCompile(
		`•{4}\s*\d{4}\|` + // Маскированный номер карты (•••• 1470|)
			`\s*(\d{5}\s?\d{3}\s?\d\s?\d{4}\s?\d{7})`, // Номер счета с пробелами
	)

	match := pattern.FindStringSubmatch(text)
	if len(match) > 1 {
		// Убираем пробелы из номера счета
		return strings.ReplaceAll(match[1], " ", "")
	}

	// Альтернативный вариант поиска номера карты
	cardPattern := regexp.MustCompile(`•{4}\s*(\d{4})`)
	cardMatch := cardPattern.FindStringSubmatch(text)
	if len(cardMatch) > 1 {
		return "••••" + cardMatch[1] // Сохраняем в формате ••••1234
	}

	return ""
}

// parseSberLine парсит строку выписки Сбербанка
func parseSberLine(line string) *parsedLine {
	if line == "" || strings.TrimSpace(line) == "" {
		return nil
	}

	// Основной паттерн для обычных операций
	opPattern := regexp.MustCompile(
		`(?P<date>\d{2}\.\d{2}\.\d{4})\s(?P<time>\d{2}:\d{2})\s+` +
			`(?P<code>\d{6})\s+(?P<description>.+?)\s+` +
			`(?P<sign>\+?)(?P<amount>\d+[\d\s]*,\d{2})\s+` +
			`(?P<balance>[\d\s]+,\d{2})`,
	)

	// Паттерн для переводов (захватывает полное описание)
	transferPattern := regexp.MustCompile(
		`(?P<date>\d{2}\.\d{2}\.\d{4})\s(?P<time>\d{2}:\d{2})\s+` +
			`(?P<code>\d{6})\s+(?P<full_description>.+?\s(?:перевод).+?)\s+` +
			`(?P<sign>\+?)(?P<amount>\d+[\d\s]*,\d{2})\s+` +
			`(?P<balance>[\d\s]+,\d{2})`,
	)

	// Паттерн для комментариев
	commentPattern := regexp.MustCompile(
		`(?P<date>\d{2}\.\d{2}\.\d{4})\s+(?P<comment>.+?)\.\s*Операция по карте`,
	)

	// Сначала проверяем, не перевод ли это
	if transferMatch := transferPattern.FindStringSubmatch(line); transferMatch != nil {
		subexpNames := transferPattern.SubexpNames()
		matchMap := make(map[string]string)
		for i, name := range subexpNames {
			if i > 0 && i <= len(transferMatch) {
				matchMap[name] = transferMatch[i]
			}
		}

		amountStr := strings.ReplaceAll(matchMap["amount"], " ", "")
		amountStr = strings.ReplaceAll(amountStr, ",", ".")
		amount, err := strconv.ParseFloat(amountStr, 64)
		if err != nil {
			return nil
		}

		if matchMap["sign"] != "+" {
			amount = -amount
		}

		// Парсим дату
		date, err := time.Parse("02.01.2006", matchMap["date"])
		if err != nil {
			return nil
		}

		return &parsedLine{
			Type:        "transaction",
			Date:        date.Format("2006-01-02"),
			Time:        matchMap["time"],
			Amount:      amount,
			Description: strings.TrimSpace(matchMap["full_description"]),
			Code:        matchMap["code"],
			IsTransfer:  true,
		}
	}

	// Обычные операции
	if opMatch := opPattern.FindStringSubmatch(line); opMatch != nil {
		subexpNames := opPattern.SubexpNames()
		matchMap := make(map[string]string)
		for i, name := range subexpNames {
			if i > 0 && i <= len(opMatch) {
				matchMap[name] = opMatch[i]
			}
		}

		amountStr := strings.ReplaceAll(matchMap["amount"], " ", "")
		amountStr = strings.ReplaceAll(amountStr, ",", ".")
		amount, err := strconv.ParseFloat(amountStr, 64)
		if err != nil {
			return nil
		}

		if matchMap["sign"] != "+" {
			amount = -amount
		}

		// Парсим дату
		date, err := time.Parse("02.01.2006", matchMap["date"])
		if err != nil {
			return nil
		}

		return &parsedLine{
			Type:        "transaction",
			Date:        date.Format("2006-01-02"),
			Time:        matchMap["time"],
			Amount:      amount,
			Description: strings.TrimSpace(matchMap["description"]),
			Code:        matchMap["code"],
			IsTransfer:  false,
		}
	}

	// Комментарии
	if commentMatch := commentPattern.FindStringSubmatch(line); commentMatch != nil {
		subexpNames := commentPattern.SubexpNames()
		matchMap := make(map[string]string)
		for i, name := range subexpNames {
			if i > 0 && i <= len(commentMatch) {
				matchMap[name] = commentMatch[i]
			}
		}

		return &parsedLine{
			Type:    "comment",
			Comment: strings.TrimSpace(matchMap["comment"]),
		}
	}

	return nil
}

// PDFTextExtractor интерфейс для извлечения текста из PDF (разрывает циклический импорт)
type PDFTextExtractor interface {
	ExtractText(reader io.Reader) (string, error)
}

// SberParserAdapter адаптирует SberParser для работы с io.Reader
// Для PDF нужно сначала извлечь текст, затем парсить
type SberParserAdapter struct {
	parser    *SberParser
	extractor PDFTextExtractor // Интерфейс для извлечения текста из PDF
}

func (a *SberParserAdapter) Parse(reader io.Reader) (*ParseResult, error) {
	// Если есть extractor, используем его для извлечения текста из PDF
	if a.extractor != nil {
		text, err := a.extractor.ExtractText(reader)
		if err != nil {
			return nil, fmt.Errorf("failed to extract text from PDF: %w", err)
		}
		return a.parser.ParseText(text)
	}

	// Fallback: читаем как текст (для тестирования)
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	text := string(data)
	return a.parser.ParseText(text)
}

// NewSberParserAdapter создает адаптер для SberParser
func NewSberParserAdapter() *SberParserAdapter {
	return &SberParserAdapter{
		parser: NewSberParser(),
	}
}

// NewSberParserAdapterWithExtractor создает адаптер с extractor
func NewSberParserAdapterWithExtractor(extractor PDFTextExtractor) *SberParserAdapter {
	return &SberParserAdapter{
		parser:    NewSberParser(),
		extractor: extractor,
	}
}

