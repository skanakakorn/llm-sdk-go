.PHONY: all build test clean tidy examples

# Build all packages
all: build examples

# Build SDK
build:
	go build ./...

# Run all tests
test:
	go test ./... -v

# Run tests with coverage
test-cover:
	go test ./... -cover -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

# Clean up binaries and build artifacts
clean:
	rm -f examples/simple_example/simple_example
	rm -f examples/chat/chat
	rm -f coverage.out coverage.html
	rm -f *.test *.out

# Tidy dependencies
tidy:
	go mod tidy
	cd examples/simple_example && go mod tidy
	cd examples/chat && go mod tidy

# Build examples
examples:
	cd examples/simple_example && go build -o simple_example .
	cd examples/chat && go build -o chat .

# Format code
fmt:
	go fmt ./...

# Run linter (requires golangci-lint)
lint:
	golangci-lint run ./...

# Show help
help:
	@echo "Available targets:"
	@echo "  all        - Build SDK and examples"
	@echo "  build      - Build SDK packages"
	@echo "  test       - Run all tests"
	@echo "  test-cover - Run tests with coverage report"
	@echo "  clean      - Remove binaries and build artifacts"
	@echo "  tidy       - Tidy go.mod dependencies"
	@echo "  examples   - Build example applications"
	@echo "  fmt        - Format Go code"
	@echo "  lint       - Run linter"
	@echo "  help       - Show this help"

