FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum first
COPY go.mod go.sum* ./

# Download dependencies
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the application
# Use -mod=mod to allow go.sum updates during build
RUN CGO_ENABLED=0 GOOS=linux go build -mod=mod -a -installsuffix cgo -o core-service ./cmd/server

# Используем конкретную версию Alpine для стабильности
FROM alpine:3.19

# Обновляем индекс пакетов и устанавливаем ca-certificates и wget для healthcheck
# Добавляем retry логику для надежности при проблемах с сетью
# Объединяем команды, чтобы убедиться, что update успешен перед установкой пакетов
RUN for i in 1 2 3; do \
        apk update && apk add --no-cache ca-certificates wget && break || sleep 5; \
    done && \
    rm -rf /var/cache/apk/* /tmp/*

WORKDIR /app

COPY --from=builder /app/core-service .
COPY --from=builder /app/migrations ./migrations

# Создаем директорию для конфигурации
RUN mkdir -p /app/config

EXPOSE 8081

CMD ["./core-service"]

