.PHONY: build install clean test run help

BINARY_NAME=tw-gsync
BUILD_DIR=build
INSTALL_PATH=/usr/local/bin

build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/tw-gsync

install: build
	@echo "Installing $(BINARY_NAME) to $(INSTALL_PATH)..."
	@sudo cp $(BUILD_DIR)/$(BINARY_NAME) $(INSTALL_PATH)/
	@echo "✓ Installed successfully"

clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@go clean

test:
	@echo "Running tests..."
	@go test -v ./...

run: build
	@$(BUILD_DIR)/$(BINARY_NAME)

fmt:
	@echo "Formatting code..."
	@go fmt ./...

vet:
	@echo "Vetting code..."
	@go vet ./...

deps:
	@echo "Downloading dependencies..."
	@go mod download

tidy:
	@echo "Tidying modules..."
	@go mod tidy

help:
	@echo "Available targets:"
	@echo "  build    - Build the binary"
	@echo "  install  - Build and install to $(INSTALL_PATH)"
	@echo "  clean    - Remove build artifacts"
	@echo "  test     - Run tests"
	@echo "  run      - Build and run"
	@echo "  fmt      - Format code"
	@echo "  vet      - Run go vet"
	@echo "  deps     - Download dependencies"
	@echo "  tidy     - Tidy go modules"
