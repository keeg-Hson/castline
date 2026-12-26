# Castline build and verification

## Offline reassessment command

From the repository root with Python 3.11 or later, run `python3 -B -m unittest discover -s cmd/reassess -v`. No Go build or external dependencies are required. On 2026-12-26 all eight fixture tests passed with Python 3.12.16, including a command-line JSON check. A real lab export and ARTEX interoperability remain unverified. See the [input requirements](../cmd/reassess/README.md).

## Current verified build · Inventory v0.7.0-rc.1

On 2026-12-24 the repository owner ran the full inventory release check on Fedora Linux amd64 at `f12e0a7` with Go 1.26.11. Module verification, vet, 56 race-enabled Go tests, five Python recovery tests, Chromium and the archive checksum passed. The resulting file was `docs/inventory/dist/castline-inventory-v0.7.0-rc.1-linux-amd64.tar.gz`.

This is a locally verified candidate. It does not establish publication, deployment, a working checkpoint or an ARTEX connection. See the [root prototype review](architecture.md), [project roadmap](ROADMAP.md) and [test coverage](../test/e2e/README.md).

## Reproduce the standalone checks

Start in the repository root. Install Go 1.22 or later, GCC, Python 3 with SQLite and venv support, Bash, tar and GNU coreutils. The full browser run also needs Chromium system dependencies.

```bash
cd docs/inventory
export CGO_ENABLED=1 GOWORK=off
bash release.sh check
```

The fast check downloads and verifies modules, runs vet and the Go race suite, then runs the Python recovery tests. It stops before the browser and packaging stages.

For a first full build, continue in the same directory.

```bash
python3 -m venv "$HOME/.venvs/castline-inventory"
source "$HOME/.venvs/castline-inventory/bin/activate"
python3 -m pip install playwright==1.62.0
python3 -m playwright install chromium
bash release.sh
```

On later runs activate the environment and run `bash release.sh`. The script repeats the fast checks, builds the dashboard, runs Chromium against disposable accounts and writes the archive and its checksum to `dist/`. A successful run ends with the verified archive path. A failed run may leave an older artifact in that directory.

Use the [inventory guide](inventory/README.md#test-and-package-from-source) for checksum verification and extraction. The [inventory workflow](../.github/workflows/inventory-example.yml) is separate from the owner-reported results here.

## Full inventory verification history

| Candidate | Tested commit | Go tests | Additional evidence |
| --- | --- | ---: | --- |
| v0.1.0-rc.1 | `4ea7b22` | 31 | Initial Chromium lifecycle and archive |
| v0.2.0-rc.4 | `1fb6bfb` | 40 | Recovery, interrupted approval, restored sign-in |
| v0.3.0-rc.1 | `6c8dc83` | 44 | Optional OT details across restart and restore |
| v0.4.0-rc.1 | `dce40df` | 47 | Filters, reviewed edits and maintenance reminders |
| v0.5.0-rc.1 | `a31b084` | 51 | Software and hardware with independent OT fields |
| v0.6.0-rc.1 | `f49f9c3` | 51 | Local report selection, clearing and revocation |
| v0.7.0-rc.1 | `f12e0a7` | 56 | CSV and JSON transfers, duplicate rejection and batch approval |

The first rc.4 browser run at `e2eb027` failed because an active search hid a saved record after a lost approval response. The rerun at `1fb6bfb` passed. Each full run from v0.2.0-rc.4 onward also passed five Python recovery tests and verified the Linux archive checksum.

## Earlier standalone examples

The original offline SQLite exercise used `python3 docs/test_inventory.py` from the repository root. The standalone Go prompt uses `go run ./cmd/review` from `docs/inventory` and removes its temporary data on exit. The current release script covers the dashboard separately. For manual checks see the [demo exercise](inventory/README.md#check-the-demo) and [recovery drill](inventory/README.md#back-up-and-restore).

## Documentation checklist

When behavior changes, check the [inventory guide](inventory/README.md), [inventory milestones](inventory/ROADMAP.md), [architecture](../ARCHITECTURE.md), [runbook](runbook.md), [threat model](threat-model.md) and [test notes](../test/e2e/README.md). Record the exact version, commit, environment and checks. Keep proposed work in the [project roadmap](ROADMAP.md).

## Historical notes through v0.2.0

Pending results below describe the state at the time of each check. See the full verification table above for later outcomes.

Keep each commit limited to one file. Review the diff and verify the GitHub author and committer for each commit. Run the relevant checks after each change and repeat the complete local demo at the end of each milestone.

| Date | Snapshot | Check | Result |
| --- | --- | --- | --- |
| 2026-12-23 | `5bd53d5` | Source review | API health route and storage interface confirmed |
| 2026-12-23 | `5bd53d5` | Compilation, tests and local HTTP check | Go toolchain unavailable at that review |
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
