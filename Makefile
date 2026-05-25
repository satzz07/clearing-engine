.PHONY: help build run test clean migrate-up migrate-down docker-build docker-up docker-down

help: ## Display this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
	@echo "Building clearing-engine..."
	@go build -o bin/clearing-engine cmd/server/main.go

run: ## Run the application
	@echo "Running clearing-engine..."
	@go run cmd/server/main.go

test: ## Run tests with Ginkgo
	@echo "Running tests..."
	@ginkgo -r -v --race --cover --coverprofile=coverage.out

test-unit: ## Run unit tests only
	@echo "Running unit tests..."
	@ginkgo -r -v --race internal/models internal/engine

test-integration: ## Run integration tests
	@echo "Running integration tests..."
	@ginkgo -r -v --race internal/api/handler

test-coverage: test ## Run tests with coverage report
	@go tool cover -html=coverage.out

test-watch: ## Run tests in watch mode
	@ginkgo watch -r -v

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

migrate-up: ## Run database migrations up
	@echo "Running migrations up..."
	@migrate -path migrations -database "postgresql://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)" up

migrate-down: ## Run database migrations down
	@echo "Running migrations down..."
	@migrate -path migrations -database "postgresql://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)" down

migrate-create: ## Create a new migration file (usage: make migrate-create NAME=migration_name)
	@migrate create -ext sql -dir migrations -seq $(NAME)

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t clearing-engine:latest -f deploy/Dockerfile .

docker-up: ## Start services with docker-compose
	@echo "Starting services..."
	@docker-compose -f deploy/docker-compose.yml up -d

docker-down: ## Stop services with docker-compose
	@echo "Stopping services..."
	@docker-compose -f deploy/docker-compose.yml down

docker-logs: ## View docker-compose logs
	@docker-compose -f deploy/docker-compose.yml logs -f

lint: ## Run linter
	@echo "Running linter..."
	@golangci-lint run ./...

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...

vet: ## Run go vet
	@echo "Running go vet..."
	@go vet ./...

install-tools: ## Install development tools
	@echo "Installing tools..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
