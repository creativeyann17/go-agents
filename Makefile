.PHONY: install build build-all dev run test fmt clean

BINARY_NAME := go-agents
BIN_DIR     := bin
CMD_PATH    := ./cmd/go-agents

VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)

install:
	go mod tidy

build: install
	mkdir -p $(BIN_DIR)
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(BINARY_NAME) $(CMD_PATH)

# Cross-compile release artifacts into dist/ (same matrix as go-docstore/go-delta/go-zip).
build-all: clean
	mkdir -p dist
	GOOS=linux   GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/$(BINARY_NAME)-linux-amd64 $(CMD_PATH)
	GOOS=linux   GOARCH=arm64 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/$(BINARY_NAME)-linux-arm64 $(CMD_PATH)
	GOOS=darwin  GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/$(BINARY_NAME)-darwin-amd64 $(CMD_PATH)
	GOOS=darwin  GOARCH=arm64 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/$(BINARY_NAME)-darwin-arm64 $(CMD_PATH)
	GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/$(BINARY_NAME)-windows-amd64.exe $(CMD_PATH)
	cd dist && \
	tar -czf $(BINARY_NAME)-linux-amd64.tar.gz  $(BINARY_NAME)-linux-amd64  && \
	tar -czf $(BINARY_NAME)-linux-arm64.tar.gz  $(BINARY_NAME)-linux-arm64  && \
	tar -czf $(BINARY_NAME)-darwin-amd64.tar.gz $(BINARY_NAME)-darwin-amd64 && \
	tar -czf $(BINARY_NAME)-darwin-arm64.tar.gz $(BINARY_NAME)-darwin-arm64 && \
	zip -q   $(BINARY_NAME)-windows-amd64.zip   $(BINARY_NAME)-windows-amd64.exe && \
	sha256sum *.tar.gz *.zip > checksums.txt

dev: install
	go run $(CMD_PATH) help

run: build
	./$(BIN_DIR)/$(BINARY_NAME) help

test: install
	go test ./... -count=1

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './.git/*')

clean:
	rm -rf $(BIN_DIR)/ dist/
