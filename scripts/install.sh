#!/bin/bash
# Installation script for ProcMan

set -e

echo "🚀 Installing ProcMan..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21 or higher."
    exit 1
fi

echo "✅ Go found: $(go version)"

# Install dependencies
echo "📦 Installing dependencies..."
go mod tidy

# Build the project
echo "🔨 Building ProcMan..."
go build -o procman cmd/server/main.go

echo "✅ Build complete!"

# Create directories
mkdir -p logs
mkdir -p web/static

# Set permissions
chmod +x procman

echo ""
echo "✨ Installation complete!"
echo ""
echo "To start ProcMan:"
echo "  ./procman"
echo ""
echo "Then visit: http://localhost:8080"
echo "Default credentials: admin / admin"
echo ""
