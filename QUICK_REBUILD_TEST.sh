#!/bin/bash
# Quick rebuild and test script for connector fix

set -e

echo "=== Rebuilding and Testing Connector Fix ==="
echo ""

cd "$(dirname "$0")/.."

# Step 1: Rebuild
echo "Step 1: Rebuilding connector..."
cd jt400-connector

if command -v mvn &> /dev/null; then
    echo "Using Maven..."
    mvn clean package -DskipTests
elif command -v docker &> /dev/null; then
    echo "Using Docker Maven..."
    docker run -it --rm \
        -v "$PWD":/usr/src/mymaven \
        -w /usr/src/mymaven \
        maven:3.8-openjdk-17 \
        mvn clean package -DskipTests
else
    echo "ERROR: Neither Maven nor Docker found!"
    echo "Please install Maven or Docker to build the connector."
    exit 1
fi

if [ ! -f "target/jt400-connector-1.0.0.jar" ]; then
    echo "ERROR: Build failed - JAR not found"
    exit 1
fi

echo "✅ Build successful!"
echo ""

# Step 2: Check prerequisites
echo "Step 2: Checking prerequisites..."

# Check PostgreSQL
if docker compose ps postgres 2>/dev/null | grep -q "Up"; then
    echo "✅ PostgreSQL is running"
elif pg_isready -h localhost -p 5432 -U datasync &> /dev/null; then
    echo "✅ PostgreSQL is accessible"
else
    echo "⚠️  PostgreSQL may not be running"
    echo "   Start with: docker compose up -d postgres"
fi

# Step 3: Start connector
echo ""
echo "Step 3: Starting connector..."
echo "   Set environment variables:"
echo "   export DATABASE_DSN=\"jdbc:postgresql://localhost:5432/datasync?user=datasync&password=datasync\""
echo "   export ENCRYPTION_KEY=\"0123456789abcdef0123456789abcdef\""
echo ""
echo "   Then run:"
echo "   java -jar target/jt400-connector-1.0.0.jar"
echo ""
echo "   Look for: 'PostgreSQL connection pool initialized and tested successfully'"
echo ""

# Step 4: Test instructions
echo "Step 4: Testing..."
echo "   In another terminal, run:"
echo "   ./scripts/test-connector-fix.sh"
echo ""
echo "   OR test manually:"
echo "   curl http://localhost:8082/health"
echo ""

echo "=== Rebuild Complete ==="
echo "Now start the connector and test it!"
