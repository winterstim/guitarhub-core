# ADR 0004: Stdlib HTTP demo server in a distroless container

Status: accepted

## Context

`guitarhub-core` ships a runnable demo server (`cmd/coresrv`) so anyone cloning the repo can test outline validation and plan generation with two commands (`docker compose up` and `curl`). A third-party web framework or fat base image adds dependencies and security surface to a small stateless service.

## Decision

Build `cmd/coresrv` on Go 1.27's standard library `net/http` (`http.ServeMux` with method+path routing) and `log/slog` JSON logging, and package it with a multi-stage `Dockerfile`:

- Bound every request body to 1 MiB (`maxBody = 1 << 20`) via `http.MaxBytesReader`, enforce explicit server timeouts (`ReadHeaderTimeout` 5s, `ReadTimeout` 10s, `WriteTimeout` 30s, `IdleTimeout` 60s), and handle `SIGINT`/`SIGTERM` with a 10s graceful shutdown.
- Return one uniform JSON error struct (`code`, `message`, optional `zone`) across handlers.
- Compile statically with `CGO_ENABLED=0 go build -trimpath` and run as `nonroot` on `gcr.io/distroless/static-debian12:nonroot`.

## Consequences

- `go.mod` holds zero runtime HTTP framework dependencies for `cmd/coresrv` (all third-party modules in `go.mod` are linter/vulnerability tools under `tool (...)`).
- The final image has no shell or package manager, reducing vulnerability scanner findings.
- Features needed by a multi-tenant SaaS API (auth, CORS policy, Postgres pooling) stay in `guitarhub-api` outside `guitarhub-core`.
