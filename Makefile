.PHONY: help build run test clean docker-build docker-run deps fmt lint

help:
	@echo "Available commands:"
	@echo "  make build         - Build the binary"
	@echo "  make run           - Run the server"
	@echo "  make test          - Run tests"
	@echo "  make test-verbose  - Run tests with verbose output"
	@echo "  make clean         - Clean build artifacts"
	@echo "  make deps          - Download dependencies"
	@echo "  make fmt           - Format code"
	@echo "  make lint          - Run linter"
	@echo "  make docker-build  - Build Docker image"
	@echo "  make docker-run    - Run Docker container"
	@echo "  make install-tools - Install required tools"

build:
	@echo "Building issue-labeler..."
	go build -o issue-labeler

run: build
	@echo "Starting server..."
	./issue-labeler

test:
	@echo "Running tests..."
	go test -v ./...

test-verbose:
	@echo "Running tests with coverage..."
	go test -v -cover ./...

clean:
	@echo "Cleaning up..."
	rm -f issue-labeler
	go clean

deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

fmt:
	@echo "Formatting code..."
	go fmt ./...

lint:
	@echo "Running linter..."
	golangci-lint run ./...

docker-build:
	@echo "Building Docker image..."
	docker build -t issue-labeler:latest .

docker-run:
	@echo "Running Docker container..."
	docker run -p 8080:8080 \
		--env-file .env \
		issue-labeler:latest

install-tools:
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/google/go-github/v57@latest
	go install golang.org/x/oauth2@latest

dev:
	@echo "Running in development mode with live reload..."
	which air > /dev/null || go install github.com/cosmtrek/air@latest
	air

init-env:
	@echo "Initializing .env file..."
	cp .env.example .env
	@echo "Please edit .env with your GitHub credentials"
