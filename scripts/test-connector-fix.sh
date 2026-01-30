#!/bin/bash
# Test script to verify connector fix

set -e

echo "=== Testing Connector Fix ==="
echo ""

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if connector is running
echo "1. Checking connector health..."
if curl -s http://localhost:8082/health > /dev/null 2>&1; then
    echo -e "${GREEN}   ✅ Connector is running${NC}"
    HEALTH=$(curl -s http://localhost:8082/health)
    echo "   Response: $HEALTH"
else
    echo -e "${RED}   ❌ Connector is NOT running${NC}"
    echo "   → Start it with: make connector-run"
    exit 1
fi
echo ""

# Check if we have a source connection to test
echo "2. Checking for source connections in database..."

# Try to get source connections - handle Docker networking
if command -v psql &> /dev/null; then
    SOURCE_COUNT=$(psql -h localhost -U datasync -d datasync -t -c "SELECT COUNT(*) FROM source_connections;" 2>/dev/null | tr -d ' ' || echo "0")
    SOURCE_ID=$(psql -h localhost -U datasync -d datasync -t -c "SELECT id FROM source_connections LIMIT 1;" 2>/dev/null | tr -d ' ' || echo "")
    SOURCE_NAME=$(psql -h localhost -U datasync -d datasync -t -c "SELECT name FROM source_connections LIMIT 1;" 2>/dev/null | tr -d ' ' || echo "")
else
    echo -e "${YELLOW}   ⚠️  psql not found, using diagnostics endpoint${NC}"
    SOURCE_COUNT=$(curl -s http://localhost:8082/internal/connector/diagnostics | grep -o '"source_connections_count":[0-9]*' | grep -o '[0-9]*' || echo "0")
    SOURCE_ID=""
fi

# Validate SOURCE_COUNT is a number
if ! [[ "$SOURCE_COUNT" =~ ^[0-9]+$ ]]; then
    SOURCE_COUNT="0"
fi

if [ "$SOURCE_COUNT" -eq "0" ] || [ -z "$SOURCE_ID" ]; then
    echo -e "${YELLOW}   ⚠️  Could not get source connection ID${NC}"
    echo "   → Enter source connection ID manually:"
    echo "   → You can find it in the UI or database"
    echo ""
    read -p "   Source ID (UUID): " SOURCE_ID
    if [ -z "$SOURCE_ID" ]; then
        echo "   No ID provided. Exiting."
        exit 1
    fi
    SOURCE_NAME="manual"
else
    echo -e "${GREEN}   ✅ Found $SOURCE_COUNT source connection(s)${NC}"
    echo "   → Testing with: $SOURCE_NAME (ID: $SOURCE_ID)"
fi
echo ""

# Test the connector endpoint directly
echo ""
echo "3. Testing connector endpoint directly..."
RESPONSE=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X POST "http://localhost:8082/internal/connector/sources/$SOURCE_ID/test" 2>&1)
HTTP_CODE=$(echo "$RESPONSE" | grep -o 'HTTP_CODE:[0-9]*' | cut -d: -f2)
BODY=$(echo "$RESPONSE" | sed 's/HTTP_CODE:[0-9]*$//')

echo "   HTTP Status: $HTTP_CODE"
echo "   Response: $BODY"
echo ""

if [ "$HTTP_CODE" -eq "200" ]; then
    echo -e "${GREEN}   ✅ Test successful!${NC}"
    echo "$BODY" | jq . 2>/dev/null || echo "$BODY"
elif [ "$HTTP_CODE" -eq "500" ]; then
    echo -e "${RED}   ❌ Server error${NC}"
    ERROR_MSG=$(echo "$BODY" | jq -r '.error' 2>/dev/null || echo "$BODY")
    echo "   Error: $ERROR_MSG"
    
    # Check if it's the old generic error
    if echo "$ERROR_MSG" | grep -q "Failed to get source connection" && ! echo "$ERROR_MSG" | grep -q ":"; then
        echo -e "${YELLOW}   ⚠️  Still seeing generic error - connector may need rebuild${NC}"
        echo "   → Run: cd jt400-connector && mvn clean package -DskipTests"
        echo "   → Then restart connector"
    else
        echo -e "${GREEN}   ✅ Error message is specific (fix is working)${NC}"
        echo "   → This is a different issue (database connection, AS/400, etc.)"
    fi
elif [ "$HTTP_CODE" -eq "404" ]; then
    echo -e "${YELLOW}   ⚠️  Source connection not found${NC}"
    echo "   → Verify the source connection ID exists"
else
    echo -e "${RED}   ❌ Unexpected status code: $HTTP_CODE${NC}"
    echo "   Response: $BODY"
fi
echo ""

# Check connector logs suggestion
echo "4. Next steps:"
echo "   → Check connector terminal/logs for detailed error messages"
echo "   → Look for: 'PostgreSQL connection pool initialized and tested successfully'"
echo "   → If you see database errors, check DATABASE_DSN environment variable"
echo ""

echo "=== Test Complete ==="
