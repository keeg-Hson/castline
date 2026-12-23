# Castline Inventory · v0.1.0-rc.1

A standalone local demonstration for fictional equipment. Review a label, approve it, revoke the registration and inspect the account history. The only server address is 127.0.0.1. This module does not use the main Castline application.

## Run on Fedora

For a packaged build, verify the archive with its accompanying checksum, extract it and run `./dashboard` inside the extracted directory. Use a build for your operating system and CPU.

For a source checkout, install Go 1.22 or newer, GCC and Git. From the repository root:

```sh
cd docs/inventory
export CGO_ENABLED=1 GOWORK=off
go mod download
go mod verify
go run ./cmd/dashboard
```

The terminal prints two private links valid for 15 minutes. Open the complete Cedar and Birch links in separate tabs on this computer. Anyone with a working link on the same computer can use that account. Keep links out of screenshots and logs. The page removes the key from the visible URL and keeps it in tab session storage for reloads.

## Check the demo

1. In Cedar, search for Studio tablet. Review it and cancel. The history should stay empty.
2. Choose **New record** and use ID 07 and name Cedar radio. Preview and approve.
3. In Birch, refresh and confirm zero registrations. Register Birch radio under the same ID.
4. In Cedar, choose **Registered → View → Revoke… → Confirm revocation**. Refresh both tabs.
5. Check that Cedar shows one revoked item and two history events. Birch should show one registered item and one event.

The ID stays reserved after revocation. Each account has one active preview. Starting another replaces it.

## Stop, reset and recover

Press Ctrl+C in the server terminal. Normal shutdown removes both temporary databases, including their history. Reloading the browser preserves records while the process is running. Restarting creates new keys and empty accounts. There is no backup or restore for these disposable records. Never enter real device data.

If a request fails, refresh to check the current state before repeating it. For an expired session, stop the demo and start a new one. For a missing link, reopen the complete link from the running terminal. An interrupted process may leave a temporary inventory-dashboard-* directory. It is not reused on restart.

## Test and package from source

From docs/inventory, run `bash release.sh check` to verify modules, run vet and execute all 31 Go tests with the race detector. The root module skips this nested module.

The full Linux check also needs Python 3, Playwright, Chromium, tar and GNU coreutils. Use a virtual environment outside the checkout:

```sh
python3 -m venv "$HOME/.venvs/castline-inventory"
source "$HOME/.venvs/castline-inventory/bin/activate"
python3 -m pip install playwright==1.62.0
python3 -m playwright install chromium
bash release.sh
```

On a supported runner with Chromium dependencies installed, the script builds just the dashboard and runs the browser checks against that binary. Successful runs write a versioned archive and a SHA-256 checksum in dist/. For Linux amd64:

```sh
cd dist
sha256sum -c castline-inventory-v0.1.0-rc.1-linux-amd64.tar.gz.sha256
tar -xzf castline-inventory-v0.1.0-rc.1-linux-amd64.tar.gz
cd castline-inventory-v0.1.0-rc.1-linux-amd64
./dashboard
```

The script creates no tag or public release. Verify the checksum before extraction and use the archive from the intended build.
