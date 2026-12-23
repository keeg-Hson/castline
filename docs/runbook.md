# Local runbook

## Standalone inventory

From the repository root, run the checks and start the dashboard with saved mode enabled.

```sh
cd docs/inventory
export CGO_ENABLED=1 GOWORK=off
bash release.sh check
go run ./cmd/dashboard -port 0 -data-dir "$HOME/.local/share/castline-inventory"
```

Open the URL printed after `Dashboard` by this launch. To check responsiveness, append `healthz` to its trailing slash. If a fixed port is already in use, startup fails. The page on that port belongs to another process. Do not enter inventory keys there.

Save both account keys privately when first printed. Open the Dashboard URL and sign in with the Cedar or Birch key. Confirm **Saved locally** before adding fictional records. To test a restart, press Ctrl+C, repeat the last command, open the new dashboard URL and sign in with the same key. For an expired session, sign in again. After an interrupted change, wait for the automatic inventory refresh and check history before retrying. Omitting `-data-dir` starts a disposable demo. See [backup, restore and troubleshooting](inventory/README.md) and [release verification](BUILD.md).

## Main application

1. Run `make`.
2. Start `bin/anchor-api` and visit http://127.0.0.1:8080/dashboard/.
3. Run `bin/anchor-sensor -consent` to print local inventory.
4. Run `bin/anchorctl mint` to demonstrate token generation; the token is not registered anywhere.
5. Stop the API with Ctrl-C. There are no enrolled devices to revoke.
