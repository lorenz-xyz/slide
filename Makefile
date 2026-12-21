.PHONY: lint vet test ui-test web-install build-ui run

lint: vet
	go run ./cmd/commentcheck .
	golangci-lint run ./...

vet:
	go vet ./...

web-install:
	npm --prefix web ci

build-ui:
	npm --prefix web run build

run: build-ui
	go run ./cmd/game-server

test: build-ui
	go test ./...

ui-test: build-ui
	node --test ./ui-tests/*.test.mjs
