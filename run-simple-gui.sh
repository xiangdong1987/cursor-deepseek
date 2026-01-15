#!/bin/bash

# Simple GUI Runner - Fixed version without hanging issues

set -e

echo "DeepSeek Proxy GUI - Fixed Version"
echo "==================================="
echo ""

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check prerequisites
echo "1. Checking prerequisites..."
if ! command -v go &> /dev/null; then
    echo -e "${RED}Error: Go is not installed${NC}"
    exit 1
fi
echo -e "${GREEN}✓${NC} Go is installed"

# Check if proxy binaries are built
echo ""
echo "2. Checking proxy binaries..."
if [ ! -f "build/proxy-deepseek" ] && [ ! -f "build/proxy-openrouter" ] && [ ! -f "build/proxy-ollama" ]; then
    echo -e "${YELLOW}⚠${NC} No proxy binaries found in build directory"
    echo "   Building proxy binaries..."
    ./build.sh
fi

if [ -f "build/proxy-deepseek" ] || [ -f "build/proxy-openrouter" ] || [ -f "build/proxy-ollama" ]; then
    echo -e "${GREEN}✓${NC} Proxy binaries found"
else
    echo -e "${RED}✗${NC} Failed to build proxy binaries"
    exit 1
fi

# Check .env file
echo ""
echo "3. Checking configuration..."
if [ ! -f ".env" ]; then
    if [ -f ".env.example" ]; then
        echo -e "${YELLOW}⚠${NC} .env file not found, copying from .env.example"
        cp .env.example .env
        echo "   Please edit .env file to add your API key"
    else
        echo -e "${RED}✗${NC} No .env file found"
        exit 1
    fi
else
    echo -e "${GREEN}✓${NC} .env file found"
fi

# Build GUI
echo ""
echo "4. Building GUI..."
cd gui
go build -o ../build/proxy-manager-simple .
cd ..

if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓${NC} GUI built successfully"
else
    echo -e "${RED}✗${NC} Failed to build GUI"
    exit 1
fi

echo ""
echo "5. Starting GUI..."
echo "==================================="
echo ""
echo "IMPORTANT: This version fixes the hanging issues by:"
echo "• Using non-blocking process output"
echo "• Better process management"
echo "• Fixed button colors for better visibility"
echo ""
echo "Features:"
echo "• One-click proxy start/stop"
echo "• One-click ngrok start/stop"
echo "• Real-time logs (non-blocking)"
echo "• Multiple proxy types"
echo "• Modern dark theme"
echo ""
echo "Usage:"
echo "1. Select proxy type (DeepSeek/OpenRouter/Ollama)"
echo "2. Click 'Start Proxy'"
echo "3. Click 'Start Ngrok' (optional, for public access)"
echo "4. Use the displayed URL in Cursor"
echo ""
echo "Note: If you still experience issues, try:"
echo "• Running proxy manually: ./build/proxy-deepseek"
echo "• Running ngrok manually: ngrok http 9000"
echo "• Using local connection in Cursor: http://localhost:9000/v1"
echo ""

# Run the GUI
./build/proxy-manager-simple