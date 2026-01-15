#!/bin/bash

# Diagnostic script for proxy and ngrok connectivity issues

set -e

echo "DeepSeek Proxy Connectivity Diagnostic"
echo "======================================"
echo ""

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

check_command() {
    if command -v $1 &> /dev/null; then
        echo -e "${GREEN}✓${NC} $1 is installed"
        return 0
    else
        echo -e "${RED}✗${NC} $1 is NOT installed"
        return 1
    fi
}

echo "1. Checking prerequisites..."
check_command "go"
check_command "curl"
check_command "ngrok"
check_command "netstat" || check_command "ss" || check_command "lsof"

echo ""
echo "2. Checking if proxy is running on port 9000..."

# Check port 9000
if command -v "lsof" &> /dev/null; then
    if lsof -ti:9000 > /dev/null 2>&1; then
        echo -e "${GREEN}✓${NC} Port 9000 is in use"
        lsof -i:9000
    else
        echo -e "${RED}✗${NC} Port 9000 is NOT in use"
    fi
elif command -v "ss" &> /dev/null; then
    if ss -tuln | grep ":9000" > /dev/null; then
        echo -e "${GREEN}✓${NC} Port 9000 is in use"
        ss -tuln | grep ":9000"
    else
        echo -e "${RED}✗${NC} Port 9000 is NOT in use"
    fi
elif command -v "netstat" &> /dev/null; then
    if netstat -tuln | grep ":9000" > /dev/null; then
        echo -e "${GREEN}✓${NC} Port 9000 is in use"
        netstat -tuln | grep ":9000"
    else
        echo -e "${RED}✗${NC} Port 9000 is NOT in use"
    fi
fi

echo ""
echo "3. Testing proxy connectivity..."
if curl -s http://localhost:9000 > /dev/null 2>&1; then
    echo -e "${GREEN}✓${NC} Proxy is responding on http://localhost:9000"
    
    # Test the /v1 endpoint
    echo "   Testing /v1 endpoint..."
    if curl -s http://localhost:9000/v1 > /dev/null 2>&1; then
        echo -e "${GREEN}✓${NC} /v1 endpoint is accessible"
    else
        echo -e "${YELLOW}⚠${NC} /v1 endpoint may not be configured correctly"
    fi
    
    # Test with Authorization header
    echo "   Testing with API key..."
    RESPONSE=$(curl -s -H "Authorization: Bearer test-key" http://localhost:9000/v1/chat/completions 2>&1 || true)
    if echo "$RESPONSE" | grep -q "Unauthorized\|invalid\|error"; then
        echo -e "${GREEN}✓${NC} Proxy is validating API keys (got expected error)"
    else
        echo -e "${YELLOW}⚠${NC} Unexpected response from proxy"
        echo "   Response: $RESPONSE"
    fi
else
    echo -e "${RED}✗${NC} Proxy is NOT responding on http://localhost:9000"
fi

echo ""
echo "4. Checking ngrok status..."
if curl -s http://127.0.0.1:4040 > /dev/null 2>&1; then
    echo -e "${GREEN}✓${NC} Ngrok web interface is accessible"
    
    # Get ngrok tunnels
    echo "   Checking ngrok tunnels..."
    TUNNELS=$(curl -s http://127.0.0.1:4040/api/tunnels 2>/dev/null || echo "{}")
    
    if echo "$TUNNELS" | grep -q "public_url"; then
        echo -e "${GREEN}✓${NC} Ngrok has active tunnels"
        
        # Extract URL
        URL=$(echo "$TUNNELS" | grep -o '"public_url":"[^"]*"' | head -1 | cut -d'"' -f4)
        echo "   Public URL: $URL"
        
        # Test ngrok URL
        echo "   Testing ngrok URL connectivity..."
        if curl -s "$URL" > /dev/null 2>&1; then
            echo -e "${GREEN}✓${NC} Ngrok URL is accessible from outside"
            
            # Test the proxy through ngrok
            echo "   Testing proxy through ngrok..."
            if curl -s "$URL/v1" > /dev/null 2>&1; then
                echo -e "${GREEN}✓${NC} Proxy is accessible through ngrok"
            else
                echo -e "${RED}✗${NC} Proxy is NOT accessible through ngrok"
                echo "   This suggests the proxy is not forwarding requests correctly"
            fi
        else
            echo -e "${RED}✗${NC} Ngrok URL is NOT accessible"
            echo "   This could be due to:"
            echo "   - Network/firewall issues"
            echo "   - Ngrok authentication problems"
            echo "   - Ngrok service issues"
        fi
    else
        echo -e "${RED}✗${NC} Ngrok has NO active tunnels"
    fi
else
    echo -e "${RED}✗${NC} Ngrok is NOT running or web interface is not accessible"
fi

echo ""
echo "5. Checking .env configuration..."
if [ -f ".env" ]; then
    echo -e "${GREEN}✓${NC} .env file exists"
    
    # Check for API key
    if grep -q "DEEPSEEK_API_KEY\|OPENROUTER_API_KEY\|OLLAMA_API_KEY" .env; then
        echo -e "${GREEN}✓${NC} API key is configured in .env"
        grep -E "DEEPSEEK_API_KEY|OPENROUTER_API_KEY|OLLAMA_API_KEY" .env | head -1 | sed 's/=.*/=***/'
    else
        echo -e "${RED}✗${NC} No API key found in .env"
    fi
    
    # Check for ngrok token
    if grep -q "NGROK_AUTHTOKEN" .env; then
        echo -e "${GREEN}✓${NC} Ngrok authtoken is configured"
    else
        echo -e "${YELLOW}⚠${NC} Ngrok authtoken not configured (free tier will be used)"
    fi
else
    echo -e "${RED}✗${NC} .env file does NOT exist"
    echo "   Create one from .env.example"
fi

echo ""
echo "6. Cursor Configuration Check..."
echo "   In Cursor Settings → AI, make sure:"
echo "   - API URL is set to: http://localhost:9000/v1 (for local)"
echo "   - Or if using ngrok: https://YOUR-NGROK-URL.ngrok.io/v1"
echo "   - API Key matches your .env file"
echo "   - Model is set to: gpt-4o or your preferred model"

echo ""
echo "7. Common Issues and Solutions:"
echo ""
echo "   ${BLUE}Issue 1: Proxy not starting${NC}"
echo "   - Run: ./build.sh to build the proxy"
echo "   - Check .env file has correct API key"
echo "   - Check port 9000 is not already in use"
echo ""
echo "   ${BLUE}Issue 2: Ngrok not creating tunnel${NC}"
echo "   - Install ngrok: https://ngrok.com/download"
echo "   - Add ngrok to PATH"
echo "   - For better reliability, sign up for ngrok account and add NGROK_AUTHTOKEN to .env"
echo ""
echo "   ${BLUE}Issue 3: Cursor can't connect through ngrok${NC}"
echo "   - Test ngrok URL in browser: https://YOUR-NGROK-URL.ngrok.io"
echo "   - Check if proxy is running: http://localhost:9000"
echo "   - Verify Cursor API URL ends with /v1"
echo ""
echo "   ${BLUE}Issue 4: Authentication errors${NC}"
echo "   - Ensure API key in Cursor matches .env file"
echo "   - Proxy validates API keys, they must match exactly"
echo ""
echo "8. Quick Test Commands:"
echo "   # Start proxy manually"
echo "   ./build/proxy-deepseek"
echo ""
echo "   # Test proxy locally"
echo "   curl -H 'Authorization: Bearer your-api-key' http://localhost:9000/v1/chat/completions"
echo ""
echo "   # Start ngrok manually"
echo "   ngrok http 9000"
echo ""
echo "   # Test through ngrok"
echo "   curl https://YOUR-NGROK-URL.ngrok.io/v1"

echo ""
echo "Diagnostic complete!"
echo "If problems persist, check the logs in the GUI or run proxy manually to see error messages."