STAGE ?= M0

.PHONY: verify generate test
verify: generate
	git diff --exit-code
	$(MAKE) test

generate:
	go run ./cmd/cps-tools generate

test:
	go test ./...
