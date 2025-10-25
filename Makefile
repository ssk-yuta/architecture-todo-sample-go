.PHONY: build run-layered run-clean run-hexagonal run-ddd run-all test clean deps help

# Default target
help:
	@echo "Available targets:"
	@echo "  build         - Build all architectures"
	@echo "  run-layered   - Run Layered Architecture (port 8080)"
	@echo "  run-clean     - Run Clean Architecture (port 8081)"
	@echo "  run-hexagonal - Run Hexagonal Architecture (port 8082)"
	@echo "  run-ddd       - Run DDD Architecture (port 8083)"
	@echo "  run-all       - Run all architectures concurrently"
	@echo "  test          - Run tests for all architectures"
	@echo "  deps          - Download dependencies for all architectures"
	@echo "  clean         - Clean build artifacts"

# Build all architectures
build:
	@echo "Building all architectures..."
	@mkdir -p bin
	cd layered && go build -o ../bin/layered
	cd clean && go build -o ../bin/clean
	cd hexagonal && go build -o ../bin/hexagonal
	cd ddd && go build -o ../bin/ddd
	@echo "Build complete!"

# Run individual architectures
run-layered:
	@echo "Starting Layered Architecture on port 8080..."
	cd layered && PORT=8080 go run main.go

run-clean:
	@echo "Starting Clean Architecture on port 8081..."
	cd clean && PORT=8081 go run main.go

run-hexagonal:
	@echo "Starting Hexagonal Architecture on port 8082..."
	cd hexagonal && PORT=8082 go run main.go

run-ddd:
	@echo "Starting DDD Architecture on port 8083..."
	cd ddd && PORT=8083 go run main.go

# Run all architectures concurrently
run-all:
	@echo "Starting all architectures..."
	@echo "Layered: http://localhost:8080"
	@echo "Clean: http://localhost:8081"
	@echo "Hexagonal: http://localhost:8082"
	@echo "DDD: http://localhost:8083"
	@echo "Press Ctrl+C to stop all services"
	@trap 'kill 0' INT; \
	cd layered && PORT=8080 go run main.go & \
	cd clean && PORT=8081 go run main.go & \
	cd hexagonal && PORT=8082 go run main.go & \
	cd ddd && PORT=8083 go run main.go & \
	wait

# Run tests for all architectures
test:
	@echo "Running tests for all architectures..."
	@echo "\n=== Layered Architecture Tests ==="
	cd layered && go test ./... -v
	@echo "\n=== Clean Architecture Tests ==="
	cd clean && go test ./... -v
	@echo "\n=== Hexagonal Architecture Tests ==="
	cd hexagonal && go test ./... -v
	@echo "\n=== DDD Architecture Tests ==="
	cd ddd && go test ./... -v
	@echo "\n=== All tests passed! ==="

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	cd layered && go mod download
	cd clean && go mod download
	cd hexagonal && go mod download
	cd ddd && go mod download
	@echo "Dependencies downloaded!"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	cd layered && go clean
	cd clean && go clean
	cd hexagonal && go clean
	cd ddd && go clean
	@echo "Clean complete!"
