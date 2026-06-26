# =====================================
# SpotSync Makefile
# =====================================

APP_NAME=spotsync
MAIN=./cmd/server
SWAG_MAIN=./cmd/server/main.go

# -------------------------
# Run Application
# -------------------------

run:
	go run $(MAIN)

# -------------------------
# Build
# -------------------------

build:
	go build -o bin/$(APP_NAME) $(MAIN)

# -------------------------
# Clean
# -------------------------

clean:
	rm -rf bin
	rm -rf docs/swagger.json
	rm -rf docs/swagger.yaml
	rm -rf docs/docs.go

# -------------------------
# Test
# -------------------------

test:
	go test ./... -v

# -------------------------
# Coverage
# -------------------------

coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out

# -------------------------
# Format
# -------------------------

fmt:
	go fmt ./...

# -------------------------
# Vet
# -------------------------

vet:
	go vet ./...

# -------------------------
# Download Modules
# -------------------------

deps:
	go mod tidy
	go mod download

# -------------------------
# Swagger
# -------------------------

swagger:
	swag init -g $(SWAG_MAIN)

# -------------------------
# Docker
# -------------------------

docker-build:
	docker build -t $(APP_NAME) .

docker-run:
	docker compose up --build

docker-down:
	docker compose down

docker-clean:
	docker compose down -v

# -------------------------
# Database
# -------------------------

db-up:
	docker compose up -d postgres

db-down:
	docker compose stop postgres

db-shell:
	docker exec -it spotsync-postgres psql -U postgres -d spotsync

# -------------------------
# Lint
# -------------------------

lint:
	golangci-lint run

# -------------------------
# Install Tools
# -------------------------

install-tools:
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# -------------------------
# Full Setup
# -------------------------

setup:
	make deps
	make swagger
	make build

# -------------------------
# Development
# -------------------------

dev:
	make fmt
	make vet
	make run

# -------------------------
# Production
# -------------------------

release:
	make clean
	make deps
	make test
	make swagger
	make build