#!/bin/bash
# Start JT400 Connector for local development

set -e

# Get the directory of this script
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Check if Java is installed
if ! command -v java &> /dev/null; then
    echo "Error: Java is not installed. Please install Java 17 or later."
    exit 1
fi

# Check if Maven is installed (optional - only needed for auto-build)
# Maven check removed - user should build manually if needed

# Set environment variables
export DATABASE_DSN="jdbc:postgresql://localhost:5432/datasync?user=datasync&password=datasync"
export ENCRYPTION_KEY="${ENCRYPTION_KEY:-0123456789abcdef0123456789abcdef}"
export CONNECTOR_PORT="${CONNECTOR_PORT:-8082}"

# Check if PostgreSQL is running
if ! pg_isready -h localhost -p 5432 -U datasync &> /dev/null; then
    echo "Warning: PostgreSQL might not be running on localhost:5432"
    echo "Make sure PostgreSQL is running and accessible."
fi

echo "Starting JT400 Connector..."
echo "DATABASE_DSN: $DATABASE_DSN"
echo "CONNECTOR_PORT: $CONNECTOR_PORT"
echo ""

cd "$PROJECT_ROOT/jt400-connector"

# Check if JAR exists
if [ ! -f "target/jt400-connector-1.0.0.jar" ]; then
    echo "Error: Connector JAR not found: target/jt400-connector-1.0.0.jar"
    echo "Please build the connector first:"
    echo "  cd jt400-connector"
    echo "  docker run -it --rm -v \"\$PWD\":/usr/src/mymaven -w /usr/src/mymaven maven:3.8-openjdk-17 mvn clean package -DskipTests"
    exit 1
fi

# Run the connector
java -jar target/jt400-connector-1.0.0.jar
