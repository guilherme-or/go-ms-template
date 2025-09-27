BUILD_DIR := ./bin
CMD_DIR := ./cmd
MAIN_FILE := main.go
PKG := ./...

APP_NAME := go-ms-template
APP_VERSION := $(shell git describe --tags --always --dirty)
BIN := $(APP_NAME)_$(APP_VERSION)
LDFLAGS := -X 'main.name=$(APP_NAME)' -X 'main.version=$(APP_VERSION)'

.PHONY: all build clean test run fmt

all: help

# Build the binary
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BIN) $(CMD_DIR)/$(APP_NAME)/$(MAIN_FILE) 

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)

# Run tests with coverage
test:
	@echo "Running tests..."
	@go test -v -race -cover $(PKG)

# Run the application
run: build
	@echo "Running $(APP_NAME)..."
	@$(BUILD_DIR)/$(BIN)

# Format code and run basic checks
fmt:
	@echo "Formatting and checking code..."
	@go fmt $(PKG)
	@go vet $(PKG)

# Show help
help:
	@echo "Available targets:"
	@echo "  build    - Build the binary"
	@echo "  clean    - Remove build artifacts"
	@echo "  test     - Run tests"
	@echo "  run      - Build and run the application"
	@echo "  fmt      - Format and check code"
	@echo "  help     - Show this help"
