# GuitarHub Core

GuitarHub Core validates custom electric guitar body outlines and compiles design documents into CNC-ready DXF, SVG, PDF, and BOM build packages for luthiers and guitar configurators.

![Build plan generated from the sample design: body outline with pickup, bridge and control cavities, neck pocket and fret slots, and the mirrored back view](docs/images/sample-plan.png)

## Two-command run

Start the HTTP demo server with Docker Compose, then verify it answers:

```sh
docker compose up -d --build
curl -i http://localhost:8080/healthz
```

Stop the container with `docker compose down`.

## Demo

With `coresrv` listening on `http://localhost:8080`, you can inspect the sample catalogue, validate a body outline, and render a DXF or BOM from the sample design document:

```sh
curl -s http://localhost:8080/catalogue | head -n 12
curl -s -X POST http://localhost:8080/plans/dxf --data-binary @plans/testdata/guitarhub-sample-doc.json | head -n 12
curl -s -X POST http://localhost:8080/plans/bom --data-binary @plans/testdata/guitarhub-sample-doc.json | head -n 12
```

Validate an outline directly against the `st` keep-out zones:

```sh
curl -s -X POST http://localhost:8080/validate \
  -H 'Content-Type: application/json' \
  -d '{"body":"st","points":[[-48.6,-4.7],[-46.1,-12.7],[-36.8,-16.2],[-10.3,-14.2],[-3.1,-10.2],[-10.1,13.1],[-36.8,16.1],[-47.8,9.8]]}'
```

Or generate all four build artifacts (`svg`, `dxf`, `pdf`, `md`) from the CLI without starting Docker:

```sh
go run ./cmd/plans -in plans/testdata/guitarhub-sample-doc.json -out /tmp/guitarhub-plan
```

## What is inside

- `spec/`: embedded `keepout-zones.json` hardware bounds and shared `keepout-vectors.json` test cases.
- `outline/`: Go package checking finite coordinates, minimum point count, self-intersection, and body keep-out zones.
- `ts/outline/`: TypeScript package (`@guitarhub/outline`) implementing the same outline deformation, keep-out, and intersection rules for browser editors.
- `plans/`: Go build-plan compiler turning JSON design specs or GuitarHub documents into 16 machining layers, CNC zero-datum transforms, fret slot positions, and shop warnings.
- `plans/render/`: pure Go renderers for ASCII DXF (AutoCAD R12 and 2000), 1:1 SVG, tiled A4 landscape PDF, and Markdown BOM/setup sheets.
- `cmd/plans/`: CLI entrypoint for generating build packages from `spec.json` or GuitarHub `document.json`.
- `cmd/coresrv/` and `demo/`: stdlib `net/http` demo server and sample catalogue (`demo/catalogue.json`) packaged in `Dockerfile`.

## How Go and TypeScript stay in agreement

Browser editing runs TypeScript in `ts/outline/` while backend validation and plan compilation run Go in `outline/` and `plans/`. Both packages read `spec/keepout-zones.json` for hardware margins and rectangles/circles, and both test suites execute every case in `spec/keepout-vectors.json` (6 vector cases covering valid outlines, self-intersection, and each keep-out zone failure).

## Architecture

```mermaid
flowchart LR
  Spec["spec/keepout-zones.json & keepout-vectors.json"]
  TS["ts/outline (TypeScript editor checks)"]
  GoOutline["outline (Go geometry checks)"]
  Plans["plans (16 CNC layers, frets, tolerances)"]
  Render["plans/render (DXF R12/2000, SVG, PDF, BOM)"]
  CLI["cmd/plans (CLI)"]
  Srv["cmd/coresrv (HTTP demo server)"]
  Demo["demo/catalogue.json"]

  Spec --> TS
  Spec --> GoOutline
  GoOutline --> Plans
  Plans --> Render
  Render --> CLI
  GoOutline --> Srv
  Render --> Srv
  Demo --> Srv
```

See [docs/architecture.md](docs/architecture.md) for the module map and data flow, and `docs/adr/` for architecture decision records.

## Tests and checks

Run the full check suite (Go formatting, `go vet`, `golangci-lint`, `-race` tests, `govulncheck`, TypeScript typecheck/Vitest, and `gitleaks`):

```sh
make ci
```

Individual targets are `make go-ci`, `make ts-ci`, and `make secrets`.

## Licence

Apache License 2.0. See [LICENSE](LICENSE).
