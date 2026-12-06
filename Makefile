SWIFT_PKG  := foundation-models-c
LIB_DIR    := lib
DYLIB_NAME := libFoundationModels.dylib
DYLIB_PATH := $(LIB_DIR)/$(DYLIB_NAME)
ABS_LIB    := $(abspath $(LIB_DIR))

RELEASE_URL ?= https://github.com/andrew-ships-stuff/go-apple-intelligence/releases/latest/download/$(DYLIB_NAME)

# Embed the rpath so binaries find the dylib without DYLD_LIBRARY_PATH.
# Use the linker's own -r flag via -ldflags: setting the rpath through the
# CGO_LDFLAGS env var makes ld warn about a duplicate -rpath on Go 1.27,
# because the env var reaches the external linker twice.
GO_LDFLAGS := -r $(ABS_LIB)

.PHONY: build-native download-native install-dylib build test clean check-dylib help

## help: list available targets
help:
	@grep -E '^## ' Makefile | sed 's/^## //' | column -t -s ':'

## build-native: compile the Swift Foundation Models C bindings (requires Xcode 26+)
build-native:
	@echo "==> Building Foundation Models C bindings (requires macOS 26 + Xcode 26)..."
	swift build --package-path $(SWIFT_PKG) -c release
	mkdir -p $(LIB_DIR)
	cp $(SWIFT_PKG)/.build/release/$(DYLIB_NAME) $(DYLIB_PATH)
	# Set the dylib's own install name to @rpath so LC_RPATH entries work correctly.
	install_name_tool -id @rpath/$(DYLIB_NAME) $(DYLIB_PATH)
	@echo "==> dylib written to $(DYLIB_PATH)"

## download-native: download a pre-built dylib from the latest GitHub release
download-native:
	@echo "==> Downloading pre-built $(DYLIB_NAME) from $(RELEASE_URL) ..."
	mkdir -p $(LIB_DIR)
	curl -fL --progress-bar -o $(DYLIB_PATH) "$(RELEASE_URL)"
	install_name_tool -id @rpath/$(DYLIB_NAME) $(DYLIB_PATH)
	@echo "==> dylib saved to $(DYLIB_PATH)"

## install-dylib: copy the dylib to /usr/local/lib for system-wide access
##                (allows plain `go run` without any env vars)
install-dylib: check-dylib
	sudo cp $(DYLIB_PATH) /usr/local/lib/$(DYLIB_NAME)
	@echo "==> Installed to /usr/local/lib/$(DYLIB_NAME)"

## check-dylib: ensure the dylib exists
check-dylib:
	@if [ ! -f "$(DYLIB_PATH)" ]; then \
		echo "$(DYLIB_PATH) not found. Run 'make build-native' or 'make download-native'."; \
		exit 1; \
	fi

## build: build all packages
build: check-dylib
	CGO_ENABLED=1 go build -ldflags="$(GO_LDFLAGS)" ./...

## run-chat: run the chat example
run-chat: check-dylib
	CGO_ENABLED=1 go run -ldflags="$(GO_LDFLAGS)" ./example/chat/

## run-stream: run the streaming example
run-stream: check-dylib
	CGO_ENABLED=1 go run -ldflags="$(GO_LDFLAGS)" ./example/stream/

## run-structured: run the structured output example
run-structured: check-dylib
	CGO_ENABLED=1 go run -ldflags="$(GO_LDFLAGS)" ./example/structured/

## run-tools: run the tool calling example
run-tools: check-dylib
	CGO_ENABLED=1 go run -ldflags="$(GO_LDFLAGS)" ./example/tools/

## run-chatbot: run the interactive multi-turn chatbot
run-chatbot: check-dylib
	CGO_ENABLED=1 go run -ldflags="$(GO_LDFLAGS)" ./example/chatbot/

## run-chatbot-with-memory: run the chatbot with cross-session memory
run-chatbot-with-memory: check-dylib
	CGO_ENABLED=1 go run -ldflags="$(GO_LDFLAGS)" ./example/chatbot-memory/

## test: run all Go tests (integration tests skip when the model is unavailable)
test: check-dylib
	CGO_ENABLED=1 go test -ldflags="$(GO_LDFLAGS)" ./...

## test-unit: run unit tests only (skip model-dependent integration tests)
test-unit: check-dylib
	CGO_ENABLED=1 go test -ldflags="$(GO_LDFLAGS)" -skip Integration ./...

## test-integration: run only integration tests (requires Apple Intelligence)
test-integration: check-dylib
	CGO_ENABLED=1 go test -ldflags="$(GO_LDFLAGS)" -run Integration ./...

## clean: remove build artifacts
clean:
	swift package --package-path $(SWIFT_PKG) clean 2>/dev/null || true
	rm -rf $(LIB_DIR)
	go clean ./...
