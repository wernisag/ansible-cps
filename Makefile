STAGE ?= M2
GOLANGCI_VERSION := v2.15.0

.PHONY: verify generate test lint
verify: generate
	git diff --exit-code
	go run ./cmd/cps-tools check-catalog
	go run ./cmd/cps-tools verify-config
	$(MAKE) lint
	$(MAKE) test
	go run ./cmd/cps-tools verify-api
	go run ./cmd/cps-tools verify-db-enums
	go run ./cmd/cps-tools trace-check --stage=$(STAGE)
	go run ./cmd/cps-tools scan-secrets
	go run ./cmd/cps-tools report

generate:
	go run ./cmd/cps-tools generate
	go tool oapi-codegen --config api/codegen.yaml api/openapi.yaml

lint: bin/golangci-lint
	./bin/golangci-lint run
	go run ./cmd/cps-tools lint-errors

bin/golangci-lint:
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/$(GOLANGCI_VERSION)/install.sh | sh -s -- -b ./bin $(GOLANGCI_VERSION)

test:
	go test ./...
