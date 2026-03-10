BINARY_NAME=mold
VERSION?=0.1.0
BUILD_DIR=bin
LDFLAGS=-ldflags "-X github.com/jtieri/mold/internal/cli.version=$(VERSION)"

.PHONY: build test lint clean install man release-snapshot docs-serve docs-build

build:
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/mold

test:
	go test -race -cover ./...

lint:
	@which golangci-lint > /dev/null 2>&1 || { echo "golangci-lint not installed. Install it with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; exit 1; }
	golangci-lint run ./...

man:
	go run ./cmd/gendocs

clean:
	rm -rf $(BUILD_DIR) man

install:
	go install $(LDFLAGS) ./cmd/mold

fmt:
	gofmt -s -w .
	goimports -w .

vet:
	go vet ./...

release-snapshot:
	goreleaser release --snapshot --clean

check: fmt vet lint test

docs-serve:
	mkdocs serve

docs-build:
	mkdocs build
