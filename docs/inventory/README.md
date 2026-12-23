# Castline Inventory · v0.2.0-rc.1

A standalone local demonstration for fictional equipment. Review a label, approve it, revoke the registration and inspect the account history. The only server address is 127.0.0.1. This module does not use the main Castline application.

[Roadmap and planned OT inventory integration](ROADMAP.md)

## Choose a storage mode

| Launch option | After shutdown | After a restart |
| --- | --- | --- |
| No flag | Temporary databases are removed | Empty accounts and new links |
| `-data-dir` | Records and history stay in the chosen folder | Reuse that folder with new links |

**Verification status for v0.2.0-rc.1** — All 34 Go tests passed on Fedora. Full browser restart and archive verification are pending. For the current source, follow the checkout instructions below.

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

## Keep records across restarts

The default command above still uses temporary storage. For saved mode on Fedora, run these commands from the repository root after updating your checkout.

```sh
cd docs/inventory
export CGO_ENABLED=1 GOWORK=off
go run ./cmd/dashboard -data-dir "$HOME/.local/share/castline-inventory"
```

From an extracted v0.2.0-rc.1 archive use `./dashboard -data-dir "$HOME/.local/share/castline-inventory"`. The v0.1.0 binary does not support this flag.

Check for **Saved locally** above the Inventory heading. Use the two-account test above with a new directory. Stop with Ctrl+C and repeat the same command with the same folder. Use the newly printed links. Cedar should still show its revoked radio and two events. Birch should show its registered radio and one event. Previous links cannot sign in to the new process. Unapproved previews are discarded.

Use a new directory or an empty private directory outside the repository. The dashboard creates it with mode 0700 and creates cedar.sqlite and birch.sqlite with mode 0600. The files contain unencrypted fictional inventory records and history. Anyone who can read those files or launch the dashboard against them has access to both accounts. This is a local demonstration with temporary links, not permanent user authentication.

Use one dashboard at a time per directory. To back up saved mode, stop the dashboard and copy the entire private folder to a separate protected location. To test a restore, copy the backup to a new private directory and start with that path. Check both histories before relying on the copy. Keep both account files together. If the folder is incomplete or the owner check fails, leave the original intact and restore a known good copy. Do not rename one account file to the other.

## Stop, reset and recover

Press Ctrl+C in the server terminal. In temporary mode, normal shutdown removes both temporary databases, including their history. Reloading the browser preserves records while the process is running. Restarting temporary mode creates new keys and empty accounts. There is no backup or restore for these disposable records. Never enter real device data.

If the page keeps loading, check whether the terminal job is stopped. Run `jobs -l` in that shell and use `fg` for the stopped dashboard job. Ctrl+Z suspends the process. Ctrl+C stops it. Each launch can choose a different port, so always use the newest links.

If a request fails, refresh to check the current state before repeating it. For an expired session, stop the demo and start a new one. For a missing link, reopen the complete link from the running terminal. An interrupted process may leave a temporary inventory-dashboard-* directory. It is not reused on restart.

## Test and package from source

From docs/inventory, run `bash release.sh check` to verify modules, run vet and execute all 34 Go tests with the race detector. The root module skips this nested module.

The full Linux check also needs Python 3, Playwright, Chromium, tar and GNU coreutils. Use a virtual environment outside the checkout:

```sh
python3 -m venv "$HOME/.venvs/castline-inventory"
source "$HOME/.venvs/castline-inventory/bin/activate"
python3 -m pip install playwright==1.62.0
python3 -m playwright install chromium
bash release.sh
```

On a supported runner with Chromium dependencies installed, the script builds just the dashboard and runs the browser checks against that binary in temporary and saved modes, including an actual process restart. Successful runs write a versioned archive and a SHA-256 checksum in dist/. For Linux amd64:

```sh
cd dist
sha256sum -c castline-inventory-v0.2.0-rc.1-linux-amd64.tar.gz.sha256
tar -xzf castline-inventory-v0.2.0-rc.1-linux-amd64.tar.gz
cd castline-inventory-v0.2.0-rc.1-linux-amd64
./dashboard
```

The script creates no tag or public release. Verify the checksum before extraction and use the archive from the intended build.
