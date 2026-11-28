# ADR 0002: Single source of keep-out rules in `outline`

Status: accepted

## Context

Both the HTTP outline validator (`cmd/coresrv` `/validate`) and the CNC plan compiler (`plans.Generate`) must agree on whether a body outline clears hardware zones and avoids self-intersection. Earlier copies risked duplicating polygon-containment and segment-intersection math inside `plans/`.

## Decision

Make `outline` the single Go package owning hardware keep-out zones, polygon ray casting, segment-rectangle clipping (Liang-Barsky), segment-circle distance checks, and stable machine-readable error codes (`outline_too_few_points`, `outline_not_finite`, `outline_self_intersects`, `outline_enters_hardware`). `plans` imports `outline` directly (`plans/keepout.go`) and maps `outline.Error` into `plans.ValidationError` with matching codes. `cmd/coresrv` calls `outline.Check` directly for `/validate` and `plans.Generate` for `/plans/{format}`.

## Consequences

- Error codes and zone names returned by `/validate` and `/plans/{format}` come from the same geometry checks.
- Custom or experimental outlines that intentionally omit standard GuitarHub hardware layouts can opt out via `plans.Options{SkipDefaultKeepouts: true}` without modifying `outline`.
- `plans` remains coupled to `outline` and `spec` as internal Go module packages.
