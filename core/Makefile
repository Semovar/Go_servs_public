.PHONY: run test lint migrate-up migrate-down migrate-version docker-build docker-run

# Запуск сервиса
run:
	go run ./cmd/server

# Запуск тестов
test:
	go test ./... -v

# Unit тесты
test-unit:
	go test ./internal/services/... -v
	go test ./internal/repository/... -v

# Интеграционные тесты
test-integration:
	go test ./tests/integration/... -v

# Линтинг
lint:
	golangci-lint run

# Миграции
migrate-up:
	go run ./cmd/migrate -command up -path ./migrations

migrate-down:
	go run ./cmd/migrate -command down -path ./migrations

migrate-version:
	go run ./cmd/migrate -command version -path ./migrations

# Docker
docker-build:
	docker build -t core-service .

docker-run:
	docker run -p 8081:8081 core-service
