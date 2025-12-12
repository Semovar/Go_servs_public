FROM golang:1.22-alpine AS builder

# Install git and pdftotext (poppler-utils) for PDF text extraction
RUN apk add --no-cache git poppler-utils

WORKDIR /app

# Copy go.mod and go.sum first
COPY go.mod go.sum* ./

# Download dependencies
RUN go mod download

# Copy the rest of the source code
COPY . .

# Update go.sum and build the application
RUN go mod tidy && \
    CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o parser-service ./cmd/server

# Final stage
FROM alpine:3.19

# Install runtime dependencies (pdftotext for PDF extraction)
RUN apk update && \
    apk --no-cache add ca-certificates wget poppler-utils && \
    rm -rf /var/cache/apk/*

WORKDIR /root/

COPY --from=builder /app/parser-service .

EXPOSE 8082

CMD ["./parser-service"]

