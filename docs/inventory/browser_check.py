"""Check temporary cleanup and saved inventories across dashboard restarts."""

import os
from contextlib import contextmanager
import re
import signal
import subprocess
import sys
import tempfile
from pathlib import Path

from playwright.sync_api import expect, sync_playwright


def register(page, name):
    page.locator("#new").click()
    page.locator("#number").fill("07")
    page.locator("#label").fill(name)
    page.locator("#submit").click()
    expect(page.locator("#heading")).to_have_text("Review record")
    expect(page.locator("#item")).to_have_text(name)
    page.locator("#submit").click()
    expect(page.locator("#notice")).to_have_text("Record approved and saved.")
    page.locator('[data-filter="Registered"]').click()
    expect(page.locator("#rows tr")).to_have_count(1)
    expect(page.locator("#rows")).to_contain_text(name)


def check(browser, links, mode):
    pages = {}
    errors = []
    for name, width in [("Cedar", 1280), ("Birch", 375)]:
        context = browser.new_context(viewport={"width": width, "height": 850})
        page = context.new_page()
        page.on("pageerror", lambda error: errors.append(str(error)))
        page.set_default_timeout(7000)
        page.goto(links[name])
        expect(page.locator("#account")).to_have_text(name + " account")
        expect(page.locator("#mode")).to_have_text(mode)
        expect(page.locator("#rows tr")).to_have_count(6)
        if page.evaluate("document.documentElement.scrollWidth > innerWidth"):
            raise RuntimeError("Horizontal overflow in " + name)
        pages[name] = page

    cedar, birch = pages["Cedar"], pages["Birch"]
    cedar.locator("#query").fill("Studio tablet")
    expect(cedar.locator("#rows tr")).to_have_count(1)
    cedar.locator("#rows button").click()
    cedar.locator("#cancel").click()
    expect(cedar.locator("#notice")).to_contain_text("Nothing was saved")
    expect(cedar.locator("#eventCount")).to_have_text("0 events")
    register(cedar, "Cedar radio")
    birch.reload()
    expect(birch.locator("#eventCount")).to_have_text("0 events")
    register(birch, "Birch radio")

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
    for name, status, count in [("Cedar", "Revoked", 2), ("Birch", "Registered", 1)]:
        page = pages[name]
        page.reload()
        expect(page.locator("#account")).to_have_text(name + " account")
        page.locator(f'[data-filter="{status}"]').click()
        expect(page.locator("#rows tr")).to_have_count(1)
        expect(page.locator("#rows")).to_contain_text(name + " radio")
        page.locator("#activity summary").click()
        expect(page.locator("#events > div")).to_have_count(count)
        expect(page.locator("#events strong").first).to_have_text(status)
        expect(page.locator("#events")).not_to_contain_text(
            "Birch radio" if name == "Cedar" else "Cedar radio"
        )


@contextmanager
def running(binary, folder, *args):
    proc = subprocess.Popen(
        [str(Path(binary).resolve()), *args], stdout=subprocess.PIPE, text=True,
        env={**os.environ, "TMPDIR": folder},
    )
    try:
        links = {}
        for _ in range(4):
            line = proc.stdout.readline().strip()
            match = re.fullmatch(r"(Cedar|Birch): (http://127\.0\.0\.1:\d+/#[0-9a-f]{64})", line)
            if match:
                links[match[1]] = match[2]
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


def main(binary):
    with tempfile.TemporaryDirectory() as folder, sync_playwright() as pw:
        browser = pw.chromium.launch()
        try:
            with running(binary, folder) as links:
                check(browser, links, "Temporary demo")
            args = ["-data-dir", str(Path(folder) / "saved")]
            with running(binary, folder, *args) as previous:
                check(browser, previous, "Saved locally")
            with running(binary, folder, *args) as links:
                pages = {}
                for name, url in links.items():
                    page = browser.new_page()
                    old_key = previous[name].split("#")[1]
                    page.goto(url.split("#")[0] + "#" + old_key)
                    expect(page.locator("#account")).to_have_text("Link required")
                    page.goto(url.split("#")[0] + "?fresh#" + url.split("#")[1])
                    expect(page.locator("#account")).to_have_text(name + " account")
                    expect(page.locator("#mode")).to_have_text("Saved locally")
                    pages[name] = page
                check_history(pages)
        finally:
            browser.close()
        print("Browser lifecycle, isolation, cleanup and saved restart checks passed.")


if __name__ == "__main__":
    main(sys.argv[1])
