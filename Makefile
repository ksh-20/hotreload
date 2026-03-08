.PHONY: build install demo test clean help

BINARY := hotreload
BUILD_DIR := ./bin
INSTALL_DIR := $(shell go env GOPATH)/bin

help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'
	@echo ""
	@echo "Usage:"
	@echo "  make build    Build the hotreload binary"
	@echo "  make install  Install hotreload to GOPATH/bin"
	@echo "  make demo     Build hotreload and run the demo server"
	@echo "  make test     Run all tests"
	@echo "  make clean    Remove build artifacts"

build:
	@echo "→ Building hotreload..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY) ./cmd/hotreload
	@echo "✓ Built: $(BUILD_DIR)/$(BINARY)"

install: build
	@echo "→ Installing to $(INSTALL_DIR)/$(BINARY)"
	@cp $(BUILD_DIR)/$(BINARY) $(INSTALL_DIR)/$(BINARY)
	@echo "✓ Installed. Run: hotreload --help"

demo: build
	@echo ""
	@echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
	@echo "  hotreload demo"
	@echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
	@echo "  Edit testserver/cmd/server/main.go and save."
	@echo "  The server will rebuild and restart automatically."
	@echo ""
	@echo "  Test endpoints:"
	@echo "    curl http://localhost:8080/"
	@echo "    curl http://localhost:8080/hello"
	@echo "    curl http://localhost:8080/health"
	@echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
	@echo ""
	./bin/hotreload \
		--root ./testserver \
		--build "go build -o ./bin/testserver ./testserver/cmd/server" \
		--exec "./bin/testserver"

test:
	@echo "→ Running tests..."
	go test ./... -v -count=1
	@echo "✓ All tests passed"

test-race:
	go test -race ./... -count=1

clean:
	@rm -rf $(BUILD_DIR)
	@echo "✓ Cleaned"