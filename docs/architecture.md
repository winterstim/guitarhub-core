# Architecture

GuitarHub Core is organized as a small Go module paired with one standalone TypeScript package (`ts/outline`) and shared JSON test fixtures (`spec/`).

## Module map

| Path | Language | Role | Dependencies |
| --- | --- | --- | --- |
| `spec/` | JSON + Go embed | Canonical keep-out zones (`keepout-zones.json`) and shared test vectors (`keepout-vectors.json`) | Go stdlib (`embed`) |
| `outline/` | Go | Body outline validation (`Check`), self-intersection detection, and hardware zone containment | `spec` |
| `ts/outline/` | TypeScript | Browser outline deformation (`deformOutline`, `dragOutlineToward`), keep-out checks, and default shape presets | `spec/*.json`, Vitest |
| `plans/` | Go | Document parsing (`FromDocumentJSON`), spec validation, fret math, routing layers, and clearance checks | `outline` |
| `plans/render/` | Go | Output formatters for DXF (`WriteDXF`, `WriteDXFWithOptions`), SVG (`WriteSVG`), PDF (`WritePDF`), and BOM (`WriteBOM`) | `plans` |
| `demo/` | Go + JSON | Embedded sample catalogue (`demo/catalogue.json`) with two body shapes and placeholder prices | Go stdlib (`embed`) |
| `cmd/plans/` | Go | CLI binary compiling a spec or GuitarHub document into SVG, DXF, PDF, and Markdown BOM files | `plans`, `plans/render` |
| `cmd/coresrv/` | Go | Stdlib HTTP server exposing `/healthz`, `/catalogue`, `/validate`, and `/plans/{format}` | `demo`, `outline`, `plans`, `plans/render` |

## Data flow from shape to DXF

1. Input document or spec: a caller supplies either a GuitarHub v1 design JSON document (converted by `plans.FromDocumentJSON`) or a direct `plans.Spec` JSON payload. Coordinates on the body outline use centimetres on the XZ plane, matching the 3D editor (`X` toward the neck, `Z` across the body).
2. Outline and keep-out validation: `plans.Generate` converts outline control points to `outline.Point` values and calls `outline.Check` unless `Options.SkipDefaultKeepouts` is set. `outline.Check` verifies at least 3 finite points, rejects self-intersecting edges, and checks every pickup, bridge, knob, switch, and neck-pocket zone from `spec/keepout-zones.json`.
3. Plan compilation: `plans.Generate` converts centimetres to millimetres, computes spline-sampled body routes, neck pocket, pickup and bridge cavities, control and switch cavities, wiring channels, mounting holes, and equal-temperament fret slot positions (`plans/frets.go`). It validates wood edge margins (`DefaultEdgeMarginMM = 6.0`), same-face webs (`DefaultRouteWebMM = 6.0`), top/back floor thickness (`DefaultFloorMM = 5.0`), and inside router-bit corner radii (`DefaultBitDiameterMM = 6.35`), then shifts coordinates to the chosen CNC zero datum (`centerline-bridge`, `centerline-nut`, or `neck-pocket`).
4. Rendering: `plans/render.WriteDXFWithOptions` shifts geometry by `Plan.DatumOrigin`, collects active layers from the 16 canonical layers, maps layer names for the chosen `LayerStyle` (`generic`, `vcarve`, or `fusion`), and writes deterministic ASCII DXF in either R12 (`AC1009`, `POLYLINE`/`VERTEX`/`SEQEND`) or 2000 (`AC1015`, `LWPOLYLINE`) format. The sibling renderers `WriteSVG`, `WritePDF`, and `WriteBOM` consume the same `plans.Plan` struct.

## HTTP demo endpoints

`cmd/coresrv` mounts four routes on `http.ServeMux` and caps request bodies at 1 MiB (`maxBody`):

- `GET /healthz`: returns `204 No Content`.
- `GET /catalogue`: returns `demo/catalogue.json` as `application/json`.
- `POST /validate`: validates `{ "body", "points" }` with `outline.Check` and returns `200 {"ok":true}` or `422` with `{ "code", "message", "zone" }`.
- `POST /plans/{format}`: parses a GuitarHub document JSON body, compiles a `plans.Plan`, and streams `pdf`, `dxf`, `svg`, or `bom` output.
