GO ?= go
GOVER := $(shell cat .go-version 2>/dev/null || echo "1.23")
GO_CMD := $(GO)

TF_PROVIDER_NAME := terraform-provider-iamidc
TF_PROVIDER_VERSION := 0.1.0
TF_PROVIDER_ZIP := $(TF_PROVIDER_NAME)_$(TF_PROVIDER_VERSION)_$(GOOS)_$(GOARCH).zip

.PHONY: build lint test testacc fmt docker-build clean help

default: build

build:
	$(GO_CMD) build -o $(TF_PROVIDER_NAME) .

lint:
	golangci-lint run ./...

fmt:
	$(GO_CMD) fmt ./...

tidy:
	$(GO_CMD) mod tidy

test:
	$(GO_CMD) test ./...

testacc:
	TF_ACC=1 $(GO_CMD) test ./... -v

docker-build:
	docker build -t $(TF_PROVIDER_NAME):$(TF_PROVIDER_VERSION) .

docker-run:
	docker run --rm -it $(TF_PROVIDER_NAME):$(TF_PROVIDER_VERSION)

clean:
	rm -f $(TF_PROVIDER_NAME)
	rm -f $(TF_PROVIDER_ZIP)

help:
	@echo "Available targets:"
	@echo "  build        - Build the provider"
	@echo "  lint         - Run linters"
	@echo "  test         - Run unit tests"
	@echo "  testacc      - Run acceptance tests (requires AWS credentials)"
	@echo "  fmt          - Format code"
	@echo "  tidy         - Tidy go.mod"
	@echo "  docker-build - Build with Docker"
	@echo "  clean        - Clean build artifacts"
