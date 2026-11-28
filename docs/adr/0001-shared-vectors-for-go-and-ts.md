# ADR 0001: One geometry package per language checked by shared vectors

Status: accepted

## Context

GuitarHub runs outline validation in two places: interactively in TypeScript while a user drags control points in the browser (`ts/outline/`), and deterministically in Go during backend validation and CNC build-plan generation (`outline/`). Keeping only a TypeScript implementation forces a Node runtime or RPC hop on the Go backend; keeping only a Go implementation requires compiling WebAssembly or sending every mouse drag over the network.

## Decision

Maintain native packages in both languages (`outline/` in Go and `ts/outline/` in TypeScript) backed by one shared specification directory (`spec/`):

- `spec/keepout-zones.json` defines the hardware margin (`0.5` cm), shared pickup and bridge rectangles, and per-body knob, switch, and neck-pocket zones.
- `spec/keepout-vectors.json` defines shared test cases (6 cases covering valid shapes, self-intersections, and zone violations).
- Both `outline/outline_test.go` and `ts/outline/src/keepout.test.ts` load and assert every case from `spec/keepout-vectors.json` and `spec/keepout-zones.json`.

## Consequences

- Browser dragging stays synchronous in TypeScript with zero WASM bundle or network round trip.
- Go consumers (`plans` and `cmd/coresrv`) run pure Go geometry checks with no Node or CGO dependency.
- Any rule or hardware zone change requires updating both `outline/` and `ts/outline/` together; `make ci` runs both test suites against `spec/` to catch divergence.
