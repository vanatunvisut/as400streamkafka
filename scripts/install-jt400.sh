#!/bin/bash
# Script to install JT400 JAR to local Maven repository

set -e

if [ $# -eq 0 ]; then
    echo "Usage: $0 <path-to-jt400.jar>"
    echo ""
    echo "Example:"
    echo "  $0 ~/Downloads/jt400.jar"
    echo "  $0 ./jt400.jar"
    exit 1
fi

JAR_FILE="$1"

if [ ! -f "$JAR_FILE" ]; then
    echo "ERROR: JAR file not found: $JAR_FILE"
    exit 1
fi

# Get absolute path
JAR_FILE=$(cd "$(dirname "$JAR_FILE")" && pwd)/$(basename "$JAR_FILE")

echo "Installing JT400 JAR to local Maven repository..."
echo "File: $JAR_FILE"
echo ""

# Check if Maven is available
if command -v mvn &> /dev/null; then
    echo "Using Maven..."
    mvn install:install-file \
      -Dfile="$JAR_FILE" \
      -DgroupId=net.sf.jt400 \
      -DartifactId=jt400 \
      -Dversion=21.0.5 \
      -Dpackaging=jar
elif command -v docker &> /dev/null; then
    echo "Maven not found. Using Docker Maven..."
    # Get the directory containing the JAR
    JAR_DIR=$(dirname "$JAR_FILE")
    JAR_NAME=$(basename "$JAR_FILE")
    
    docker run -it --rm \
      -v "$HOME/.m2:/root/.m2" \
      -v "$JAR_DIR:/tmp/jar" \
      -w /tmp/jar \
      maven:3.8-openjdk-17 \
      mvn install:install-file \
        -Dfile="/tmp/jar/$JAR_NAME" \
        -DgroupId=net.sf.jt400 \
        -DartifactId=jt400 \
        -Dversion=21.0.5 \
        -Dpackaging=jar
else
    echo "ERROR: Neither Maven nor Docker found!"
    echo ""
    echo "Please install Maven:"
    echo "  brew install maven"
    echo ""
    echo "OR install Docker and try again."
    echo ""
    echo "Alternatively, you can manually install the JAR:"
    echo "  mkdir -p ~/.m2/repository/net/sf/jt400/jt400/21.0.5/"
    echo "  cp \"$JAR_FILE\" ~/.m2/repository/net/sf/jt400/jt400/21.0.5/jt400-21.0.5.jar"
    exit 1
fi

echo ""
echo "✅ JT400 JAR installed successfully!"
echo ""
echo "You can now build the connector:"
echo "  cd jt400-connector"
if command -v mvn &> /dev/null; then
    echo "  mvn clean package -DskipTests"
elif command -v docker &> /dev/null; then
    echo "  docker run -it --rm -v \"\$PWD\":/usr/src/mymaven -w /usr/src/mymaven maven:3.8-openjdk-17 mvn clean package -DskipTests"
fi
