#!/bin/bash

# Quick start script for Go Architecture Patterns

set -e

echo "================================================"
echo "  Go Architecture Patterns - Quick Start"
echo "================================================"
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Error: Go is not installed"
    echo "   Please install Go 1.21 or higher from https://golang.org/dl/"
    exit 1
fi

# Check Go version
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
echo "✓ Go version: $GO_VERSION"
echo ""

# Download dependencies
echo "📦 Downloading dependencies..."
make deps
echo ""

# Run tests
echo "🧪 Running tests..."
make test
echo ""

# Ask user which mode to run
echo "Choose how to start the services:"
echo "  1) Run all architectures concurrently (recommended)"
echo "  2) Run Layered Architecture only (port 8080)"
echo "  3) Run Clean Architecture only (port 8081)"
echo "  4) Run Hexagonal Architecture only (port 8082)"
echo "  5) Run DDD Architecture only (port 8083)"
echo ""
read -p "Enter your choice (1-5): " choice

case $choice in
    1)
        echo ""
        echo "🚀 Starting all architectures..."
        echo ""
        echo "Services will be available at:"
        echo "  • Layered:    http://localhost:8080"
        echo "  • Clean:      http://localhost:8081"
        echo "  • Hexagonal:  http://localhost:8082"
        echo "  • DDD:        http://localhost:8083"
        echo ""
        echo "Press Ctrl+C to stop all services"
        echo ""
        sleep 2
        make run-all
        ;;
    2)
        echo ""
        echo "🚀 Starting Layered Architecture..."
        echo "   URL: http://localhost:8080"
        echo ""
        make run-layered
        ;;
    3)
        echo ""
        echo "🚀 Starting Clean Architecture..."
        echo "   URL: http://localhost:8081"
        echo ""
        make run-clean
        ;;
    4)
        echo ""
        echo "🚀 Starting Hexagonal Architecture..."
        echo "   URL: http://localhost:8082"
        echo ""
        make run-hexagonal
        ;;
    5)
        echo ""
        echo "🚀 Starting DDD Architecture..."
        echo "   URL: http://localhost:8083"
        echo ""
        make run-ddd
        ;;
    *)
        echo "❌ Invalid choice"
        exit 1
        ;;
esac
