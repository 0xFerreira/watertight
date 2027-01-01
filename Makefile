lint:
	@$(shell go env GOPATH)/bin/golangci-lint run ./...
	@./scripts/lint-tables.sh
	@./scripts/lint-store-leak.sh

test:
	@go test ./...

.PHONY: lint test
