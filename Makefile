.PHONY: lint vet test ui-test web-install build-ui run run-sim run-ui

lint: vet
	go run ./cmd/commentcheck .
	golangci-lint run ./...

vet:
	go vet ./...

web-install:
	npm --prefix web ci

build-ui:
	npm --prefix web run build

run-sim:
	go run ./cmd/game-server

run-ui:
	npm --prefix web run dev

run:
	$(MAKE) --jobs=2 run-sim run-ui

test: build-ui
	go test ./...

ui-test:
	npm --prefix web run cypress:run
