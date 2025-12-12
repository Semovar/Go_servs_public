# Budget SaaS - Go сервисы и Kafka интеграция

Описание Go микросервисов и их работы с Kafka для системы домашней бухгалтерии.

## 📋 Содержание

- [Go сервисы](#go-сервисы)
- [Работа с Kafka](#работа-с-kafka)
- [Технологический стек](#технологический-стек)
- [Структура проекта](#структура-проекта)

## 🚀 Go сервисы

### 1. Gateway Service

**Фреймворк**: Gin v1.9  
**Порт**: 8080  
**Модуль**: `gateway`

**Назначение**: API Gateway - единая точка входа для всех клиентов

**Основные функции**:
- JWT аутентификация и авторизация
- Rate limiting (Redis или in-memory fallback)
- CORS обработка
- Проксирование запросов к Core и Parser сервисам

**Структура**:
```
gateway/
├── cmd/server/          # Точка входа
├── internal/
│   ├── handlers/        # HTTP handlers (прокси к сервисам)
│   ├── clients/         # HTTP клиенты (CoreClient, ParserClient)
│   ├── middleware/      # Auth, CORS, Rate limit
│   └── config/          # Конфигурация
└── api/
    └── openapi.yaml     # OpenAPI спецификация
```

**Особенности**:
- Не работает напрямую с Kafka
- Проксирует запросы к внутренним сервисам
- Управляет сессиями через JWT токены

### 2. Core Service

**Фреймворк**: Chi v5  
**Порт**: 8081  
**Модуль**: `core`

**Назначение**: Бизнес-логика - управление транзакциями, счетами, аналитикой

**Основные функции**:
- Управление транзакциями, счетами, категориями
- Инвестиционный портфель
- Аналитика и отчеты
- Калькуляторы (кредиты)
- Интеграция с ML-сервисами через Kafka

**Структура**:
```
core/
├── cmd/
│   ├── server/          # Точка входа сервера
│   └── migrate/         # Миграции БД
├── internal/
│   ├── handlers/        # HTTP handlers
│   ├── services/        # Бизнес-логика
│   ├── repository/      # Доступ к данным
│   ├── events/          # Kafka Producer/Consumer
│   │   ├── producer.go  # Публикация событий
│   │   ├── consumer.go # Потребление событий
│   │   ├── outbox_worker.go # Outbox Pattern worker
│   │   └── message_handlers.go # Обработчики сообщений
│   └── models/          # Модели данных
└── migrations/          # SQL миграции
```

**Работа с Kafka**:
- **Producer**: публикует события `transactions.created`, `transactions.updated`, `ml.retrain.request`
- **Consumer**: обрабатывает `transactions.classified` (от ML), `parser.csv.parsed` (от Parser)
- **Outbox Pattern**: события пишутся в БД, затем публикуются через worker

### 3. Parser Service

**Фреймворк**: Gin v1.9  
**Порт**: 8082  
**Модуль**: `parser`

**Назначение**: Парсинг CSV/PDF выписок банков

**Основные функции**:
- Асинхронная обработка загруженных файлов
- Парсинг выписок (Сбербанк, Тинькофф и др.)
- Публикация результатов в Kafka

**Структура**:
```
parser/
├── cmd/server/          # Точка входа
├── internal/
│   ├── handlers/        # HTTP handlers (upload, result, commit)
│   ├── services/        # Парсинг CSV/PDF
│   ├── parsers/         # Парсеры банков (sber, tbank)
│   ├── events/          # Kafka Producer
│   │   ├── producer.go  # Публикация событий
│   │   └── outbox_worker.go # Outbox Pattern worker
│   └── repository/      # Outbox repository
└── migrations/          # SQL миграции
```

**Работа с Kafka**:
- **Producer**: публикует событие `parser.csv.parsed` после успешного парсинга
- **Outbox Pattern**: использует outbox для гарантии доставки

## 📨 Работа с Kafka

### Схема именования топиков

Формат: `{topicPrefix}.{eventType}.{version}`

По умолчанию: `budget-saas.{eventType}.v1`

Пример: `budget-saas.transactions.created.v1`

### Используемые топики

| Топик | Назначение | Publisher | Consumer | Consumer Group |
|-------|-----------|-----------|----------|----------------|
| `budget-saas.transactions.created.v1` | Создание транзакции | Core Service | - | - |
| `budget-saas.transactions.updated.v1` | Обновление транзакции | Core Service | - | - |
| `budget-saas.transactions.classified.v1` | Классификация ML | ML Service | Core Service | `core-service` |
| `budget-saas.parser.csv.parsed.v1` | Парсинг завершен | Parser Service | Core Service | `core-service` |
| `budget-saas.ml.retrain.request.v1` | Запрос переобучения | Core Service | ML Service | - |
| `budget-saas.ml.retrain.status.v1` | Статус переобучения | ML Service | - | - |
| `budget-saas.ml.model.deployed.v1` | Развертывание модели | ML Service | - | - |

### Партиционирование

**Стратегия**: Все топики партиционируются по `tenant_id` (UUID)

**Реализация в Producer**:
```go
// Извлекаем tenant_id из payload для партиционирования
var key []byte
if tenantID, ok := payload["tenant_id"].(string); ok && tenantID != "" {
    key = []byte(tenantID)  // tenant_id используется как message key
}

message := kafka.Message{
    Topic: fullTopic,
    Key:   key,  // Партиционирование по tenant_id
    Value: value,
}
```

**Преимущества**:
- Изоляция данных по tenant
- Гарантия порядка обработки событий одного tenant
- Распределение нагрузки между партициями

**Конфигурация**: 3 партиции по умолчанию

### Producer (Core Service)

**Реализация**: `core/internal/events/producer.go`

```go
type Producer struct {
    writer      *kafka.Writer
    logger      *zap.Logger
    topicPrefix string
}

func (p *Producer) Publish(ctx context.Context, topic string, payload map[string]interface{}) error {
    fullTopic := GetTopicName(p.topicPrefix, topic)
    
    // Партиционирование по tenant_id
    key := extractTenantID(payload)
    
    message := kafka.Message{
        Topic: fullTopic,
        Key:   key,
        Value: jsonPayload,
    }
    
    return p.writer.WriteMessages(ctx, message)
}
```

**Конфигурация Writer**:
- `Balancer: &kafka.LeastBytes{}` - балансировка по размеру
- `BatchSize: 100` - батчинг до 100 сообщений
- `BatchTimeout: 5s` - таймаут батча
- `Async: true` - асинхронная отправка

**Использование**:
- `TransactionService` публикует `transactions.created` и `transactions.updated`
- События пишутся через Outbox Pattern (в БД, затем worker публикует)

### Consumer (Core Service)

**Реализация**: `core/internal/events/consumer.go`

```go
type Consumer struct {
    reader            *kafka.Reader
    handler           MessageHandler
    idempotencyChecker *IdempotencyChecker
    dlqService       *DLQService
    retryConfig      RetryConfig
}
```

**Обрабатываемые топики**:
1. **`transactions.classified`** - классификация от ML сервиса
   - Handler: `TransactionsClassifiedHandler`
   - Обновляет `predicted_category_id` и `predicted_confidence` транзакции

2. **`parser.csv.parsed`** - результаты парсинга от Parser
   - Handler: `ParserCSVParsedHandler`
   - Создает транзакции из распарсенных данных

**Конфигурация Reader**:
- `GroupID: "core-service"` - consumer group
- `MinBytes: 10KB` - минимальный размер батча
- `MaxBytes: 10MB` - максимальный размер батча
- `MaxWait: 1s` - максимальное ожидание
- `CommitInterval: 1s` - интервал коммита offset

**Обработка сообщений**:
1. Парсинг `EventEnvelope` из JSON
2. Проверка идемпотентности через `processed_events`
3. Обработка через handler с retry
4. При ошибке - отправка в DLQ
5. Коммит offset после успешной обработки

**Идемпотентность**:
- Проверка `processed_events` по `event_id`
- Пропуск уже обработанных событий
- Гарантия exactly-once семантики

**Retry механизм**:
- Экспоненциальная задержка: 100ms → 1s → 5s → 10s
- Максимум 3 попытки
- После всех попыток - отправка в DLQ

### Producer (Parser Service)

**Реализация**: `parser/internal/events/producer.go`

**Публикуемые события**:
- `parser.csv.parsed` - после успешного парсинга CSV файла

**Использование**:
- Парсинг файла → создание события → запись в outbox → публикация через worker

### Outbox Pattern

**Назначение**: Гарантия доставки событий через транзакционную БД

**Реализация**:
1. Событие пишется в таблицу `outbox_events` в той же транзакции, что и бизнес-данные
2. Отдельный worker (`OutboxWorker`) периодически:
   - Читает неотправленные события из БД
   - Публикует их в Kafka
   - Помечает как отправленные

**Преимущества**:
- Exactly-once семантика
- Гарантия доставки даже при падении сервиса
- Транзакционная согласованность

**Реализация в Core**:
```go
// TransactionService.Create
event := &models.OutboxEvent{
    Topic: "transactions.created",
    EventKey: tx.TenantID.String(),  // Для партиционирования
    Payload: eventPayload,
}
_ = s.outboxRepo.Create(ctx, event)  // В той же транзакции

// OutboxWorker публикует в Kafka
```

**Реализация в Parser**:
- Аналогично Core Service
- Использует свою таблицу `parser_outbox_events`

### Event Schema

**Структура события**:
```go
type EventEnvelope struct {
    SchemaVersion string                 `json:"schema_version"`  // "1.0"
    EventID       string                 `json:"event_id"`       // UUID
    EventType     string                 `json:"event_type"`     // "transactions.created"
    Timestamp     string                 `json:"timestamp"`      // RFC3339
    TenantID      string                 `json:"tenant_id"`      // UUID для партиционирования
    Payload       map[string]interface{} `json:"payload"`        // Данные события
}
```

**Версионирование**:
- Все события используют версию `v1`
- Поддержка миграций схем через версионирование топиков

## 🛠️ Технологический стек

### Go библиотеки

- **Chi v5** - HTTP роутер (Core Service)
- **Gin v1.9** - HTTP фреймворк (Gateway, Parser)
- **segmentio/kafka-go** - Kafka клиент (Producer/Consumer)
- **pgx/v5** - PostgreSQL драйвер
- **golang-jwt/jwt/v5** - JWT токены
- **go-redis/v9** - Redis клиент
- **zap** - структурированное логирование
- **viper** - конфигурация (YAML/ENV)

### Kafka

- **Kafka 7.4** (KRaft mode) - без Zookeeper
- **segmentio/kafka-go** - Go клиент
- **3 партиции** по умолчанию
- **Auto-create topics** включен для разработки

## 📁 Структура проекта

```
services/go/
├── core/                    # Core Service
│   ├── cmd/
│   │   ├── server/          # Точка входа
│   │   └── migrate/         # Миграции БД
│   ├── internal/
│   │   ├── handlers/        # HTTP handlers
│   │   ├── services/        # Бизнес-логика
│   │   ├── repository/      # Доступ к данным
│   │   ├── events/          # Kafka интеграция
│   │   │   ├── producer.go  # Публикация событий
│   │   │   ├── consumer.go  # Потребление событий
│   │   │   ├── outbox_worker.go # Outbox worker
│   │   │   ├── message_handlers.go # Обработчики
│   │   │   ├── schemas.go   # Схемы событий
│   │   │   ├── idempotency.go # Идемпотентность
│   │   │   └── dlq.go       # Dead Letter Queue
│   │   └── models/          # Модели данных
│   └── migrations/          # SQL миграции
│
├── gateway/                 # Gateway Service
│   ├── cmd/server/
│   ├── internal/
│   │   ├── handlers/        # HTTP handlers
│   │   ├── clients/         # HTTP клиенты к сервисам
│   │   └── middleware/      # Auth, CORS, Rate limit
│   └── api/
│       └── openapi.yaml
│
└── parser/                  # Parser Service
    ├── cmd/server/
    ├── internal/
    │   ├── handlers/
    │   ├── services/        # Парсинг CSV/PDF
    │   ├── parsers/         # Парсеры банков
    │   └── events/          # Kafka Producer
    │       ├── producer.go
    │       └── outbox_worker.go
    └── migrations/
```

## 🔄 Потоки данных через Kafka

### Создание транзакции

```
Client → Gateway → Core Service
                    │
                    ├─→ PostgreSQL (транзакция + outbox_event)
                    │
                    └─→ OutboxWorker → Kafka (transactions.created.v1)
```

### Классификация транзакции

```
ML Service → Kafka (transactions.classified.v1)
                │
                └─→ Core Consumer → TransactionsClassifiedHandler
                                      │
                                      └─→ PostgreSQL (обновление predicted_category)
```

### Парсинг файла

```
Client → Gateway → Parser Service
                    │
                    ├─→ Парсинг CSV
                    │
                    ├─→ PostgreSQL (outbox_event)
                    │
                    └─→ OutboxWorker → Kafka (parser.csv.parsed.v1)
                                          │
                                          └─→ Core Consumer → ParserCSVParsedHandler
                                                                │
                                                                └─→ PostgreSQL (создание транзакций)
```

