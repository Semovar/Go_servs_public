package parsers

import (
	"fmt"
	"io"
	"strings"
)

// Parser интерфейс для парсеров файлов
type Parser interface {
	Parse(reader io.Reader) (*ParseResult, error)
}

// GetParser определяет нужный парсер по расширению файла
// Для PDF возвращает SberParserAdapter (без extractor, для использования с уже извлеченным текстом)
func GetParser(filename string) (Parser, error) {
	filename = strings.ToLower(filename)

	if strings.HasSuffix(filename, ".pdf") {
		return NewSberParserAdapter(), nil
	} else if strings.HasSuffix(filename, ".csv") {
		return NewTBankParser(), nil
	}

	return nil, fmt.Errorf("unsupported file format: %s", filename)
}

// GetParserWithReader возвращает парсер с поддержкой io.Reader
// Устаревшая функция - используйте напрямую NewSberParserAdapterWithExtractor или NewTBankParser
func GetParserWithReader(filename string) (Parser, error) {
	filename = strings.ToLower(filename)

	if strings.HasSuffix(filename, ".pdf") {
		// Для PDF используем SberParser без extractor (extractor должен быть передан отдельно)
		return NewSberParserAdapter(), nil
	} else if strings.HasSuffix(filename, ".csv") {
		return NewTBankParser(), nil
	}

	return nil, fmt.Errorf("unsupported file format: %s", filename)
}

// ReceiptParserAdapter удален отсюда, чтобы избежать циклического импорта
// Используется напрямую в services/parse_service.go

