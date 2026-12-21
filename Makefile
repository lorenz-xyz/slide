.PHONY: lint vet test ui-test

lint: vet
	go run ./cmd/commentcheck .
	golangci-lint run ./...

vet:
	go vet ./...

test:
	go test ./...

ui-test:
	node --test ./ui-tests/*.test.mjs
