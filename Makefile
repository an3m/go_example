# Task Management System Makefile

# Variables
BINARY_NAME=task-management-system
FRONTEND_DIR=frontend
BACKEND_DIR=.
DOCKER_COMPOSE_FILE=docker-compose.yml

# Go variables
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Build the application
.PHONY: build
build:
	$(GOBUILD) -o $(BINARY_NAME) -v ./cmd/server

# Run the application
.PHONY: run
run:
	$(GOCMD) run ./cmd/server

# Run tests
.PHONY: test
test:
	$(GOTEST) -v ./...

# Run tests with coverage
.PHONY: test-coverage
test-coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
.PHONY: clean
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html

# Download dependencies
.PHONY: deps
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Format code
.PHONY: fmt
fmt:
	$(GOCMD) fmt ./...

# Lint code
.PHONY: lint
lint:
	golangci-lint run

# Install dependencies for development
.PHONY: install-tools
install-tools:
	$(GOGET) -u github.com/golangci/golangci-lint/cmd/golangci-lint

# Frontend commands
.PHONY: frontend-install
frontend-install:
	cd $(FRONTEND_DIR) && npm install

.PHONY: frontend-build
frontend-build:
	cd $(FRONTEND_DIR) && npm run build

.PHONY: frontend-start
frontend-start:
	cd $(FRONTEND_DIR) && npm start

.PHONY: frontend-test
frontend-test:
	cd $(FRONTEND_DIR) && npm test

# Database commands
.PHONY: db-migrate
db-migrate:
	$(GOCMD) run ./cmd/server --migrate

# Docker commands
.PHONY: docker-build
docker-build:
	docker build -t $(BINARY_NAME) .

.PHONY: docker-run
docker-run:
	docker run -p 8080:8080 $(BINARY_NAME)

.PHONY: docker-compose-up
docker-compose-up:
	docker-compose -f $(DOCKER_COMPOSE_FILE) up -d

.PHONY: docker-compose-down
docker-compose-down:
	docker-compose -f $(DOCKER_COMPOSE_FILE) down

.PHONY: docker-compose-logs
docker-compose-logs:
	docker-compose -f $(DOCKER_COMPOSE_FILE) logs -f

# Development setup
.PHONY: dev-setup
dev-setup: deps frontend-install
	@echo "Development environment setup complete!"
	@echo "Run 'make run' to start the backend server"
	@echo "Run 'make frontend-start' to start the frontend development server"

# Full application build
.PHONY: build-all
build-all: build frontend-build

# Run all tests
.PHONY: test-all
test-all: test frontend-test

# Clean everything
.PHONY: clean-all
clean-all: clean
	cd $(FRONTEND_DIR) && rm -rf node_modules build

# Help
.PHONY: help
help:
	@echo "Available commands:"
	@echo "  build          - Build the Go application"
	@echo "  run            - Run the Go application"
	@echo "  test           - Run Go tests"
	@echo "  test-coverage  - Run Go tests with coverage"
	@echo "  clean          - Clean build artifacts"
	@echo "  deps           - Download Go dependencies"
	@echo "  fmt            - Format Go code"
	@echo "  lint           - Lint Go code"
	@echo "  frontend-install  - Install frontend dependencies"
	@echo "  frontend-build    - Build frontend application"
	@echo "  frontend-start    - Start frontend development server"
	@echo "  frontend-test     - Run frontend tests"
	@echo "  docker-build      - Build Docker image"
	@echo "  docker-run        - Run Docker container"
	@echo "  docker-compose-up - Start services with docker-compose"
	@echo "  docker-compose-down - Stop services with docker-compose"
	@echo "  dev-setup         - Setup development environment"
	@echo "  build-all         - Build both backend and frontend"
	@echo "  test-all          - Run all tests"
	@echo "  clean-all         - Clean everything"




