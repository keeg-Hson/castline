# CLAUDE.md

## Layout

Go module root is the repo root. Binaries in `cmd/`, one dir each.
`anchor-api`, `anchorctl`, `graph-mirror` run on our side;
`anchor-client` and `anchor-sensor` ship to the other side.

## Build

    go mod tidy && go vet ./... && go test ./...
    make sensor      # linux/amd64, CGO off, stripped
    make mirror

`go` commands always run from the repo root.

## Hard rules

- `cmd/anchor-sensor` must not import `internal/store` or `database/sql`.
  CI enforces it. The sensor ships to a box with no database.
- `/proc` parsing lives in `internal/netinfo` and nowhere else. It takes a
  line of text and returns a value, no file access, so tests use captured
  fixtures. Do not read files from netinfo.
- Passive collectors never touch the wire. Only `probe.go` dials, and only
  after a scope check. A failed scope check is a no.
- The browser is a display, never the record. Anything that must survive a
  closed tab is written server-side.
- `eng/` is engagement output, not source. Never commit it.
- No `pkg/`, no `utils/`. Shared code goes in a named `internal/` package.

## Conventions

- Errors wrap with `%w`. Sentinel errors live beside the package that
  returns them.
- Every collector returns `[]Asset` and registers in `recon.Passive()` or
  `recon.Active()`.
- Commits are one package or one concern each.

## Reference

`ARCHITECTURE.md`, `docs/runbook.md`.
