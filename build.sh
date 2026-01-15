#!/bin/bash

# Build script for Cursor DeepSeek Proxy
# Builds all proxy variants and the GUI manager

set -e

echo "========================================"
echo "  Cursor DeepSeek Proxy Builder"
echo "========================================"
echo ""

# Get script directory
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$SCRIPT_DIR"

# Build directory
BUILD_DIR="build"
mkdir -p $BUILD_DIR

# Clean old builds
echo "Cleaning old builds..."
rm -f $BUILD_DIR/proxy-* 2>/dev/null || true

# Build all proxy variants
echo ""
echo "Building proxy servers..."

cd proxy
go mod tidy 2>/dev/null || true

echo "  [1/3] DeepSeek proxy..."
go build -tags deepseek -o ../$BUILD_DIR/proxy-deepseek .

echo "  [2/3] OpenRouter proxy..."
go build -tags openrouter -o ../$BUILD_DIR/proxy-openrouter .

echo "  [3/3] Ollama proxy..."
go build -tags ollama -o ../$BUILD_DIR/proxy-ollama .

cd ..

# Build GUI
echo ""
echo "Building GUI manager..."
cd gui
go mod tidy 2>/dev/null || true
go build -o ../$BUILD_DIR/proxy-manager .
cd ..

echo ""
echo "========================================"
echo "  Build Complete!"
echo "========================================"
echo ""
echo "Output directory: ./$BUILD_DIR/"
ls -lh $BUILD_DIR/

echo ""
echo "Usage:"
echo "  ./$BUILD_DIR/proxy-manager     - Launch GUI Manager (recommended)"
echo "  ./$BUILD_DIR/proxy-deepseek    - Run DeepSeek proxy directly"
echo "  ./$BUILD_DIR/proxy-openrouter  - Run OpenRouter proxy directly"
echo "  ./$BUILD_DIR/proxy-ollama      - Run Ollama proxy directly"
echo ""
echo "Note: Make sure to set up your .env file with API keys before running."
