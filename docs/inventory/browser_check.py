"""Check temporary cleanup and saved inventories across dashboard restarts."""

import csv
import json
import os
from contextlib import contextmanager
import re
import signal
import subprocess
import sys
import tempfile
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

from snapshot import copy_inventory


ASSETS = {
    "Cedar": {"Kind": "Hardware", "Device": "Peripheral", "Manufacturer": "Demo Works",
              "Model": "Panel 3", "Tag": "Training-07"},
    "Birch": {"Kind": "Software", "Publisher": "Example Studio", "Version": "2.1",
              "License": "Open source", "Lifecycle": "Active"},
}

EQUIPMENT = {
    "Class": "HMI", "Criticality": "High", "Maker": "Demo Works",
    "Model": "Panel 3", "Firmware": "1.2", "Facility": "Training hall",
    "Zone": "Bench A", "Serviced": "2001-09-03", "NextReview": "2002-03-03",
    "Notes": "Check display",
}


def check_equipment(page, cedar, edited=False):
    values = page.locator("#otPreview dd")
    if cedar:
        expected = dict(EQUIPMENT)
        if edited:
            expected["Zone"] = "Bench B"
        expect(values).to_have_text(list(expected.values()))
    else:
        expect(values).to_have_count(0)


def register(page, name, interrupt=False):
    page.locator("#new").click()
    page.locator("#number").fill("07")
    page.locator("#label").fill(name)
    asset = ASSETS[name.split()[0]]
    for field, value in asset.items():
        control = page.locator("#asset" + field)
        if field in ("Kind", "Device", "License", "Lifecycle"):
            control.select_option(label=value)
        else:
            control.fill(value)
    if name == "Cedar radio":
        page.locator("#equipment summary").click()
        for field, value in EQUIPMENT.items():
            control = page.locator("#ot" + field)
            if field in ("Class", "Criticality"):
                control.select_option(label=value)
            else:
                control.fill(value)
    page.locator("#submit").click()
    expect(page.locator("#heading")).to_have_text("Review record")
    expect(page.locator("#item")).to_have_text(name)
    check_equipment(page, name == "Cedar radio")
    expect(page.locator("#assetPreview dd")).to_have_text(list(asset.values()))
    if interrupt:
        # Deliver one approval, then simulate the browser losing the reply.
        actions = []

        def drop_reply(route):
            actions.append(route.request.post_data_json["Action"])
            if len(actions) == 1:
                response = route.fetch()
                if not response.ok:
                    raise RuntimeError("Approval failed before disconnect")
                route.abort()
            else:
                route.continue_()

        page.route("**/inventory", drop_reply)
        page.locator("#submit").click()
        expect(page.locator("#notice")).to_contain_text("Retrying")
        expect(page.locator("#notice")).to_contain_text("Reconnected", timeout=10000)
        expect(page.locator("#query")).to_have_value("")
        expect(page.locator('[data-filter="All"]')).to_have_attribute("aria-pressed", "true")
        page.unroute("**/inventory", drop_reply)
        if actions != ["approve", "list"]:
            raise RuntimeError("Unexpected recovery requests")
    else:
        page.locator("#submit").click()
        expect(page.locator("#notice")).to_have_text("Record approved and saved.")
    page.locator('[data-filter="Registered"]').click()
    expect(page.locator("#rows tr")).to_have_count(1)
    expect(page.locator("#rows")).to_contain_text(name)


def sign_in(page, url, name, key):
    page.goto(url)
    expect(page.locator("#signin")).to_be_visible()
    page.locator("#code").fill(key)
    page.locator("#loginButton").click()
    expect(page.locator("#account")).to_have_text(name + " account")


def check_report(page, cedar):
    page.locator("#rows button").click()
    requests = []

    def track(request):
        requests.append(request.method)

    page.on("request", track)
    try:
        page.locator("#reportButton").click()
        report = page.locator("#report")
        values = report.locator("#reportValues dd")
        expect(values).to_have_count(0)
        expect(report.locator("input:checked")).to_have_count(0)
        report.get_by_label("Asset type", exact=True).check()
        if cedar:
            report.get_by_label("OT class", exact=True).check()
            expect(values).to_have_text(["Hardware", "HMI"])
            expect(report).not_to_contain_text("Training-07")
            expect(report).not_to_contain_text("Bench A")
            expect(report).not_to_contain_text("Check display")
        else:
            expect(report.get_by_label("OT class", exact=True)).to_have_count(0)
            report.get_by_label("Version", exact=True).check()
            expect(values).to_have_text(["Software", "2.1"])
        expect(report).not_to_contain_text("demo-07")
        expect(report).not_to_contain_text("radio")
        page.locator("#reportClear").click()
        expect(values).to_have_count(0)
        report.get_by_label("Item name", exact=True).check()
        expect(values).to_have_text(["Cedar radio" if cedar else "Birch radio"])
        page.keyboard.press("Escape")
        expect(report).to_be_hidden()
        expect(values).to_have_count(0)
        page.locator("#reportButton").click()
        expect(report.locator("input:checked")).to_have_count(0)
        page.locator("#reportClose").click()
        page.locator("#cancel").click()
    finally:
        page.remove_listener("request", track)
    if requests:
        raise RuntimeError("Local report preview triggered a network request")
    expect(page.locator("#eventCount")).to_have_text("1 event")


def check_views_and_edit(page):
    page.locator("#views summary").click()
    page.locator("#byKind").select_option("Software")
    expect(page.locator("#rows tr")).to_have_count(0)
    page.locator("#byKind").select_option("Hardware")
    page.locator("#query").fill("training-07")
    expect(page.locator("#rows tr")).to_have_count(1)
    page.locator("#scope").select_option("ot")
    for field in ("Class", "Facility", "Zone", "Criticality"):
        page.locator("#by" + field).select_option(EQUIPMENT[field])
    expect(page.locator("#rows tr")).to_have_count(1)
    expect(page.locator("#rows")).to_contain_text("Bench A")
    expect(page.locator("#rows")).to_contain_text("High criticality")
    page.locator("#due").select_option("late")
    expect(page.locator("#rows")).to_contain_text("Overdue")
    page.locator("#due").select_option("soon")
    expect(page.locator("#rows tr")).to_have_count(0)
    page.locator("#due").select_option("")
    page.locator("#scope").select_option("plain")
    expect(page.locator("#rows tr")).to_have_count(0)
    page.locator("#clearViews").click()
    page.locator('[data-filter="Registered"]').click()
    for cancel in (True, False):
        page.locator("#rows button").click()
        page.locator("#edit").click()
        expect(page.locator("#number")).not_to_be_editable()
        expect(page.locator("#assetKind")).to_have_value("Hardware")
        expect(page.locator("#assetTag")).to_have_value("Training-07")
        expect(page.locator("#otZone")).to_have_value("Bench A")
        page.locator("#otZone").fill("Bench B")
        page.locator("#submit").click()
        expect(page.locator("#changes")).to_contain_text("Bench A → Bench B")
        page.locator("#cancel" if cancel else "#submit").click()
        expect(page.locator("#notice")).to_contain_text(
            "Nothing was saved" if cancel else "Changes approved and saved"
        )
    page.locator('[data-filter="Registered"]').click()
    page.locator("#views summary").click()


def check(browser, links, mode, keys=None):
    pages = {}
    errors = []
    for name, width in [("Cedar", 1280), ("Birch", 375)]:
        context = browser.new_context(viewport={"width": width, "height": 850})
        page = context.new_page()
        page.on("pageerror", lambda error: errors.append(str(error)))
        page.set_default_timeout(7000)
        if keys:
            sign_in(page, links[name], name, keys[name])
        else:
            page.goto(links[name])
        expect(page.locator("#account")).to_have_text(name + " account")
        expect(page.locator("#mode")).to_have_text(mode)
        expect(page.locator("#clock")).to_have_text(re.compile(r"^\d{2}:\d{2}$"))
        health = context.request.get(page.url.split("#")[0].split("?")[0] + "healthz")
        if not health.ok or health.text().strip() != "ok":
            raise RuntimeError("Local health check failed")
        expect(page.locator("#rows tr")).to_have_count(6)
        if page.evaluate("document.documentElement.scrollWidth > innerWidth"):
            raise RuntimeError("Horizontal overflow in " + name)
        pages[name] = page

    cedar, birch = pages["Cedar"], pages["Birch"]
    before = cedar.locator("#clock").inner_text()
    expect(cedar.locator("#clock")).not_to_have_text(before, timeout=4000)
    cedar.locator("#query").fill("Studio tablet")
    expect(cedar.locator("#rows tr")).to_have_count(1)
    cedar.locator("#rows button").click()
    cedar.locator("#cancel").click()
    expect(cedar.locator("#notice")).to_contain_text("Nothing was saved")
    expect(cedar.locator("#eventCount")).to_have_text("0 events")
    # Leave both filters active to exercise recovery after a lost approval.
    expect(cedar.locator("#query")).to_have_value("Studio tablet")
    cedar.locator('[data-filter="Samples"]').click()
    register(cedar, "Cedar radio", interrupt=True)
    birch.reload()
    expect(birch.locator("#eventCount")).to_have_text("0 events")
    register(birch, "Birch radio")
    check_report(cedar, True)
    check_report(birch, False)
    birch.locator("#views summary").click()
    birch.locator("#byKind").select_option("Software")
    birch.locator("#scope").select_option("plain")
    birch.locator("#query").fill("example studio")
    expect(birch.locator("#rows tr")).to_have_count(1)
    if birch.evaluate("document.documentElement.scrollWidth > innerWidth"):
        raise RuntimeError("Horizontal overflow in mobile asset filters")
    birch.locator("#clearViews").click()
    check_views_and_edit(cedar)

    cedar.locator("#rows button").click()
    cedar.locator("#submit").click()
    expect(cedar.locator("#heading")).to_have_text("Revoke registration?")
    cedar.locator("#submit").click()
    expect(cedar.locator("#notice")).to_contain_text("Registration revoked")
    check_history(pages)
    if errors:
        raise RuntimeError("Dashboard JavaScript error: " + errors[0])
    for page in pages.values():
        page.context.close()


def check_history(pages):
    for name, status, count in [("Cedar", "Revoked", 3), ("Birch", "Registered", 1)]:
        page = pages[name]
        page.reload()
        expect(page.locator("#account")).to_have_text(name + " account")
        page.locator(f'[data-filter="{status}"]').click()
        expect(page.locator("#rows tr")).to_have_count(1)
        expect(page.locator("#rows")).to_contain_text(name + " radio")
        expect(page.locator("#rows code")).to_have_text("demo-07")
        expect(page.locator("#rows .status")).to_have_text(status)
        page.locator("#rows button").click()
        expect(page.locator("#assetPreview dd")).to_have_text(list(ASSETS[name].values()))
        check_equipment(page, name == "Cedar", edited=True)
        if name == "Cedar":
            expect(page.locator("#edit")).to_be_hidden()
            expect(page.locator("#reportButton")).to_be_hidden()
            expect(page.locator("#rows")).not_to_contain_text("Overdue")
        page.locator("#cancel").click()
        page.locator("#activity summary").click()
        expect(page.locator("#events > div")).to_have_count(count)
        actions = ["Revoked", "Edited", "Registered"] if count == 3 else ["Registered"]
        expect(page.locator("#events strong")).to_have_text(actions)
        expect(page.locator("#events code")).to_have_text(["demo-07"] * count)
        expect(page.locator("#events span")).to_have_text([name + " radio"] * count)
        expect(page.locator("#events")).not_to_contain_text(
            "Birch radio" if name == "Cedar" else "Cedar radio"
        )


@contextmanager
def running(binary, folder, *args, keys=None):
    proc = subprocess.Popen(
        [str(Path(binary).resolve()), *args], stdout=subprocess.PIPE, text=True,
        env={**os.environ, "TMPDIR": folder},
    )
    try:
        links = {}
        for _ in range(6):
            line = proc.stdout.readline().strip()
            issued = re.fullmatch(r"(Cedar|Birch) key: (ci1_[0-9a-f]{64})", line)
            if issued:
                if keys is None or issued[1] in keys:
                    raise RuntimeError("Unexpected credential output")
                keys[issued[1]] = issued[2]
            if line.startswith("Dashboard: "):
                url = line.split(" ", 1)[1]
                if not re.fullmatch(r"http://127\.0\.0\.1:\d+/", url):
                    raise RuntimeError("Unexpected local address")
                links = dict.fromkeys(("Cedar", "Birch"), url)
                break
            match = re.fullmatch(r"(Cedar|Birch): (http://127\.0\.0\.1:\d+/#[0-9a-f]{64})", line)
            if match:
                links[match[1]] = match[2]
                if len(links) == 2:
                    break
        if set(links) != {"Cedar", "Birch"}:
            raise RuntimeError("Dashboard did not provide both local accounts")
        yield links
    finally:
        proc.send_signal(signal.SIGINT)
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait()
    if proc.returncode or list(Path(folder).glob("inventory-dashboard-*")):
        raise RuntimeError("Dashboard shutdown or cleanup failed")


def check_files(pages, folder):
    cedar, birch = pages["Cedar"], pages["Birch"]
    for page in (cedar, birch):
        page.locator("#files summary").click()

    def download(page, fmt):
        with page.expect_download() as pending:
            page.locator("#" + fmt).click()
        target = folder / pending.value.suggested_filename
        pending.value.save_as(target)
        return target

    def preview(page, path):
        page.locator("#sourceFile").set_input_files(path)
        page.locator("#reviewFile").click()

    if json.loads(download(cedar, "json").read_text()) != []:
        raise RuntimeError("Revoked record exported")
    exported = download(birch, "csv")
    with exported.open(newline="") as src:
        rows = list(csv.DictReader(src))
    if len(rows) != 1 or rows[0]["Kind"] != "Software" or rows[0]["Label"] != "Birch radio":
        raise RuntimeError("Unexpected CSV account data")
    preview(cedar, exported)
    expect(cedar.locator("#fileError")).to_contain_text("demo-07")
    sample = folder / "sample.json"
    sample.write_text(json.dumps([
        {"ID": "demo-08", "Label": "Test panel", "Asset": {"Kind": "Hardware"},
         "OT": {"Class": "HMI", "NextReview": "2003-01-01"}},
        {"ID": "demo-09", "Label": "Training kit"},
    ]))
    for cancel in (True, False):
        preview(cedar, sample)
        expect(cedar.locator("#batchRows article")).to_have_count(2)
        expect(cedar.locator("#batchRows")).to_contain_text("Hardware")
        cedar.locator("#discard" if cancel else "#importAll").click()
        expect(cedar.locator("#batch")).to_be_hidden()
        expect(cedar.locator("#eventCount")).to_have_text("3 events" if cancel else "5 events")
    expect(cedar.locator("#schedule li")).to_have_count(1)
    expect(cedar.locator("#schedule")).to_contain_text("Test panel")
    preview(birch, download(cedar, "csv"))
    expect(birch.locator("#batchRows article")).to_have_count(2)
    birch.locator("#importAll").click()
    expect(birch.locator("#notice")).to_contain_text("Import approved")
    restored = json.loads(download(birch, "json").read_text())
    if [row["ID"] for row in restored] != ["demo-07", "demo-08", "demo-09"] or restored[1]["OT"]["Class"] != "HMI":
        raise RuntimeError("Imported records failed round trip")


def main(binary):
    with tempfile.TemporaryDirectory() as folder, sync_playwright() as pw:
        browser = pw.chromium.launch()
        try:
            with running(binary, folder) as links:
                check(browser, links, "Temporary demo")
            args = ["-data-dir", str(Path(folder) / "saved")]
            keys = {}
            with running(binary, folder, *args, keys=keys) as previous:
                check(browser, previous, "Saved locally", keys)
            port = previous["Cedar"].split(":")[-1].strip("/")
            with running(binary, folder, *args, "-port", port, keys=keys) as links:
                if links != previous:
                    raise RuntimeError("Requested port was not reused")
                pages = {}
                for name, url in links.items():
                    page = browser.new_page()
                    page.goto(url)
                    page.locator("#code").fill("ci1_" + "0" * 64)
                    page.locator("#loginButton").click()
                    expect(page.locator("#loginError")).to_contain_text("Sign-in failed")
                    sign_in(page, url, name, keys[name])
                    page.locator("#logout").click()
                    expect(page.locator("#signin")).to_be_visible()
                    expect(page.locator("#rows tr")).to_have_count(0)
                    if page.evaluate("sessionStorage.getItem('inventoryKey')") is not None:
                        raise RuntimeError("Session left in tab after logout")
                    sign_in(page, url, name, keys[name])
                    expect(page.locator("#mode")).to_have_text("Saved locally")
                    pages[name] = page
                check_history(pages)
                for page in pages.values():
                    page.close()

            # Both copies run after shutdown and use only this run's fixtures.
            root = Path(folder)
            copy_inventory(root / "saved", root / "backup", restore=False)
            copy_inventory(root / "backup", root / "restored", restore=True)
            with running(binary, folder, "-data-dir", str(root / "restored")) as links:
                pages = {}
                for name, url in links.items():
                    page = browser.new_page()
                    sign_in(page, url, name, keys[name])
                    expect(page.locator("#mode")).to_have_text("Saved locally")
                    pages[name] = page
                check_history(pages)
                check_files(pages, root)
        finally:
            browser.close()
        print("Browser lifecycle, isolation, cleanup, restart, restore and file checks passed.")


if __name__ == "__main__":
    main(sys.argv[1])
