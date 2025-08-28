.PHONY: build test clean run help

# Build the application
build:
	go build -o bin/slops ./cmd/slops

# Run the application
run:
	export SLOPS_CONFIG_PATH=./config/local.yaml && export SLOPS_LOG_LEVE=debug && go run ./cmd/slops

# Test the application
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Download dependencies
deps:
	go mod download
	go mod tidy

# Help
help:
	@echo "Available commands:"
	@echo "  build  - Build the application"
	@echo "  run    - Run the application"
	@echo "  test   - Run tests"
	@echo "  clean  - Clean build artifacts"
	@echo "  fmt    - Format code"
	@echo "  lint   - Lint code"
	@echo "  deps   - Download and tidy dependencies"
	@echo "  help   - Show this help message"