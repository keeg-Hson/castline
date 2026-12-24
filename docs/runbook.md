# Local runbook

## Standalone inventory

Follow the [prerequisites](BUILD.md#reproduce-the-standalone-checks). From the repository root run the checks, then start saved mode if they pass.

```sh
cd docs/inventory
export CGO_ENABLED=1 GOWORK=off
bash release.sh check && go run ./cmd/dashboard -port 0 -data-dir "$HOME/.local/share/castline-inventory"
```

Open the URL printed after `Dashboard` by this launch. To check responsiveness, append `healthz` to its trailing slash. If a fixed port is already in use, startup fails. The page on that port belongs to another process. Do not enter inventory keys there.

Save both account keys privately when first printed. Open the Dashboard URL and sign in with the Cedar or Birch key. Confirm **Saved locally** before adding fictional records. To test a restart, press Ctrl+C, repeat the last command, open the new dashboard URL and sign in with the same key. For an expired session, sign in again. After an interrupted change, wait for the automatic inventory refresh and check history before retrying. Omitting `-data-dir` starts a disposable demo. See [backup, restore and troubleshooting](inventory/README.md) and [release verification](BUILD.md).

## Choosing a mode

Use `go run ./cmd/dashboard -port 0` from `docs/inventory` for a temporary session. Ctrl+C ends the process and removes temporary records. Ctrl+Z suspends the process and can leave the page waiting indefinitely. Use `jobs -l` and resume the appropriate stopped job in its original shell.

## Recovery and files

Stop the dashboard and follow the [recovery drill](inventory/README.md#back-up-and-restore) before testing an upgrade. Restore to a fresh folder. Check each account's records and history before relying on the copy.

CSV and JSON files contain active records and their full metadata. They omit account history and sign-in information. For duplicate IDs, review the source file and the account's registered and revoked items. An interrupted import should be checked against history before another attempt.

## Root prototype

There is no supported device enrollment or ARTEX deployment procedure. A local health response only demonstrates HTTP responsiveness. See the [implementation review](architecture.md).
