# Standard repository quality gate shared by local development and GitHub Actions.
GOFMT_PATHS := cmd kernel infra internal webui
.PHONY: help lib build build-dev test vet race fmt fmt-check tidy tidy-check mod-verify ci check

.DEFAULT_GOAL := help

help:
	@echo "Commands:"
	@echo "  make ci          Run the complete quality gate (format, metadata, tests, race, vet, build)"
	@echo "  make fmt         Apply gofmt to repository Go sources"
	@echo "  make fmt-check   Verify formatting without changing files"
	@echo "  make tidy        Normalize go.mod and go.sum"
	@echo "  make tidy-check  Verify module metadata is already canonical"
	@echo "  make test        Run tests without using cached results"
	@echo "  make race        Run the Go race detector"
	@echo "  make vet         Run go vet"
	@echo "  make build       Build the production binary"
	@echo "  make lib         Synchronize vendored submodule repositories"

lib:
	@LIB_DIR="lib" GIT_PREFIX="github:iotames" bash scripts/sync-lib.sh

fmt:
	@find $(GOFMT_PATHS) -type f -name '*.go' -exec gofmt -w {} +

fmt-check:
	@unformatted="$$(find $(GOFMT_PATHS) -type f -name '*.go' -exec gofmt -l {} +)"; \
	if [ -n "$$unformatted" ]; then \
		printf 'Unformatted Go files:\n%s\n' "$$unformatted"; \
		printf '%s\n' "$$unformatted" | while IFS= read -r file; do gofmt -d "$$file"; done; \
		exit 1; \
	fi

tidy:
	go mod tidy

tidy-check:
	@go mod tidy
	@git diff --exit-code -- go.mod go.sum

mod-verify:
	go mod verify

test:
	go test -count=1 ./...

vet:
	go vet ./...

race:
	go test -race -count=1 ./...

build:
	@mkdir -p bin
	go build -trimpath -o bin/easyadmin ./cmd/easyadmin

build-dev:
	go build -tags dev -trimpath -o bin/easyadmin-dev ./cmd/easyadmin

ci: fmt-check tidy-check mod-verify test race vet build

check: ci
