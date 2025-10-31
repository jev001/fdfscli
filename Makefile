APP_NAME := fdfscli
VERSION ?= 1.0.0
DIST_DIR := dist
SRC_MAIN := main.go

PLATFORMS := \
    "linux amd64 $(APP_NAME)-linux-amd64" \
    "linux arm64 $(APP_NAME)-linux-arm64" \
    "darwin amd64 $(APP_NAME)-macos-amd64" \
    "darwin arm64 $(APP_NAME)-macos-arm64" \
    "windows amd64 $(APP_NAME)-windows-amd64.exe" \
    "freebsd amd64 $(APP_NAME)-freebsd-amd64"

.DEFAULT_GOAL := help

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
	@echo "Build completed! Artifacts in $(DIST_DIR)"

build: $(DIST_DIR)
	@if [ -z "$(PLATFORM)" ]; then \
		echo "Usage: make build PLATFORM=\"os arch output\""; \
		echo "Example: make build PLATFORM=\"linux amd64 fdfscli-linux\""; \
		exit 1; \
	fi
	@GOOS=$$(echo $(PLATFORM) | cut -d' ' -f1); \
	GOARCH=$$(echo $(PLATFORM) | cut -d' ' -f2); \
	OUTPUT=$$(echo $(PLATFORM) | cut -d' ' -f3); \
	CGO_ENABLED=0 GOOS=$$GOOS GOARCH=$$GOARCH \
	go build -ldflags "-s -w -X main.version=$(VERSION)" \
	-o $(DIST_DIR)/$$OUTPUT $(SRC_MAIN)

test:
	go test -v ./...

clean:
	rm -rf $(DIST_DIR)
	rm -f $(APP_NAME) $(APP_NAME).exe

$(DIST_DIR):
	mkdir -p $(DIST_DIR)

help:
	@echo "Usage: make [target]"
	@echo "Targets:"
	@echo "  all       Build for all platforms"
	@echo "  build     Build for specific platform (requires PLATFORM)"
	@echo "  test      Run tests"
	@echo "  clean     Clean build artifacts"
	@echo "  help      Show this help"