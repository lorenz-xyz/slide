.PHONY: lint vet test ui-test web-install build-ui run run-ui

lint: vet
	go run ./cmd/commentcheck .
	golangci-lint run ./...

vet:
	go vet ./...

web-install:
	npm --prefix web ci

build-ui:
	npm --prefix web run build

run:
	go run ./cmd/game-server

run-ui:
	npm --prefix web run dev

test: build-ui
	go test ./...

ui-test:
	npm --prefix web run cypress:run
