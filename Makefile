.PHONY: help build build-cli run run-cli docker-build docker-compose-up test clean

help:
	@echo "API Gateway Dashboard"
	@echo ""
	@echo "Available targets:"
	@echo "  make build          - Build the API server"
	@echo "  make build-cli      - Build the CLI tool"
	@echo "  make run            - Run the API server"
	@echo "  make run-cli        - Run the CLI tool (interactive)"
	@echo "  make docker-build   - Build Docker image"
	@echo "  make docker-up      - Start with docker-compose"
	@echo "  make docker-down    - Stop docker-compose"
	@echo "  make test           - Run tests"
	@echo "  make clean          - Clean build artifacts"

build:
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o bin/api-gateway-server cmd/server/main.go

build-cli:
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o bin/api-gateway-cli cmd/cli/main.go

run: build
	./bin/api-gateway-server

run-cli: build-cli
	./bin/api-gateway-cli interactive

docker-build:
	docker build -t api-gateway:latest .

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

test:
	go test ./...

clean:
	rm -rf bin/ dist/

.PHONY: web-install web-build web-dev

web-install:
	cd web && npm install

web-build:
	cd web && npm run build

web-dev:
	cd web && npm start
