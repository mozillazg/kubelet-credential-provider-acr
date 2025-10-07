

# Get version from git tag, fallback to "dev" if no tags
VERSION := $(shell git describe --tags --abbrev=0 2>/dev/null || echo "dev")

COMMIT := $(shell git rev-parse HEAD 2>/dev/null || echo "unknown")

# Binary name
BINARY_NAME := kubelet-credential-provider-acr

# Go build flags
LDFLAGS := -s -w
LDFLAGS += -X github.com/mozillazg/kubelet-credential-provider-acr/internal.version=$(VERSION)
LDFLAGS += -X github.com/mozillazg/kubelet-credential-provider-acr/internal.commit=$(COMMIT)


.PHONY: build
build:
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" \
		-o $(BINARY_NAME) main.go


.PHONY: test
test:
	go test -v -cover ./...


.PHONY: lint
lint: vendor
	go vet ./...
	gofmt -s -w ./internal/


.PHONY: vendor
vendor:
	go mod tidy
	go mod vendor
