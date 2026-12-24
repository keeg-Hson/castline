# Castline device inventory MVP

The standalone dashboard uses a local server and fictional records. A demo account can approve an item, reload the page, revoke its registration and review the history. By default, stopping the server removes the temporary databases. Saved mode keeps the two account files and their history in a private folder.

## Current work · v0.2.0-rc.4

**Current verification** — All 40 race-enabled Go tests passed on Fedora for rc.3. Five offline recovery tests passed for rc.4. The full rc.4 Go, Chromium and archive checks are pending.

Start the standalone dashboard from the repository root with saved mode enabled:

```sh
cd docs/inventory
export CGO_ENABLED=1 GOWORK=off
go run ./cmd/dashboard -port 0 -data-dir "$HOME/.local/share/castline-inventory"
```

Save the two private Castline keys when first printed. Open the Dashboard URL and sign in with one key. Check for **Saved locally**. Sign out and verify the form returns. Stop with Ctrl+C and repeat the last command to reopen the inventory. Use the same key at the address printed on restart. Browser sessions and pending previews expire with the process. Omitting `-data-dir` creates a temporary demo. Use `-port 0` for automatic port selection. Append `/healthz` to the printed dashboard origin to check HTTP responsiveness. See the [inventory guide](inventory/README.md) for backup and restore instructions.

The [roadmap](inventory/ROADMAP.md) schedules operational technology (OT) inventory integration after the local storage work. The first OT milestone will extend the same account-scoped records with optional equipment, firmware, zone, criticality and maintenance information from offline sources.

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

The Python example checks the schema independently. The standalone Go module has its own SQLite tests. The browser check restarts the compiled dashboard.

## Standalone Go inventory

**Standalone persistence milestone complete.** The Fedora run verified the five scenarios below on 2026-12-23. The reopen test closes and reopens a SQLite file within one process.

Use Go 1.22 or newer, CGO and a C compiler. On Fedora, install GCC with `sudo dnf install gcc` if missing. The first run downloads the pinned SQLite driver. SQLite itself is bundled with the driver.

From the repository root, run the following in a subshell so the current directory stays unchanged.

```sh
(
  set -e
  cd docs/inventory
  export CGO_ENABLED=1 GOWORK=off
  go mod download
  go mod verify
  go test -mod=readonly -count=1 -v ./...
  go vet -mod=readonly ./...
)
```

Look for 40 passing tests (five persistence, three saved-mode, six access, seven registration, four history, one terminal prompt and fourteen dashboard checks), a final `ok` and no vet diagnostics. Tests create temporary files and exercise reopening, duplicate IDs, missing records, rename and delete, and atomic rollback. The example only accepts IDs such as `demo-01`. The HTTP integration tests use loopback and require no external service.

The example is a nested module. A root-level Go test run skips it. The inventory workflow checks this module on pushes to main that change the example or the workflow. The application store and API restart checks remain separate.

## Offline account isolation

**Offline access tests complete.** All six access checks and five persistence checks passed on Fedora on 2026-12-23.

The trusted demo host creates two independent keys with `NewDemoKey` and supplies them to `OpenDemo` with a private directory. Retain the same keys to reopen the same inventories. The tests keep their keys in memory and use disposable directories. No key is checked into the repository.

Each key selects a separate SQLite file. A successful `SignIn` returns a session for one account. Only the latest session for that account is valid. Logout, closing the demo or reaching 15 minutes ends access. The tests advance a clock without waiting in real time.

From `docs/inventory`, run just the six new checks using this command.

```sh
CGO_ENABLED=1 GOWORK=off go test -count=1 -v -run '^TestAccess' ./...
```

The tests cover unknown credentials, invalid setup, cross-account access including shared record IDs, logout and replacement, expiry and reopening with the keys in reverse order. These checks exercise the in-process session interface. Anyone with direct file access can bypass it. The saved dashboard adds a separate local sign-in screen. It cannot prevent direct access to SQLite files. Deleting a fictional label is separate from registration revocation.

## Review a fictional record

**Standalone registration checks complete.** The Fedora run passed all 19 tests, including cancellation and concurrent approval. Manual approval saved one fictional record in the temporary inventory.

From the repository root, run the disposable terminal demo twice.

```sh
cd docs/inventory
export CGO_ENABLED=1 GOWORK=off
go run ./cmd/review
go run ./cmd/review
go test -race -count=1 -v ./...
go vet ./...
```

The prompt displays the ID `demo-01` and the label `Studio tablet`. Press Enter on the first run and expect `Records saved: 0`. Type exactly `APPROVE` on the second run and expect `Records saved: 1`. Each run generates local demo keys and removes its temporary inventory on normal exit. No real device information is read.

A session calls `Review` to create an in-memory draft, then `Preview` to read a copy of its fields. Only that session can approve or cancel the draft. Cancellation leaves the database unchanged. After preview, an approval attempt consumes the draft even if the ID already exists. Expiration and replacement invalidate the originating session. The low-level storage tests still call `Inventory.Add` directly.

The terminal command provides the user prompt. The session API enforces call order but cannot establish that a human read the preview. This example is independent of the application API.

## Local inventory dashboard

From the repository root on Fedora, run the following commands.

```sh
cd docs/inventory
export CGO_ENABLED=1 GOWORK=off
go test -race -count=1 -v ./...
go vet ./...
go run ./cmd/dashboard
```

The server binds to a free port on 127.0.0.1. In temporary mode it prints two private account links, Cedar and Birch. Open each complete link in a separate tab on the same computer. Each link grants access to that demo account for 15 minutes from startup. Keep links out of screenshots and shared logs. The page stores the key in tab session storage for reloads and removes it from the address bar.

1. In Cedar, choose **Registered**. The initial inventory should be empty.
2. Select **Samples**, search for **Studio tablet**, then select **Review** and **Cancel**. Verify that the registered count stays at zero.
3. Review the same item again and select **Approve**. Refresh the page. Cedar should have one registered record. In Birch the tablet should still be an unsaved sample.
4. Use **New record** for a fictional item such as `demo-07`, **Desk radio**. Preview its fields before approving. Try the ID again to check the duplicate warning.
5. Open the base URL without its fragment in a fresh private window to check the missing-link message.

The six samples are suggestions. These instructions exercise default temporary storage. Only one preview is active per account. A later preview invalidates the previous one. Ctrl+C stops the server and removes both temporary inventories. Restarting creates fresh demo accounts. The server has no connection to the main application.

## Revocation and account history

Use the local dashboard instructions above. This check only changes the status of a fictional record. No physical device is contacted.

1. In Cedar, approve **Studio tablet**. Open **Account history** and verify one **Registered** event with the item name, ID and local time.
2. Choose **Registered → View → Revoke…** and check the item and account. Select **Cancel**. The record should remain registered and history should stay unchanged.
3. Repeat the review and choose **Confirm revocation**. The dashboard should select **Revoked**. The record should disappear from **Registered** and remain visible in **All**.
4. Refresh and open the revoked item. Both timestamps should be visible. Account history should list **Revoked** above **Registered**. The ID remains reserved and no further revoke action is available.
5. Open Birch separately. Cedar's events should be absent. Approving the same ID in Birch should leave Cedar's record revoked.

A confirmation applies to the reviewed record only. A new preview replaces the previous one in that account. The dashboard uses the account as the actor. Its SQLite history records the item ID, label, action and UTC time, without session keys. The browser formats times locally. Pre-existing records with unknown registration times are marked **Imported**. History survives page reloads and reopening the same database. Closing the temporary dashboard with Ctrl+C removes the database and its history.

## Standalone inventory release candidates

**v0.1.0-rc.1 verified on Fedora Linux amd64.** The full local release run passed all 31 race-enabled Go tests, vet, Chromium lifecycle and account isolation checks, shutdown cleanup and archive checksum verification. The resulting standalone candidate is `inventory/dist/castline-inventory-v0.1.0-rc.1-linux-amd64.tar.gz` relative to this guide. The local build did not publish a GitHub release.

The [installation and release guide](inventory/README.md) now covers `v0.2.0-rc.4`. From `docs/inventory`, run `bash release.sh check` for module verification, vet, 40 race-enabled Go tests and five Python 3 SQLite recovery tests. The full `bash release.sh` also runs the compiled dashboard in separate desktop and mobile Chromium contexts. It checks registration, cancellation, same-ID isolation, revocation, history, temporary cleanup, invalid key rejection, sign-out, session countdown, dropped response recovery and saved-mode restart on the same port and restored account histories before creating the Linux archive and checksum.

The [inventory workflow](../.github/workflows/inventory-example.yml) runs on relevant pushes to main or manual dispatch. Successful builds retain a candidate for seven days. The workflow does not tag or publish a release. A candidate is unverified until a successful run is recorded.

## Documentation checklist

When changing the standalone inventory, update the [user guide](inventory/README.md) for changed behavior, the [roadmap](inventory/ROADMAP.md) for milestone changes and this log for verification results. Review the [architecture index](../ARCHITECTURE.md), [runbook](runbook.md), [threat model](threat-model.md) and [test notes](../test/e2e/README.md) when their scope changes. Keep historical results tied to the tested version. Record Go checks separately from full browser and archive verification.

## Change history

Keep each commit limited to one file. Review the diff and verify the GitHub author and committer for each commit. Run the relevant checks after each change and repeat the complete local demo at the end of each milestone.

| Date | Snapshot | Check | Result |
| --- | --- | --- | --- |
| 2026-12-23 | `5bd53d5` | Source review | API health route and storage interface confirmed |
| 2026-12-23 | `5bd53d5` | Compilation, tests and local HTTP check | Pending Go toolchain |
| 2026-12-23 | Fedora checkout | Owner ran go test and go vet for internal/store and cmd/anchor-api | Both packages compiled, no test files, no vet diagnostics |
| 2026-12-23 | `bc9d098` | Offline example with SQLite 3.55.0 | 5 of 5 passed |
| 2026-12-23 | `bc9d098` | Owner reran Python example on Fedora | 5 of 5 passed |
| 2026-12-23 | `c028e1c` | Python scenarios using the Go example's table definition | 5 of 5 passed, native Go run pending |
| 2026-12-23 | Fedora checkout | Owner ran `go mod verify`, `go test -v -count=1 ./...` and `go vet ./...` in `docs/inventory` | Modules verified, 5 of 5 Go tests passed in 0.008s, no vet diagnostics |
| 2026-12-23 | `6573d36` | Six offline access checks added | Tests passed on Fedora (see below), separate vet result unconfirmed |
| 2026-12-23 | Fedora checkout | Owner ran the standalone Go inventory suite | 11 of 11 passed in 0.017s |
| 2026-12-23 | `b8e050d` | Offline registration and terminal review added | Verified on Fedora at `325b210` below |
| 2026-12-23 | `325b210` | Fedora Go suite | 18 inventory tests passed in 1.049s and 1 terminal prompt test passed in 1.023s |
| 2026-12-23 | `325b210` | Manual terminal review on Fedora | Entering `APPROVE` for `demo-01` (Studio tablet) returned `Records saved: 1` |
| 2026-12-23 | `31f6c3a` | Standalone dashboard | Client logic passed in Node with mock responses. Desktop rendering verified below. Full 23-test Go suite pending. |
| 2026-12-23 | Fedora desktop | Local dashboard screenshot review | Cedar shows 0 registered and 6 samples. New record opens with ID 07 and the item name field focused. Approval and account separation still need browser verification. |
| 2026-12-23 | `c3a2287` | Standalone revocation and account history | SQLite checks and simulated client checks passed. Native 29-test suite and manual dashboard verification pending. |
| 2026-12-23 | Fedora desktop | Birch browser review and approval | `test item` (`demo-07`) appeared under Registered. Account history showed one registration at 17:51:09 local time. Revocation, cross-account checks and the 29-test run remain unverified. |
| 2026-12-23 | Fedora desktop | Revocation verified in a separate dashboard run | `test123` (`demo-07`) registered at 17:58:13 and revoked at 17:58:53 local time. The Revoked filter showed the item, counts changed to 0 registered and 1 revoked, and both events remained visible. Cross-account browser verification and the 29-test run remain pending. |
| 2026-12-23 | `6a2efe8` | Inventory v0.1.0-rc.1 preparation | SQLite checks, simulated client checks, workflow YAML parsing and script syntax passed. Go and Chromium unavailable locally. No CI result or verified binary yet. |
| 2026-12-23 | `4ea7b22` | Fedora Linux amd64, `go1.26.11-X:nodwarf5`, `bash release.sh check` | Modules verified and vet passed. All 31 race-enabled tests passed (22 inventory, 8 dashboard, 1 review). Check mode stops before Chromium and packaging. |
| 2026-12-23 | Fedora Linux amd64 | Full `bash release.sh` run with Go 1.26.11 and Playwright 1.62.0 | All 31 tests passed. Playwright used the Ubuntu 24.04 fallback Chromium build. Browser lifecycle, isolation and cleanup passed. The generated v0.1.0-rc.1 archive passed its SHA-256 check. |
| 2026-12-23 | `068fa81` | v0.2.0-rc.1 local storage | SQLite reopen checks for two owners and simulated dashboard checks passed. Go and Chromium restart checks pending. OT inventory remains planned. |
| 2026-12-23 | Fedora Linux amd64 | v0.2.0-rc.1, Go 1.26.11, `bash release.sh check` | Modules and vet passed. All 34 race-enabled tests passed (25 inventory, 8 dashboard, 1 review). Saved-mode tests covered restart, missing or swapped files, shared files, symlinks and directory permissions. Owner reported the dashboard looked good. |
| 2026-12-23 | `de51232` | Saved inventory sign-in, v0.2.0-rc.2 | Simulated client checks passed for temporary mode, rejected keys, sign-in and clearing tab data on logout. Browser test script compiled. Go and Chromium runs pending. |
| 2026-12-23 | `243eb31` | Standalone inventory v0.2.0-rc.3 | Simulated timeout after approval in both modes. The client read the inventory without resending the approval. Countdown and warning checks passed in simulation. Native Go and Chromium results pending. |
| 2026-12-23 | `1c11f29` | Fedora Linux amd64, Go 1.26.11 | Module verification, vet and 40 race-enabled tests passed. The separate launch on 8787 exited because the port was occupied. Use automatic port selection. |
| 2026-12-23 | Fedora | Fixed port | Saved sign-in opened on 8790. Use `-port 0` if occupied. |
| 2026-12-23 | Standalone inventory v0.2.0-rc.4 | Offline recovery | Five Python tests passed with fictional SQLite fixtures. Both CLI operations and all three manifest entries verified. Shell syntax and browser script compilation passed. Full release check pending. |
