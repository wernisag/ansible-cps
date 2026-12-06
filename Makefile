STAGE ?= M0

.PHONY: verify generate test
verify: generate
	git diff --exit-code
	go run ./cmd/cps-tools check-catalog
	go run ./cmd/cps-tools verify-config
	$(MAKE) test
	go run ./cmd/cps-tools trace-check --stage=$(STAGE)

generate:
	go run ./cmd/cps-tools generate

test:
	go test ./...
