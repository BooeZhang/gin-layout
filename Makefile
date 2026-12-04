APP_NAME := gin-layout
BUILD_DIR := ./bin
GO := go

.PHONY: build run dev migrate test test-cover check fmt vet lint new-module clean help

build:
	@mkdir -p $(BUILD_DIR)
	$(GO) build -ldflags="-w -s" -o $(BUILD_DIR)/$(APP_NAME) ./cmd/app

run: build
	$(BUILD_DIR)/$(APP_NAME) -c etc/config.toml

dev:
	$(GO) run ./cmd/app -c etc/config.toml

migrate:
	$(GO) run ./cmd/migrate -c etc/config.toml

test:
	$(GO) test -race ./...

test-cover:
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

fmt:
	gofmt -w cmd config internal tools api

check:
	@test -z "$$(gofmt -l cmd config internal tools api)" || (echo "gofmt required:"; gofmt -l cmd config internal tools api; exit 1)
	$(GO) vet ./...
	$(GO) test -race ./...

vet:
	$(GO) vet ./...

lint:
	golangci-lint run ./...

new-module:
	@test -n "$(name)" || (echo "usage: make new-module name=order" >&2; exit 1)
	$(GO) run ./tools/scaffold -name $(name)

clean:
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html
	$(GO) clean

help:
	@echo "Available targets:"
	@echo "  build       - Build cmd/app"
	@echo "  run         - Build and run"
	@echo "  dev         - Run without building"
	@echo "  migrate     - AutoMigrate module models"
	@echo "  test        - Run tests with race detector"
	@echo "  check       - gofmt + vet + tests"
	@echo "  new-module  - Generate a domain module (name=foo)"
	@echo "  clean       - Remove build artifacts"
