#!/bin/bash

# Build script for media streaming service
set -e

echo "Building Media Streaming Service..."

# Create directories
mkdir -p bin data

# Download Go dependencies
echo "Downloading dependencies..."
go mod download

# Generate protobuf code
echo "Generating protobuf code..."
buf generate

# Build the service
echo "Building service..."
go build -o bin/media-server cmd/server/main.go

echo "Build completed successfully!"
echo "Run ./bin/media-server to start the service"
