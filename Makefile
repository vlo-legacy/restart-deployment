# Variables
APP_NAME=restart-deployment-api
DOCKER_IMAGE=$(APP_NAME):latest
NAMESPACE=default

# Build the application
build:
	go build -o $(APP_NAME) .

# Run the application locally
run:
	go run main.go

# Build Docker image
docker-build:
	docker build -t $(DOCKER_IMAGE) .

# Run with Docker Compose
docker-up:
	docker-compose up -d

# Stop Docker Compose
docker-down:
	docker-compose down

# Deploy to Kubernetes
k8s-deploy:
	kubectl apply -f k8s/rbac.yaml
	kubectl apply -f k8s/deployment.yaml

# Remove from Kubernetes
k8s-remove:
	kubectl delete -f k8s/deployment.yaml
	kubectl delete -f k8s/rbac.yaml

# Check deployment status
k8s-status:
	kubectl get pods -l app=$(APP_NAME) -n $(NAMESPACE)
	kubectl get svc -l app=$(APP_NAME) -n $(NAMESPACE)

# View logs
k8s-logs:
	kubectl logs -l app=$(APP_NAME) -n $(NAMESPACE) --tail=100 -f

# Port forward for local access
k8s-port-forward:
	kubectl port-forward svc/restart-deployment-api-service 8080:80 -n $(NAMESPACE)

# Clean up
clean:
	rm -f $(APP_NAME)
	docker rmi $(DOCKER_IMAGE) 2>/dev/null || true

# Download dependencies
deps:
	go mod download
	go mod tidy

# Format code
fmt:
	go fmt ./...

# Run tests
test:
	go test ./...

# Help
help:
	@echo "Available targets:"
	@echo "  build           - Build the Go application"
	@echo "  run             - Run the application locally"
	@echo "  docker-build    - Build Docker image"
	@echo "  docker-up       - Start with Docker Compose"
	@echo "  docker-down     - Stop Docker Compose"
	@echo "  k8s-deploy      - Deploy to Kubernetes"
	@echo "  k8s-remove      - Remove from Kubernetes"
	@echo "  k8s-status      - Check Kubernetes deployment status"
	@echo "  k8s-logs        - View Kubernetes logs"
	@echo "  k8s-port-forward - Port forward for local access"
	@echo "  clean           - Clean up build artifacts"
	@echo "  deps            - Download and tidy dependencies"
	@echo "  fmt             - Format Go code"
	@echo "  test            - Run tests"
	@echo "  help            - Show this help message"

.PHONY: build run docker-build docker-up docker-down k8s-deploy k8s-remove k8s-status k8s-logs k8s-port-forward clean deps fmt test help
