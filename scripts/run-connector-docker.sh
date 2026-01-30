#!/bin/bash
# Run JT400 Connector using Docker (for Java 17 compatibility)

set -e

# Get the directory of this script
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Check if JAR exists
JAR_PATH="$PROJECT_ROOT/jt400-connector/target/jt400-connector-1.0.0.jar"
if [ ! -f "$JAR_PATH" ]; then
    echo "Error: Connector JAR not found at $JAR_PATH"
    echo "Please build the connector first."
    exit 1
fi

# Set default environment variables
DATABASE_HOST="${DATABASE_HOST:-host.docker.internal}"
DATABASE_PORT="${DATABASE_PORT:-5432}"
DATABASE_NAME="${DATABASE_NAME:-datasync}"
DATABASE_USER="${DATABASE_USER:-datasync}"
DATABASE_PASSWORD="${DATABASE_PASSWORD:-datasync}"
ENCRYPTION_KEY="${ENCRYPTION_KEY:-0123456789abcdef0123456789abcdef}"
CONNECTOR_PORT="${CONNECTOR_PORT:-8082}"

# Build JDBC URL for Docker (use host.docker.internal to reach localhost from Docker)
DATABASE_DSN="jdbc:postgresql://${DATABASE_HOST}:${DATABASE_PORT}/${DATABASE_NAME}?user=${DATABASE_USER}&password=${DATABASE_PASSWORD}"

echo "Starting JT400 Connector in Docker..."
echo "DATABASE_DSN: jdbc:postgresql://${DATABASE_HOST}:${DATABASE_PORT}/${DATABASE_NAME}"
echo "CONNECTOR_PORT: $CONNECTOR_PORT"
echo ""

# Run connector in Docker with Java 17
docker run -it --rm \
    --name jt400-connector \
    -p ${CONNECTOR_PORT}:${CONNECTOR_PORT} \
    -e DATABASE_DSN="$DATABASE_DSN" \
    -e ENCRYPTION_KEY="$ENCRYPTION_KEY" \
    -e CONNECTOR_PORT="$CONNECTOR_PORT" \
    -v "$PROJECT_ROOT/jt400-connector/target:/app" \
    --add-host=host.docker.internal:host-gateway \
    openjdk:17.0.1-jdk-slim \
    java -jar /app/jt400-connector-1.0.0.jar
