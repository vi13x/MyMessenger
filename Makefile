.PHONY: help build up down logs test clean docker-build docker-push helm-install helm-uninstall k8s-apply k8s-delete

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the application
	go build -o bin/messenger ./auth/cmd

up: ## Start docker-compose
	docker-compose up -d

down: ## Stop docker-compose
	docker-compose down

logs: ## Show docker-compose logs
	docker-compose logs -f

test: ## Run tests
	go test ./...

clean: ## Clean build artifacts
	rm -rf bin/
	go clean

docker-build: ## Build Docker image
	docker build -t mymessenger:latest .

docker-push: ## Push Docker image to registry
	docker tag mymessenger:latest your-registry/mymessenger:latest
	docker push your-registry/mymessenger:latest

helm-install: ## Install with Helm
	helm install mymessenger ./helm/mymessenger

helm-uninstall: ## Uninstall Helm release
	helm uninstall mymessenger

helm-upgrade: ## Upgrade Helm release
	helm upgrade mymessenger ./helm/mymessenger

k8s-apply: ## Apply Kubernetes manifests
	kubectl apply -k ./k8s

k8s-delete: ## Delete Kubernetes resources
	kubectl delete -k ./k8s

k8s-status: ## Check Kubernetes status
	kubectl get all -n messenger

dev: ## Start development environment
	docker-compose -f docker-compose.dev.yml up

prod: ## Start production environment
	docker-compose -f docker-compose.prod.yml up -d

