# Variables
BINARY_NAME=opentakai
BUILD_DIR=bin
MAIN_PATH=./cmd/server/main.go

.PHONY: all build run test clean dev

all: build

## build: Compiles the Go binary into the bin/ folder
build:
	@echo "Building binary..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)

## run: Builds and runs the application
run: build
	./$(BUILD_DIR)/$(BINARY_NAME)

## test: Runs all package tests with the race detector enabled
test:
	@echo "Running tests..."
	go test -race -v ./...

## dev: Uses 'air' for hot-reloading (Requires: go install github.com/air-verse/air@latest)
dev:
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "Air is not installed. Install with: go install github.com/air-verse/air@latest"; \
		exit 1; \
	fi

## clean: Removes the build directory
clean:
	@echo "Cleaning..."
	rm -rf $(BUILD_DIR)
