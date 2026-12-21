.PHONY: lint vet

lint: vet
	go run ./cmd/commentcheck .
	golangci-lint run ./...

vet:
	go vet ./...
