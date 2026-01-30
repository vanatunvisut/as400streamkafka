#!/bin/bash
# Diagnostic script for connector issues

set -e

echo "=== DataSync Connector Diagnostic ==="
echo ""

# Check if connector is running
echo "1. Checking if connector is running..."
if curl -s http://localhost:8082/health > /dev/null 2>&1; then
    echo "   ✅ Connector is running on port 8082"
    curl -s http://localhost:8082/health | jq . 2>/dev/null || curl -s http://localhost:8082/health
else
    echo "   ❌ Connector is NOT running on port 8082"
    echo "   → Start it with: make connector-run"
fi
echo ""

# Check PostgreSQL
echo "2. Checking PostgreSQL..."
if docker compose ps postgres 2>/dev/null | grep -q "Up"; then
    echo "   ✅ PostgreSQL is running in Docker"
elif pg_isready -h localhost -p 5432 -U datasync > /dev/null 2>&1; then
    echo "   ✅ PostgreSQL is accessible on localhost:5432"
else
    echo "   ❌ PostgreSQL is not accessible"
    echo "   → Start it with: docker compose up -d postgres"
fi
echo ""

# Check database connection
echo "3. Testing database connection..."
if psql -h localhost -U datasync -d datasync -c "SELECT 1;" > /dev/null 2>&1; then
    echo "   ✅ Can connect to database"
    
    # Check source_connections table
    COUNT=$(psql -h localhost -U datasync -d datasync -t -c "SELECT COUNT(*) FROM source_connections;" 2>/dev/null | xargs)
    echo "   → Found $COUNT source connection(s) in database"
    
    if [ "$COUNT" -gt 0 ]; then
        echo "   → Sample connections:"
        psql -h localhost -U datasync -d datasync -c "SELECT id, name, host FROM source_connections LIMIT 3;" 2>/dev/null || echo "   (Could not query)"
    fi
else
    echo "   ❌ Cannot connect to database"
    echo "   → Check credentials and connection string"
fi
echo ""

# Check connector JAR
echo "4. Checking connector build..."
if [ -f "jt400-connector/target/jt400-connector-1.0.0.jar" ]; then
    JAR_DATE=$(stat -f "%Sm" -t "%Y-%m-%d %H:%M:%S" jt400-connector/target/jt400-connector-1.0.0.jar 2>/dev/null || stat -c "%y" jt400-connector/target/jt400-connector-1.0.0.jar 2>/dev/null | cut -d' ' -f1-2)
    echo "   ✅ Connector JAR exists (built: $JAR_DATE)"
    echo "   → If you made code changes, rebuild with: cd jt400-connector && mvn clean package -DskipTests"
else
    echo "   ❌ Connector JAR not found"
    echo "   → Build it with: cd jt400-connector && mvn clean package -DskipTests"
fi
echo ""

# Check environment variables
echo "5. Checking environment variables..."
if [ -n "$DATABASE_DSN" ]; then
    echo "   ✅ DATABASE_DSN is set: $DATABASE_DSN"
    if echo "$DATABASE_DSN" | grep -q "localhost"; then
        echo "   ✅ Using localhost (correct for local dev)"
    elif echo "$DATABASE_DSN" | grep -q "postgres:"; then
        echo "   ⚠️  Using 'postgres' hostname (for Docker, not local dev)"
    fi
else
    echo "   ⚠️  DATABASE_DSN not set (will use default)"
fi

if [ -n "$ENCRYPTION_KEY" ]; then
    echo "   ✅ ENCRYPTION_KEY is set"
else
    echo "   ⚠️  ENCRYPTION_KEY not set (will use default)"
fi
echo ""

# Check API server
echo "6. Checking API server..."
if curl -s http://localhost:8080/health > /dev/null 2>&1; then
    echo "   ✅ API server is running on port 8080"
else
    echo "   ❌ API server is NOT running on port 8080"
    echo "   → Start it with: make run-api"
fi
echo ""

echo "=== Diagnostic Complete ==="
echo ""
echo "Next steps:"
echo "1. If connector is not running: make connector-run"
echo "2. If connector needs rebuild: cd jt400-connector && mvn clean package -DskipTests"
echo "3. Check connector logs for detailed error messages"
echo "4. Test directly: curl -X POST http://localhost:8082/internal/connector/sources/<ID>/test"
