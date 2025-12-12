package finance

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// CurrencyConverter конвертирует валюты в рубли
type CurrencyConverter struct {
	client  *http.Client
	baseURL string
}

// NewCurrencyConverter создает новый конвертер валют
func NewCurrencyConverter() *CurrencyConverter {
	return &CurrencyConverter{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseURL: "https://api.exchangerate-api.com/v4/latest", // Бесплатный API
	}
}

// ConvertToRUB конвертирует сумму из указанной валюты в рубли
func (c *CurrencyConverter) ConvertToRUB(amount float64, currency string) (float64, error) {
	if currency == "RUB" {
		return amount, nil
	}

	// Используем бесплатный API exchangerate-api.com
	// Для production лучше использовать платный API с кэшированием
	url := fmt.Sprintf("%s/%s", c.baseURL, currency)
	
	resp, err := c.client.Get(url)
	if err != nil {
		// Fallback: возвращаем исходную сумму при ошибке
		return amount, fmt.Errorf("failed to fetch exchange rate: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return amount, fmt.Errorf("exchange rate API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return amount, fmt.Errorf("failed to read response: %w", err)
	}

	var data struct {
		Rates map[string]float64 `json:"rates"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return amount, fmt.Errorf("failed to parse response: %w", err)
	}

	rate, ok := data.Rates["RUB"]
	if !ok {
		return amount, fmt.Errorf("RUB rate not found for currency %s", currency)
	}

	return amount * rate, nil
}

// GetExchangeRate получает курс валюты к рублю
func (c *CurrencyConverter) GetExchangeRate(currency string) (float64, error) {
	if currency == "RUB" {
		return 1.0, nil
	}

	converted, err := c.ConvertToRUB(1.0, currency)
	if err != nil {
		return 0, err
	}
	return converted, nil
}

