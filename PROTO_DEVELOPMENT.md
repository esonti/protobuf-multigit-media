# Proto Development Guide

This service owns multiple API definitions in the `proto/` directory:
- `proto/media/v1/` - Media streaming service APIs
- `proto/statistics/v1/` - Video statistics APIs

## Development Workflow

### 1. Local Development
```bash
# Make changes to proto files
vim proto/media/v1/media.proto
vim proto/statistics/v1/statistics.proto

# Validate changes locally
buf lint
buf breaking --against '.git#branch=main'

# Generate code for testing
buf generate

# Test your service implementation
./build.sh && ./bin/media-server
```

### 2. Publishing to Central Registry

When your API changes are ready for consumption by other services:

#### Automatic Publishing (Recommended)
1. Create a PR with your proto changes
2. After review and approval, merge to `main` branch  
3. CI/CD will automatically:
   - Publish both media and statistics APIs
   - Handle versioning and archival
   - Create PR in central registry

#### Manual Publishing
```bash
# Navigate to central registry
cd ../protobuf-multigit-central-registry

# Publish media API
./scripts/publish.sh \
  -s media \
  -r ../protobuf-multigit-media \
  -p proto \
  -v v1.20250808.def456

# Publish statistics API  
./scripts/publish.sh \
  -s statistics \
  -r ../protobuf-multigit-media \
  -p proto \
  -v v1.20250808.def456
```

### 3. Cross-Service Dependencies

The media service imports statistics types:
```proto
import "statistics/v1/statistics.proto";
```

When developing:
1. Ensure statistics proto is stable before referencing
2. Consider publishing statistics API first if both change
3. Test integration between media and statistics APIs

## API Design Guidelines

### Media Service APIs
- Focus on video streaming operations
- Include proper error handling
- Support pagination for video lists
- Version stream URLs with expiration

### Statistics APIs
- Design for high-volume like/unlike events
- Include timestamp information
- Support aggregation queries
- Consider privacy and user data handling

## Testing Integration

```bash
# Test with timestamp service
curl -X POST http://localhost:50052/...

# Verify statistics are recorded with proper timestamps
# Check file-based storage in data/ directory
```
