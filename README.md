# castline

<img width="1312" height="1199" alt="CASTLINE2" src="https://github.com/user-attachments/assets/2e7aae41-df31-4d95-b889-4535737f925b" />

Single-use enrollment links that turn a recipient's machine into a named,
revocable checkpoint, and feed the result into ARTEX.

Go module root is the repo root. Everything below runs from here.

## Build

    go mod tidy
    make sensor        # linux/amd64, static
    make client
    make mirror

## Layout

    cmd/anchor-api      our side: mint, enroll, relay, log sink
    cmd/anchorctl       operator CLI
    cmd/graph-mirror    pulls ARTEX state out over the checkpoint
    cmd/anchor-client   ships to the other side
    cmd/anchor-sensor   ships to the other side
    internal/           private packages
    web/lure/           pretext pages, embedded

## Status

Implemented: `netinfo`, `artex` (MCP + REST), `scope`, `recon`,
`anchor-sensor`, `graph-mirror`.
Stubbed: `anchor-api` handlers, `enroll`, `tunnel`, `relay`, `store`,
`anchor-client`, dashboard.

## Rule

`anchor-sensor` must not depend on `internal/store` or `database/sql`.
CI fails if it does.

## Runbook

`docs/runbook.md`.
