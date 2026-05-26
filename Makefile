.PHONY: help build up down restart logs logs-bot clean rebuild

# Detect OS
UNAME_S := $(shell uname -s)
ifeq ($(UNAME_S),Linux)
    DOCKER_COMPOSE = docker compose
endif
ifeq ($(UNAME_S),Darwin)
    DOCKER_COMPOSE = docker-compose
endif

help: ## Show this help
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build all services
	@echo "Building services..."
	@$(DOCKER_COMPOSE) build

up: ## Start all services
	@echo "Starting services..."
	@$(DOCKER_COMPOSE) up -d
	@echo "Services started. Check logs with: make logs"

down: ## Stop all services
	@echo "Stopping services..."
	@$(DOCKER_COMPOSE) down

restart: ## Restart all services
	@echo "Restarting services..."
	@$(DOCKER_COMPOSE) restart

logs: ## Show logs from all services
	@$(DOCKER_COMPOSE) logs -f

logs-bot: ## Show logs from bot service
	@$(DOCKER_COMPOSE) logs -f bot

logs-postgres: ## Show logs from postgres service
	@$(DOCKER_COMPOSE) logs -f postgres

clean: ## Stop and remove all containers, networks, and volumes
	@echo "Cleaning up..."
	@$(DOCKER_COMPOSE) down -v
	@echo "Cleanup complete"

rebuild: ## Rebuild and restart all services
	@echo "Rebuilding services..."
	@$(DOCKER_COMPOSE) down
	@$(DOCKER_COMPOSE) build --no-cache
	@$(DOCKER_COMPOSE) up -d
	@echo "Services rebuilt and started"

dev: ## Run bot locally (requires local postgres or update DB_HOST)
	@echo "Running bot locally..."
	@go run cmd/bot/main.go

test: ## Run tests
	@echo "Running tests..."
	@go test -v ./...

install: ## Install dependencies
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

lint: ## Run linter
	@echo "Running linter..."
	@golangci-lint run

psql: ## Connect to postgres database
	@$(DOCKER_COMPOSE) exec postgres psql -U ${DB_USER:-bot_user} -d ${DB_NAME:-bot_db}
