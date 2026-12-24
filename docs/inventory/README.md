# Castline Inventory · v0.7.0-rc.1

A standalone local demonstration for fictional equipment. Review a label, approve it, revoke the registration and inspect the account history. The only server address is 127.0.0.1. This module does not use the main Castline application.

[Inventory milestones](ROADMAP.md) · [Project roadmap](https://github.com/keeg-Hson/castline/blob/main/docs/ROADMAP.md) · [Build history](https://github.com/keeg-Hson/castline/blob/main/docs/BUILD.md)

**Optional OT details** — The local dashboard and SQLite inventory run entirely in software. You can register a fictional item with just its ID and name. Expand **OT details** to add manually entered operational technology metadata. The dashboard never connects to industrial equipment.

**Verified candidate · v0.7.0-rc.1** — On 2026-12-24, `bash release.sh` passed on Fedora Linux amd64 at `f12e0a7` with Go 1.26.11. Module verification, vet, 56 race-enabled Go tests, five recovery tests, Chromium checks and the archive checksum all passed.

**Previous verified candidate · v0.6.0-rc.1** — On 2026-12-24, `bash release.sh` passed on Fedora Linux amd64 at `f49f9c3` with Go 1.26.11. Module verification, vet, 51 race-enabled Go tests, five recovery tests, Chromium checks and the archive checksum all passed.

**Previous verified candidate · v0.5.0-rc.1** — The Fedora Linux amd64 run at `a31b084` passed module verification, vet, 51 Go tests, five recovery tests, Chromium and the archive checksum.

**Previous verified candidate · v0.4.0-rc.1** — On 2026-12-23, `bash release.sh` passed on Fedora Linux amd64 at `dce40df` with Go 1.26.11. Module verification, vet, 47 race-enabled Go tests, five recovery tests, Chromium and the archive checksum all passed.

**Previous verified candidate · v0.3.0-rc.1** — On 2026-12-23, `bash release.sh` passed on Fedora Linux amd64 at commit `6c8dc83` with Go 1.26.11. Module verification, vet, 44 race-enabled Go tests, five recovery tests, Chromium checks and the archive checksum all passed.

## Choose a storage mode

| Launch option | After shutdown | After a restart |
| --- | --- | --- |
| No flag | Temporary databases are removed | Empty accounts and new links |
| `-data-dir` | Records and history stay in the chosen folder | Use the same account keys at the new dashboard address |

**Previous verified baseline · v0.2.0-rc.4 on Fedora Linux amd64** — On 2026-12-23, `bash release.sh` passed at commit `1fb6bfb` with Go 1.26.11. Module verification, vet, 40 race-enabled Go tests and five offline recovery tests passed. Chromium confirmed recovery with active filters, account isolation, cleanup, restart and sign-in to the restored copy. The generated rc.4 archive passed its SHA-256 check.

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

In temporary mode the terminal prints two private links valid for 15 minutes. Open the complete Cedar and Birch links in separate tabs on this computer. Anyone with a working link on the same computer can use that account. Keep links out of screenshots and logs. The page removes the key from the visible URL and keeps it in tab session storage for reloads.

## Check the demo

1. In Cedar, search for Studio tablet. Review it and cancel. The history should stay empty.
2. Choose **New record** and use ID 07 and name Cedar radio. Preview and approve.
3. In Birch, refresh and confirm zero registrations. Register Birch radio under the same ID.
4. In Cedar, choose **Registered → View → Revoke… → Confirm revocation**. Refresh both tabs.
5. Check that Cedar shows one revoked item and two history events. Birch should show one registered item and one event.

The ID stays reserved after revocation. Each account has one active preview. Starting another replaces it.

## Reports and files

Expand **Reports & files** on the main inventory page. The summary and downloads cover every active registration in the signed-in account, regardless of search, status or OT filters. Reviews are sorted by date, with separate counts for overdue, today and the next 30 days. Select **Refresh** to recalculate after midnight.

**Download CSV** and **Download JSON** include complete asset and OT details, including asset tags, facility, zone and notes. The separate single-record preview does not control these downloads. Keep downloaded files private. Anyone with the file can read it after logout or revocation. Samples, revoked items, account keys, sessions and history are excluded. For recovery with history and sign-in data, use the [backup procedure](#back-up-and-restore).

### Test an import with fictional items

Start a fresh temporary demo. Save this example outside the checkout as `training.json`.

```json
[
  {
    "ID": "demo-08",
    "Label": "Training panel",
    "Asset": {"Kind": "Hardware", "Device": "Peripheral"},
    "OT": {"Class": "HMI", "NextReview": "2003-01-01"}
  },
  {
    "ID": "demo-09",
    "Label": "Studio planner",
    "Asset": {"Kind": "Software", "Version": "2.1"}
  }
]
```

1. In Cedar, choose the file and select **Review file**. Check the two proposed records and cancel. Confirm the account history is unchanged.
2. Select the file again, review the fields and choose **Approve import**. Expect two registrations, two history events and one overdue review.
3. Download both formats. Try importing the CSV into Cedar. Both IDs are reserved and the whole file should be rejected. Revocation keeps the ID reserved.
4. In an empty Birch account, review the exported CSV and approve only if you want a separate copy there. Verify that the two records retain their details. Account history starts fresh in Birch.

The dashboard reads UTF-8 files up to 512 KiB and accepts 1–100 new items. Review sends the file to the local loopback dashboard for validation. The server holds the preview in memory. Only approval writes records. A duplicate within the file, a reserved ID, invalid metadata or a conflict during approval prevents the entire batch from being saved. A new preview replaces the previous one. After an interrupted approval, check the refreshed inventory and history before trying again.

Use `demo-00` through `demo-99` and nonblank names. JSON uses an array of objects with `ID`, `Label` and optional `Asset` and `OT` objects. Omit `Asset` for General. Use the exported CSV header exactly, including the column order. Empty columns represent unspecified values. The CSV writer prefixes spreadsheet formula markers and leading apostrophes with an apostrophe, which the importer reverses. Prefer JSON for exact text preservation when using spreadsheet software.

## Preview a report locally

1. In temporary mode, register a fictional item. Choose **Registered → View → Preview report**.
2. The preview starts empty. Select **Asset type** and optionally **OT class** if the item has one. Only selected values should appear in the preview. Account details, history, tags, facility, zone and notes are excluded.
3. Choose **Clear selection**, then select **Item name**. Close with **Done** or Escape. Reopen the preview and check that nothing remains selected.
4. Return to the record and revoke it. Open **Revoked → View**. The item and its history remain available, and the preview button is gone.

The preview uses the last record loaded in this tab. Refresh first if another tab has made changes. The preview does not request device information, save selections, send a report, grant permission or add a history event. It closes on local session expiry. Registration and revocation apply only to inventory entries. The standalone demo has no machine enrollment, live monitoring or ARTEX connection.

## Try Software and Hardware

Choose **New record → Asset type**. The item name identifies the fictional application or device. Each type has its own optional fields.

| Type | Extra fields | Example |
| --- | --- | --- |
| General | None | Training kit |
| Software | Publisher, version, license type, lifecycle | Studio Planner, Example Studio, 2.1, Open source, Active |
| Hardware | Device type, manufacturer, hardware model, asset tag | Training panel, Peripheral, Demo Works, Panel 3, Bench-07 |

The license field records a category. Never enter a license key. These are manual inventory records. Approval, lifecycle changes and revocation affect only the local inventory. No software is installed, discovered or removed.

1. In Cedar, register the Software example with no OT fields. Approve it and check **Views & filters → Asset type → Software**. Search for **Example Studio**.
2. Clear filters. Register the Hardware example under a different ID, expand **OT details** and choose **HMI**. Approve it.
3. Choose **Hardware** and **OT only** together. The panel should appear. Choose **Software** and **Without OT** to see Studio Planner.
4. Open **View → Edit** on the panel. Switch to **Software** and preview. Confirm that the hardware fields show as cleared and HMI remains. Cancel, refresh and confirm that the hardware details remain.

The type filter applies to saved records. **General** includes earlier records regardless of whether they have OT details. Changing type replaces the previous type's fields on approval. The old values are visible in the preview only. OT fields stay independent. Search matches names, IDs and type-specific details.

## Try the OT fields

Use temporary mode for a first look. If you already registered 07, accept the next free ID.

1. In Cedar, select **New record**, enter **Training panel** and expand **OT details**.
2. Choose **HMI** and **High**. Try **Demo Works** as manufacturer, **Panel 3** as model, **1.2** as firmware, **Training hall** as facility and **Bench A** as zone.
3. Enter a last service date and a next review date on or after it. Add a short maintenance note. Each text field accepts up to 48 characters.
4. Choose **Preview** and check the details. Cancel to discard the draft, or approve and open **Registered → View**. Refresh and confirm that the same details appear.
5. Register an item in Birch with the same ID and no OT details. Check that Birch shows none of Cedar's fields. Revoke the Cedar registration and open **Revoked → View** to confirm that its details and history remain available.

All OT fields are optional. Blank means unspecified. You can explicitly select **Unknown** for criticality. Enter details during registration or add them later through a reviewed edit. Existing records stay unclassified unless you choose to classify them. Use fictional data only. The dashboard makes no equipment connections.

## Edit a record and try the filters

Start a fresh temporary demo with `go run ./cmd/dashboard -port 0`. Open Cedar and register **Training panel** with just its ID and name.

1. Choose **Registered → View → Edit**. The ID stays fixed. Change the name to **Training panel B**. Expand **OT details** and choose **HMI**, **High**, facility **Training hall** and zone **Bench B**. Set **Next review** to yesterday.
2. Choose **Preview changes**. Check the old and proposed values, then cancel. The original name and history should be unchanged.
3. Repeat and choose **Approve changes**. Check **Account history** for one **Edited** event above **Registered**. History keeps event names, labels and times. The before-and-after equipment comparison is shown during review only.
4. Expand **Views & filters**. Choose **OT only**, **HMI**, **Training hall**, **Bench B**, **High** and **Overdue**. Only the edited panel should match. **Clear filters** resets the view, search and status tab.
5. Revoke the panel. Its details and history remain visible. **Edit** and the overdue reminder disappear.

The standard view includes samples and all saved items. **Without OT** shows saved items with no OT details. Use the independent **Asset type** filter to narrow this view. **OT only** includes any saved item with at least one equipment field. Clear all equipment fields and approve to return an item to **Without OT**. A stale edit requires a refresh and a new preview.

The summary counts all items with OT details, including revoked ones. Critical and review counts cover active registrations only. Review reminders use the local calendar date when the dashboard renders. **Next 30 days** starts tomorrow. **Due today** is separate. Reminders appear in the dashboard only. Use **Refresh** if the date changes while the page is open.

### Try an upgrade on a copy

Stop the previous dashboard, then follow the [recovery drill](#back-up-and-restore) with the new checkout. Keep the old backup untouched. Opening a restored copy adds any missing asset, equipment and edit history tables to the existing SQLite files. Compare labels, states and history before adding anything. Repeat the Software and Hardware exercise, stop the dashboard and reopen the same restored folder. Confirm the details persist. The existing three-file backup includes the new table.

## Keep records across restarts

The default command above still uses temporary storage. For saved mode on Fedora, run these commands from the repository root after updating your checkout.

```sh
cd docs/inventory
export CGO_ENABLED=1 GOWORK=off
go run ./cmd/dashboard -data-dir "$HOME/.local/share/castline-inventory"
```

From an extracted v0.7.0-rc.1 archive use `./dashboard -data-dir "$HOME/.local/share/castline-inventory"`. The v0.1.0 binary does not support this flag.

### Sign in to saved mode

If the directory has no login.v1, the terminal shows a Cedar key and a Birch key once. A restored folder with login.v1 uses its existing keys. Save each separately in a password manager. Keep the keys out of chat, screenshots and logs. They begin with `ci1_`. Use only the generated Castline keys.

1. Open the current **Dashboard** URL printed by the terminal. The local port can change at restart.
2. Paste one account key and select **Sign in**. The key selects Cedar or Birch. Use a separate browser window for the other account.
3. Select **Sign out** to end that session. Signing in again as the same account replaces its old session and discards its pending preview. The other account is unaffected.
4. After 15 minutes, sign in again with the same key. No server restart is required.

Check for **Saved locally** above the Inventory heading. Use the two-account test above with a new directory. Stop with Ctrl+C and repeat the same command with the same folder. Open the newly printed dashboard URL and sign in with the original keys. Cedar should still show its revoked radio and two events. Birch should show its registered radio and one event. Sessions from the previous process are invalid. Unapproved previews are discarded.

Use a new directory or an empty private directory outside the repository. The dashboard creates it with mode 0700 and creates cedar.sqlite and birch.sqlite with mode 0600. The files contain unencrypted fictional inventory records and history. The private file `login.v1` holds two key hashes. Keep it with the databases. A person with filesystem access can read the SQLite files directly or replace the sign-in configuration. Use a trusted local machine.

### Back up and restore

Use one dashboard per directory. Stop it with Ctrl+C and wait for the shell prompt before copying. The helper assumes a stopped dashboard and does not lock a running one. Use Python 3 with SQLite from `docs/inventory` or the extracted v0.7.0-rc.1 folder.

For a local recovery drill, run the following block. Each destination must be new. The final command starts a separate copy only if both steps succeed.

```bash
(
  set -e
  saved="$HOME/.local/share/castline-inventory"
  drill=$(mktemp -d "$HOME/castline-drill.XXXXXXXX")
  echo "Recovery folder $drill"
  python3 snapshot.py backup "$saved" "$drill/backup"
  python3 snapshot.py restore "$drill/backup" "$drill/restored"
  go run ./cmd/dashboard -port 0 -data-dir "$drill/restored"
)
```

For an extracted archive, replace `go run ./cmd/dashboard` with `./dashboard`. Open the printed URL. Sign in with each original key and compare the labels, statuses and account histories with your saved inventory. Stop the copy with Ctrl+C. Restart with your original folder to resume normal use. Changes in the restored folder stay there.

The backup contains both SQLite databases, `login.v1` and a SHA-256 manifest. The helper checks private permissions, file contents, database integrity and account ownership. It rejects extra files, including SQLite sidecars. If verification fails, keep the original intact and investigate before retrying. Never delete journal files to force a copy.

Keep a separate protected backup off the machine for disk failure. The drill leaves unencrypted copies in the printed folder. Checksums detect accidental damage. Use only trusted backups. Restoring also restores the key hashes from that date, so retain the corresponding keys privately.

### Replace lost saved keys

Stop every dashboard using that folder first. From `docs/inventory`, run the following only if both account keys should be replaced. It invalidates both old keys on subsequent launches and preserves records and history.

```sh
go run ./cmd/dashboard -data-dir "$HOME/.local/share/castline-inventory" -reset-keys
```

Save both replacement keys when printed. The command exits. Start the dashboard again without `-reset-keys`.

## Use a fixed local address

From `docs/inventory` on Fedora, start saved mode on port 8790 with the command below. This is an example port. Omit `-port` or use `-port 0` to choose a free port automatically.

```sh
go run ./cmd/dashboard -port 8790 -data-dir "$HOME/.local/share/castline-inventory"
```

Only open the URL printed by this launch. If startup reports `address already in use`, a different process is listening there. Do not enter your key on that page. Retry with `-port 0`. The dashboard listens only on 127.0.0.1.

From another terminal, check the HTTP server with `curl -fsS --max-time 3 http://127.0.0.1:8790/healthz`. Expect `ok`. This check does not open an account or verify SQLite.

The header clock uses the session deadline supplied by the server. It changes color in the final two minutes. Refreshing does not renew the session. If a dashboard request times out after eight seconds or loses its connection, the page retries the inventory read after 2, 4, 8 and then 15 seconds between attempts. Approvals, revocations, sign-in and sign-out are never retried automatically. After an interrupted approval or revocation, a successful inventory refresh clears the search and selects **All** so the result is visible. A failed read keeps your filters. If the outcome of a change is unclear, check the refreshed record and account history before trying again.

## Stop, reset and recover

Press Ctrl+C in the server terminal. In temporary mode, normal shutdown removes both temporary databases, including their history. Reloading the browser preserves records while the process is running. Restarting temporary mode creates new keys and empty accounts. There is no backup or restore for these disposable records. Never enter real device data.

If the page keeps loading, check whether the terminal job is stopped. Run `jobs -l` in that shell and use `fg` for the stopped dashboard job. Ctrl+Z suspends the process. Ctrl+C stops it. If you omit the port, check the current address in the terminal.

If a request fails, refresh to check the current state before repeating it. In saved mode, sign in again after expiry. In temporary mode, restart the demo to get new links. For a missing link, reopen the complete link from the running terminal. An interrupted process may leave a temporary inventory-dashboard-* directory. It is not reused on restart.

## Test and package from source

From `docs/inventory`, run `bash release.sh check` to verify modules, run vet, execute 56 Go tests with the race detector and run five offline Python 3 recovery tests. Run just the latter with `python3 -B -m unittest -v test_snapshot`. The root module skips this nested module.

The full Linux check also needs Python 3, Playwright, Chromium, tar and GNU coreutils. Use a virtual environment outside the checkout:

```sh
python3 -m venv "$HOME/.venvs/castline-inventory"
source "$HOME/.venvs/castline-inventory/bin/activate"
python3 -m pip install playwright==1.62.0
python3 -m playwright install chromium
bash release.sh
```

On a supported runner with Chromium dependencies installed, the script builds just the dashboard and runs the browser checks against that binary in temporary and saved modes, including an actual process restart, port reuse, a simulated lost approval response and sign-in to a restored copy of both fictional accounts. Chromium exercises report selection and clearing, checks for unexpected requests during preview, and covers type filters, cancellation and approved zone changes. It checks that Cedar hardware retains its OT fields through revocation, restart and restore while Birch software with the same ID stays separate. The browser also checks export isolation, a reserved ID, cancellation, the maintenance list and a JSON-to-CSV round trip in a disposable restored copy. Successful runs write a versioned archive and a SHA-256 checksum in dist/. For Linux amd64:

```sh
cd dist
sha256sum -c castline-inventory-v0.7.0-rc.1-linux-amd64.tar.gz.sha256
tar -xzf castline-inventory-v0.7.0-rc.1-linux-amd64.tar.gz
cd castline-inventory-v0.7.0-rc.1-linux-amd64
./dashboard
```

The script creates no tag or public release. Verify the checksum before extraction and use the archive from the intended build.
