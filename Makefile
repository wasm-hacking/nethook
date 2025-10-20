.PHONY: build test example clean help

# Default target
help:
	@echo "nethook - Transparent net/http for WASI"
	@echo ""
	@echo "Targets:"
	@echo "  build     - Build example WASM binary"
	@echo "  test      - Run tests"
	@echo "  example   - Build and run example"
	@echo "  clean     - Clean build artifacts"
	@echo "  fmt       - Format code"
	@echo "  lint      - Run linters"

# Build example WASM binary
build:
	@echo "Building example WASM..."
	cd example && GOOS=wasip1 GOARCH=wasm go build -o example.wasm

# Run example with WasmEdge
example: build
	@echo "Running example with WasmEdge..."
	wasmedge --allow-network example/example.wasm

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	cd example && go fmt ./...

# Lint
lint:
	@echo "Running linters..."
	golangci-lint run ./...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -f example/example.wasm
	rm -f *.wasm

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	cd example && go mod download

# Tidy dependencies
tidy:
	@echo "Tidying dependencies..."
	go mod tidy
	cd example && go mod tidy
