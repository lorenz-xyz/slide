.PHONY: lint lint-web vet test ui-test web-install build-ui run run-sim run-ui

lint: vet lint-web
	go run ./cmd/commentcheck .
	golangci-lint run ./...

vet:
	go vet ./...

lint-web:
	npm --prefix web run lint

web-install:
	npm --prefix web ci

build-ui:
	npm --prefix web run build

run-sim:
	go run ./cmd/game-server

run-ui:
	npm --prefix web run dev

run:
	@sim_pane=$$(tmux new-window -d -P -F '#{pane_id}' -n slide) && \
		ui_pane=$$(tmux split-window -d -h -P -F '#{pane_id}' -t "$$sim_pane") && \
		tmux send-keys -t "$$sim_pane" '$(MAKE) run-sim' C-m && \
		tmux send-keys -t "$$ui_pane" '$(MAKE) run-ui' C-m && \
		tmux select-window -t "$$sim_pane"

test: build-ui
	go test ./...

ui-test:
	npm --prefix web run cypress:run
