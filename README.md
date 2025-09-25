# Kubernetes Deployment Restart API

A REST API service built with Go and Gin framework that allows you to manage Kubernetes deployments, including exposing current container images and restarting deployments with optional image updates.

## Features

- 🚀 **Deployment Management**: List, get, and restart Kubernetes deployments
- 🖼️ **Image Exposure**: Retrieve and update container images for deployments
- 🔄 **Rolling Restarts**: Restart deployments with or without image updates
- 🏥 **Health Checks**: Built-in health check endpoint
- 🔒 **RBAC Support**: Proper Kubernetes RBAC configuration
- 🐳 **Docker Ready**: Complete Docker and Kubernetes deployment manifests

## API Endpoints

### Health Check
- `GET /health` - Service health check

### Deployments
- `GET /api/v1/deployments` - List all deployments across all namespaces
- `GET /api/v1/deployments/{namespace}` - List deployments in a specific namespace
- `GET /api/v1/deployments/{namespace}/{name}` - Get specific deployment details
- `POST /api/v1/deployments/{namespace}/{name}/restart` - Restart a deployment
- `PUT /api/v1/deployments/{namespace}/{name}/image` - Update deployment image

### Images
- `GET /api/v1/images/{namespace}/{deployment}` - Get current deployment image
- `PUT /api/v1/images/{namespace}/{deployment}` - Set deployment image

## API Examples

### Get Deployment Information
```bash
curl -X GET http://localhost:8080/api/v1/deployments/default/my-app
```

### Restart Deployment
```bash
curl -X POST http://localhost:8080/api/v1/deployments/default/my-app/restart
```

### Restart Deployment with New Image
```bash
curl -X POST http://localhost:8080/api/v1/deployments/default/my-app/restart \
  -H "Content-Type: application/json" \
  -d '{"image": "my-app:v2.0.0"}'
```

### Update Deployment Image
```bash
curl -X PUT http://localhost:8080/api/v1/deployments/default/my-app/image \
  -H "Content-Type: application/json" \
  -d '{"image": "my-app:v2.1.0"}'
```

### Get Current Image
```bash
curl -X GET http://localhost:8080/api/v1/images/default/my-app
```

## Installation & Deployment

### Prerequisites
- Go 1.21 or later
- Kubernetes cluster access
- Docker (for containerized deployment)

### Local Development

1. **Clone and setup**:
   ```bash
   git clone <repository-url>
   cd restart-deployment
   go mod download
   ```

2. **Configure Kubernetes access**:
   ```bash
   export KUBECONFIG=~/.kube/config
   ```

3. **Run the application**:
   ```bash
   go run main.go
   ```

The API will be available at `http://localhost:8080`

### Docker Deployment

1. **Build the image**:
   ```bash
   docker build -t restart-deployment-api .
   ```

2. **Run with Docker Compose**:
   ```bash
   docker-compose up -d
   ```

### Kubernetes Deployment

1. **Apply RBAC configuration**:
   ```bash
   kubectl apply -f k8s/rbac.yaml
   ```

2. **Deploy the application**:
   ```bash
   kubectl apply -f k8s/deployment.yaml
   ```

3. **Verify deployment**:
   ```bash
   kubectl get pods -l app=restart-deployment-api
   ```

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `ENVIRONMENT` | Environment mode (development/production) | `development` |
| `KUBECONFIG` | Path to kubeconfig file | `~/.kube/config` |

### Kubernetes RBAC

The service requires the following permissions:
- `get`, `list`, `update`, `patch` on `deployments` (apps/v1)
- `get`, `list` on `pods` (v1)

## Response Format

### Success Response
```json
{
  "message": "Deployment restart initiated successfully",
  "deployment": "my-app",
  "namespace": "default"
}
```

### Error Response
```json
{
  "error": "deployment_not_found",
  "message": "deployments.apps \"my-app\" not found"
}
```

### Deployment Info Response
```json
{
  "name": "my-app",
  "namespace": "default",
  "image": "my-app:v1.0.0",
  "replicas": 3,
  "ready": 3
}
```

## Security Considerations

- The service requires appropriate RBAC permissions to access Kubernetes API
- Use service accounts with minimal required permissions
- Consider network policies to restrict access
- Enable TLS/HTTPS in production environments
- Validate and sanitize all input parameters

## Development

### Project Structure
```
├── main.go                 # Application entry point
├── internal/
│   ├── api/
│   │   ├── handlers.go     # HTTP handlers
│   │   └── routes.go       # Route definitions
│   ├── config/
│   │   └── config.go       # Configuration management
│   └── k8s/
│       └── client.go       # Kubernetes client wrapper
├── k8s/
│   ├── deployment.yaml     # Kubernetes deployment manifest
│   └── rbac.yaml          # RBAC configuration
├── Dockerfile              # Docker build configuration
├── docker-compose.yaml     # Docker Compose configuration
└── README.md              # This file
```

### Building from Source
```bash
# Build binary
go build -o restart-deployment-api .

# Run tests (if any)
go test ./...

# Build Docker image
docker build -t restart-deployment-api:latest .
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.
