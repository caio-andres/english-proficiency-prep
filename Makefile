.PHONY: help run test vet fmt build frontend dev clean

GO      ?= go
GOFLAGS ?= -mod=mod
export GOFLAGS

help: ## Show this help
	@grep -hE '^[a-z-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "};{printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

run: ## Start the API on :8080
	cd backend && $(GO) run ./cmd/server

test: ## Run the Go test suite
	cd backend && $(GO) test ./...

vet: ## Run go vet
	cd backend && $(GO) vet ./...

fmt: ## Format Go sources
	cd backend && $(GO) fmt ./...

build: ## Build the API binary into backend/server
	cd backend && CGO_ENABLED=1 $(GO) build -o server ./cmd/server

frontend: ## Install and build the frontend
	cd frontend && npm install && npm run build

dev: ## Start the frontend dev server on :3000
	cd frontend && npm run dev

clean: ## Remove build artefacts and local databases
	rm -f backend/server backend/*.db backend/*.db-shm backend/*.db-wal
	rm -rf frontend/.next
