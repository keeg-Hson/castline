# Castline device inventory MVP

The first demo uses a local server and synthetic device records. A signed-in owner can approve a device, see it after a restart, revoke its registration and review the history. The demo needs no access to another machine.

## Baseline review · 2026-12-23

Reviewed snapshot `5bd53d5`. The Go module lives at the repository root. The API entry point registers `GET /healthz` on loopback port 8080 and delegates other paths to the web handler. The health response only shows that the HTTP server responds. It does not check persistence.

`internal/store/store.go` declares a single event-writing method. The interface provides no way to read a device back or check its registration status. Start with a local persistence test using a temporary database and a fictional device.

The full API build and runtime check remain unverified. The review workspace lacked the Go compiler and no workflow run was returned for the reviewed commit.

## Build and verify the local inventory API

Use a clean checkout, Go 1.22 or a compatible newer toolchain, GNU Make and curl. Run from the repository root. Check the dependency diff before committing any module changes.

```sh
git status --short
go version
make --version
go mod tidy
git diff -- go.mod go.sum
git status --short
go mod verify
go vet ./internal/store ./cmd/anchor-api
go test -count=1 ./internal/store ./cmd/anchor-api
make api
./dist/anchor-api
```

In a second terminal, run the following smoke test.

```sh
curl -fsS --max-time 5 http://127.0.0.1:8080/healthz
```

Expect HTTP 200 and the text `ok`. Stop the server with Ctrl+C. A package reporting `[no test files]` has no test coverage. Record the commit, Go version, test results and smoke test result below after each milestone. The API target builds only the local server. The other binaries are outside this demo.

## Milestones and acceptance checks

1. **Baseline** — Run the checks above and record any failures before changing application code.
2. **Persistence** — Save a fictional device, close and reopen the store, then read back the same ID and status. Reject duplicates. Test with a temporary database.
3. **Access control** — Require sign-in. Verify that a second account cannot list, change or revoke the first account's devices.
4. **Registration** — Show the exact fields to be stored. Test approval, cancellation and repeated submission. Cancellation must leave no device record.
5. **Inventory** — Display the owner's devices and their status. Test empty, populated and error states.
6. **Revocation and history** — Revoke a registration and verify it remains revoked after restart. Record the actor, action and time without storing secrets.
7. **Release check** — Repeat the complete demo from a fresh database, verify account isolation and document local setup, backup and recovery.

## Offline SQLite example

From the repository root, run the example with Python 3 and its standard sqlite3 module.

```sh
python3 docs/test_inventory.py
```

Expect five tests and a final `OK`. Each test creates a temporary database and removes it at teardown. The checks cover reopening a file, duplicate rejection, missing IDs, renaming and deletion, and rollback after invalid input. The example reads no device data and starts no service.

This verifies the example schema only. The Go store still needs its own implementation and tests. Reopening a database connection does not exercise an API restart.

## Change history

Keep each commit limited to one file. Review the diff and verify the GitHub author and committer for each commit. Run the relevant checks after each change and repeat the complete local demo at the end of each milestone.

| Date | Snapshot | Check | Result |
| --- | --- | --- | --- |
| 2026-12-23 | `5bd53d5` | Source review | API health route and storage interface confirmed |
| 2026-12-23 | `5bd53d5` | Compilation, tests and local HTTP check | Pending Go toolchain |
| 2026-12-23 | Fedora checkout | Owner ran go test and go vet for internal/store and cmd/anchor-api | Both packages compiled, no test files, no vet diagnostics |
| 2026-12-23 | `bc9d098` | Offline example with SQLite 3.55.0 | 5 of 5 passed |
