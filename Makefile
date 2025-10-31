# FastDFS CLI Build Configuration
APP_NAME := fdfscli
VERSION ?= 1.0.0
DIST_DIR := dist
SRC_MAIN := main.go

# Supported platforms: OS ARCH output_filename
PLATFORMS := \
    "linux amd64 $(APP_NAME)-linux-amd64" \
    "linux arm64 $(APP_NAME)-linux-arm64" \
    "darwin amd64 $(APP_NAME)-macos-amd64" \
    "darwin arm64 $(APP_NAME)-macos-arm64" \
    "windows amd64 $(APP_NAME)-windows-amd64.exe" \
    "freebsd amd64 $(APP_NAME)-freebsd-amd64"

# Default target: show help
.DEFAULT_GOAL := help

# Build for all platforms
all: clean $(DIST_DIR)
	@echo "Building all platforms (version: $(VERSION))..."
	@for platform in $(PLATFORMS); do \
		GOOS=$$(echo $$platform | cut -d' ' -f1); \
		GOARCH=$$(echo $$platform | cut -d' ' -f2); \
		OUTPUT=$$(echo $$platform | cut -d' ' -f3); \
		echo "Building $$GOOS/$$GOARCH -> $(DIST_DIR)/$$OUTPUT"; \
		CGO_ENABLED=0 GOOS=$$GOOS GOARCH=$$GOARCH \
		go build -ldflags "-s -w -X main.version=$(VERSION)" \
		-o $(DIST_DIR)/$$OUTPUT $(SRC_MAIN); \
	done
	@echo "Build complete! Output in $(DIST_DIR) directory"

# Build for a single platform
build: $(DIST_DIR)
	@if [ -z "$(PLATFORM)" ]; then \
		echo "Please specify platform, format: make build PLATFORM=\"OS ARCH output_filename\""; \
		echo "Example: make build PLATFORM=\"linux amd64 fdfscli-linux-amd64\""; \
		exit 1; \
	fi
	@GOOS=$$(echo $(PLATFORM) | cut -d' ' -f1); \
	GOARCH=$$(echo $(PLATFORM) | cut -d' ' -f2); \
	OUTPUT=$$(echo $(PLATFORM) | cut -d' ' -f3); \
	echo "Building $$GOOS/$$GOARCH -> $(DIST_DIR)/$$OUTPUT"; \
	CGO_ENABLED=0 GOOS=$$GOOS GOARCH=$$GOARCH \
	go build -ldflags "-s -w -X main.version=$(VERSION)" \
	-o $(DIST_DIR)/$$OUTPUT $(SRC_MAIN)

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Create distribution directory
$(DIST_DIR):
	@mkdir -p $(DIST_DIR)

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(DIST_DIR)
	@rm -f $(APP_NAME) $(APP_NAME).exe

# Show version
version:
	@echo $(VERSION)

# Show help information
help:
	@echo "FastDFS CLI Build Tool"
	@echo "Usage: make [target]"
	@echo
	@echo "Targets:"
	@echo "  all           Build for all supported platforms (default)"
	@echo "  build         Build for a single platform (requires PLATFORM parameter)"
	@echo "  test          Run test cases"
	@echo "  clean         Clean build artifacts"
	@echo "  version       Show current version"
	@echo "  help          Show this help message"
	@echo
	@echo "Examples:"
	@echo "  Build all platforms: make"
	@echo "  Build with specific version: make VERSION=1.0.1"
	@echo "  Build single platform: make build PLATFORM=\"darwin amd64 fdfscli-mac\""
	@echo "  Run tests: make test"
