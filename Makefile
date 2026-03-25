.PHONY: help build run test clean docker-up docker-down migrate-up migrate-down

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the application
	go build -o bin/changelog cmd/api/main.go

run: ## Run the application
	go run cmd/api/main.go

test: ## Run tests
	go test -v ./...

clean: ## Clean build artifacts
	rm -rf bin/

docker-up: ## Start Docker containers
	docker-compose up -d

docker-down: ## Stop Docker containers
	docker-compose down

docker-logs: ## Show Docker logs
	docker-compose logs -f

migrate-up: ## Run database migrations
	docker exec -i changelog_db psql -U changelog -d changelog < migrations/001_initial_schema.sql

migrate-down: ## Rollback database migrations
	docker exec -i changelog_db psql -U changelog -d changelog < migrations/down.sql

deps: ## Download dependencies
	go mod download
	go mod tidy

dev: docker-up ## Start development environment (database + run app)
	@echo "Waiting for database to be ready..."
	@sleep 3
	@make run
