# Protobuf Multi-Git Media Streaming Service (Go)

A Go-based gRPC service that provides video streaming and interaction capabilities for the protobuf-multigit-poc project.

## Features

- Video library management
- HLS and WebRTC streaming support
- Like/Unlike functionality with statistics
- Integration with timestamp service
- File-based statistics storage

## Dependencies

- Go 1.19+
- gRPC for Go
- Protocol buffer definitions from `protobuf-multigit-protos`
- Integration with `protobuf-multigit-timestamp` service

## Building

```bash
# Install dependencies
go mod download

# Generate protobuf code
buf generate

# Build the service
go build -o bin/media-server cmd/server/main.go
```

## Running

```bash
./bin/media-server
```

The server runs on `localhost:50052` by default.

## Configuration

The service stores video statistics in JSON files in the `data/` directory. Make sure the timestamp service is running on `localhost:50051`.

## Code Generation

This repository uses buf to generate Go code from the shared proto definitions in the `protobuf-multigit-protos` repository.
