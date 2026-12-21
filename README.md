# Go game foundation

A small, dependency-free starting point for a networked game. The `shared`
package is the shared library for world state and rules; `render` converts
that state to SVG; `server` exposes state and actions over HTTP and serves a
minimal browser client.

## Run

```sh
go run ./cmd/game-server
```

Open <http://localhost:8080>. Use arrow keys or WASD to move. Set `GAME_ADDR`
to change the listen address.

## HTTP API

- `GET /api/world` returns the current world as JSON.
- `POST /api/move?dx=1&dy=0` applies one cardinal step. The response is the
  updated world; invalid moves return `400`, and moves beyond the board return
  `409`.

The packages are deliberately separated so other clients can import `shared`
and apply the same rules while using their own renderer or transport.

## Architecture and inspiration

This project is strongly inspired by [Lauren Tan's talk, “All Code Is Slop
(Except Mine)”](https://ai.engineer/talks/O_zcc6Xl12g-all-code-is-slop-except-mine).
It applies the talk's idea of turning architectural conventions into checks
that fail when code crosses a boundary:

- `shared` contains the game model and rules and imports neither `server` nor
  `render`.
- `server` owns the authoritative engine and exposes it over HTTP.
- `render` converts shared world state into SVG and has no server dependency.
- The browser client sends actions to the server and draws from the returned
  world state; it does not use the Go `render` package.
- `depguard` enforces the Go package boundaries, and the lint target rejects
  comments in Go source files.

The architecture borrows those constraints from the talk and adapts them to
this Go project's model, server, renderer, and browser client.

## Linting

Install [golangci-lint](https://golangci-lint.run/docs/welcome/install/) and run:

```sh
make lint
```

The `.golangci.yml` config enables `errcheck`, `govet`, `ineffassign`,
`staticcheck`, and `unused`. The lint target also runs Go's built-in `go vet`
and a Go AST check that rejects comments in `.go` files, since golangci-lint
does not include a rule for banning all comments. `depguard` enforces that
`server` cannot import `render`, `render` cannot import `server`, and `shared`
cannot import either package. Both `server` and `render` can depend on `shared`.
