# Makefile for License Management System

.PHONY: build run test clean docker-build docker-run init-admin help

# Default target
.DEFAULT_GOAL := help

# Variables
BINARY_NAME=license-management-system
DOCKER_IMAGE=license-management-api
DOCKER_TAG=latest

# Build the application
build:
	@echo "Building $(BINARY_NAME)..."
	go build -o $(BINARY_NAME) main.go

# Run the application
run:
	@echo "Running $(BINARY_NAME)..."
	go run main.go

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -cover ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	go clean
	rm -f $(BINARY_NAME)
	rm -f *.db

# Initialize admin user
init-admin:
	@echo "Initializing admin user..."
	go run scripts/init_admin.go

# Docker build
docker-build:
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

# Docker run
docker-run:
	@echo "Running Docker container..."
	docker run -p 8080:8080 $(DOCKER_IMAGE):$(DOCKER_TAG)

# Docker Compose up
docker-up:
	@echo "Starting services with Docker Compose..."
	docker-compose up --build

# Docker Compose down
docker-down:
	@echo "Stopping services with Docker Compose..."
	docker-compose down

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Lint code
lint:
	@echo "Linting code..."
	golangci-lint run

# Generate OpenAPI documentation
docs:
	@echo "OpenAPI specification is available at openapi.yaml"
	@echo "You can view it using:"
	@echo "  - Swagger UI: https://editor.swagger.io/"
	@echo "  - Postman: Import openapi.yaml"
	@echo "  - Insomnia: Import openapi.yaml"

# Development setup
dev-setup: deps init-admin
	@echo "Development setup complete!"
	@echo "Run 'make run' to start the server"
	@echo "Run 'make init-admin' to create admin user"

# Production build
prod-build:
	@echo "Building for production..."
	CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o $(BINARY_NAME) main.go

# Help
help:
	@echo "Available commands:"
	@echo "  build          Build the application"
	@echo "  run            Run the application"
	@echo "  test           Run tests"
	@echo "  test-coverage  Run tests with coverage"
	@echo "  clean          Clean build artifacts"
	@echo "  init-admin     Initialize admin user"
	@echo "  docker-build   Build Docker image"
	@echo "  docker-run     Run Docker container"
	@echo "  docker-up      Start with Docker Compose"
	@echo "  docker-down    Stop Docker Compose services"
	@echo "  deps           Install dependencies"
	@echo "  fmt            Format code"
	@echo "  lint           Lint code"
	@echo "  docs           Show documentation info"
	@echo "  dev-setup      Complete development setup"
	@echo "  prod-build     Build for production"
	@echo "  help           Show this help message"
