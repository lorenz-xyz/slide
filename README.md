# Go game foundation

A small starting point for a networked top-down driving game.
The `shared` package owns world state and car physics; `render` converts a
world snapshot to SVG; `server` exposes the simulation API over HTTP. The
separate React UI lives in `web/` and is served by Vite.

## Run

```sh
npm --prefix web ci
make run
```

Inside an existing tmux session, `make run` creates a new window with the Go
simulation on the left and the React UI on the right. To run them separately,
use these targets in separate terminals:

```sh
make run-sim
make run-ui
```

Open <http://localhost:5173>. The Go simulation API listens on port 8080. Hold W or Up to accelerate, S or Down or Space
to brake, A or Left and D or Right to steer, Q to downshift, and E to
upshift. The car starts in first gear. Shift down through neutral into reverse
before using the throttle to drive backward. Set `GAME_ADDR` to change the
Go server listen address.

## HTTP API

- `GET /api/world` returns the current world as JSON.
- `POST /api/pause` pauses simulation ticks.
- `POST /api/control` accepts `{"throttle":1,"steering":0,"brake":false}`.
  Throttle ranges from `0` to `1`, steering from `-1` to `1`, and brake is a
  boolean. The control remains active until another control update arrives.
- `POST /api/shift?direction=down` shifts down one gear; use `direction=up` to
  shift up. The gears run from reverse (`-1`), through neutral (`0`), to fifth
  (`5`). Shifting stops at either end of that range.

Vite proxies `/api` requests to the Go server at `localhost:8080`. The two
servers run independently; building the React UI does not start or change the
Go simulation server.

The server advances the shared car simulation at 60 ticks per second with a
vehicle mass of 1,170 kg. It subtracts rolling resistance from tire force using
a passenger-tire coefficient of 0.01, about 115 N on level ground. The net
longitudinal force divided by mass determines acceleration. The
SR20DET (JDM) gearbox uses ratios 3.321, 1.902, 1.308, 1.000, and 0.759 for
first through fifth, 3.382 for reverse, and a 4.083 final drive. The ratios
affect engine RPM and rear-wheel torque. The stock 205/60R15 tire is modeled
with a nominal 627 mm diameter and 1.970 m circumference for wheel speed and
gear-limited vehicle speed. Starting from rest in a
high gear stalls the engine at about 1,000 RPM; the rev limit is 8,000 RPM and
the limiter cuts torque in short bursts so the RPM bounces at redline.
Shift down to first or neutral and apply throttle to restart. The dashboard
shows gear, RPM, and speed. The developer menu shows rear-wheel torque,
gearbox output speed, and differential output speed.
The developer menu also includes a dyno sheet editor with vertical torque
sliders and explicit map points at each 1,000 RPM step from 0 to 8,000 RPM,
plus editable RPM and torque points. Its live graph plots torque and horsepower; each point shows RPM,
torque, and horsepower below its x-axis position. Horsepower is calculated as
Nm × RPM / 7,127.14. Save the map to apply it; the simulation linearly
interpolates engine torque between points. Maps accept 2 to 32 points, with
strictly increasing RPM values from 0 to 8,000 and finite non-negative torque.
The car accelerates, coasts, brakes, and turns in its direction of travel.
There is no drift behavior yet.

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
- The React and TypeScript browser client sends actions to the server and draws
  from the returned world state; it does not use the Go `render` package.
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
`staticcheck`, `unused`, and `nocomments`. golangci-lint has no built-in rule
for banning all comments, so `nocomments` is a
[module plugin](https://golangci-lint.run/docs/plugins/module-plugins/) in
`lint/nocomments` that reports every comment in `.go` files. `make lint` builds
a custom golangci-lint with the plugin into `bin/golangci-lint` from
`.custom-gcl.yml` and runs it after Go's built-in `go vet`. `depguard` enforces that
`server` cannot import `render`, `render` cannot import `server`, and `shared`
cannot import either package. Both `server` and `render` can depend on `shared`.

`make lint` also runs [Oxlint](https://oxc.rs/docs/guide/usage/linter) on the
React client (`npm --prefix web run lint`). A local Oxlint plugin in
`web/lint/no-effect-hooks.js` bans `useEffect`, `useLayoutEffect`, and
`useInsertionEffect`: derive values during render, handle actions in event
handlers, and subscribe to external systems with `useSyncExternalStore` or a
ref callback. The project uses Oxlint because `typescript-eslint` does not
support TypeScript 7, and the plugin reports every reference to the hook names
because `no-restricted-imports` misses access through a default `React` import.

## Tests

Install frontend dependencies once with `npm --prefix web ci`. Build the
frontend and run the Go unit and HTTP handler tests with:

```sh
make test
```

With both servers running, run the browser UI tests with:

```sh
make ui-test
```

The UI tests use Cypress and headless Chromium. The Nix development shell
configures `CHROME_BIN`; outside Nix, set it to the browser executable path if
it is not available as `chrome` or `chromium` on `PATH`.
