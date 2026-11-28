# ADR 0003: Zero-dependency ASCII DXF renderer supporting R12 and 2000

Status: accepted

## Context

Luthiers and CNC shops import CAD files into different CAM tools (Vectric VCarve, Autodesk Fusion, and older routers). Pulling in an external CAD library in Go risks CGO dependencies, unmaintained bindings, or non-deterministic output across golden tests.

## Decision

Implement a pure-Go ASCII DXF writer in `plans/render/dxf.go` using only the Go standard library:

- Emit deterministic ASCII DXF with millimetre units and datum-shifted coordinates.
- Support both AutoCAD R12 (`AC1009`, using `POLYLINE`, `VERTEX`, and `SEQEND` entities) as the default for broad CAM compatibility, and AutoCAD 2000 (`AC1015`, using `LWPOLYLINE` entities) via `DXFVersion2000`.
- Support configurable layer-naming conventions (`generic`, `vcarve`, `fusion`) via `DXFOptions.LayerStyle`.
- Pin outputs against checked-in golden fixtures in `plans/testdata/golden/`.

## Consequences

- Zero external runtime or CGO dependencies, keeping `CGO_ENABLED=0` static builds simple.
- Output files are byte-deterministic and diffable in git.
- Advanced DXF entities beyond polylines, circles, lines, and text (such as 3D meshes or binary DXF) are out of scope unless added explicitly to `plans/render/dxf.go`.
