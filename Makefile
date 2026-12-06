STAGE ?= M0

.PHONY: verify test
verify: test

test:
	go test ./...
