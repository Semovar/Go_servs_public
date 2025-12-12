FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go.mod first (go.sum will be created by go mod download if it doesn't exist)
COPY go.mod ./

# Download dependencies (this will create go.sum automatically if it doesn't exist)
RUN go mod download

# Copy source code
COPY . .

# Build (openapi.yaml должен быть в internal/server/ для //go:embed)
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o gateway ./cmd/server

# Используем конкретную версию Alpine для стабильности
FROM alpine:3.19

# Обновляем индекс пакетов и устанавливаем ca-certificates и wget для healthcheck
# Объединяем команды для уменьшения слоев и очищаем кэш apk
RUN apk update && \
    apk --no-cache add ca-certificates wget && \
    rm -rf /var/cache/apk/*

WORKDIR /app

COPY --from=builder /app/gateway .
COPY --from=builder /app/api ./api

# Создаем директорию для config (ключи будут смонтированы через volume)
RUN mkdir -p /app/config

EXPOSE 8080

CMD ["./gateway"]

