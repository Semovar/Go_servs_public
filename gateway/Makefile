.PHONY: build run test clean docker-build docker-run

build:
	go build -o bin/gateway ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

clean:
	rm -rf bin/

docker-build:
	docker build -t budget-saas-gateway:latest .

docker-run:
	docker run -p 8080:8080 \
		-e GATEWAY_SERVER_ADDRESS=:8080 \
		-e GATEWAY_CORE_BASE_URL=http://core:8081 \
		-e GATEWAY_PARSER_BASE_URL=http://parser:8082 \
		budget-saas-gateway:latest

