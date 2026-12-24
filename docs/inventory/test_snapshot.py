"""Offline checks with the demo's actual SQLite schema and synthetic accounts."""

from contextlib import closing
from pathlib import Path
import json
import re
import sqlite3
import tempfile
import unittest

from snapshot import FILES, copy_inventory


def schema(filename, constant):
    code = Path(__file__).with_name(filename).read_text()
    return re.search(r"const " + constant + r" = `([^`]+)`", code).group(1)


class SnapshotTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        root = Path(tmp.name)
        self.saved, self.backup, self.restored = (root / x for x in ("saved", "backup", "restored"))
        self.saved.mkdir(mode=0o700)
        (self.saved / "login.v1").write_bytes(bytes(range(64)))
        for role in ("Cedar", "Birch"):
            with closing(sqlite3.connect(self.saved / (role.lower() + ".sqlite"))) as db:
                db.execute("PRAGMA user_version = 1")
                db.execute("CREATE TABLE local_owner(slot INTEGER PRIMARY KEY, name TEXT)")
                db.execute("INSERT INTO local_owner VALUES(1,?)", (role,))
                db.execute(schema("inventory.go", "schema"))
                db.executescript(schema("history.go", "historySchema"))
                db.execute("INSERT INTO examples VALUES('demo-07', ?)", (role + " radio",))
                kind = "Hardware" if role == "Cedar" else "Software"
                db.execute("INSERT INTO asset_details VALUES(?,?)", ("demo-07", json.dumps({"Kind": kind})))
                if role == "Cedar":
                    db.execute("INSERT INTO ot_details VALUES(?,?)", ("demo-07", '{"Class":"HMI"}'))
                    db.execute("INSERT INTO activity(id,label,action) SELECT id,label,'Revoked' FROM examples")
                db.commit()
        for path in self.saved.iterdir():
            path.chmod(0o600)

    def backup_saved(self):
        copy_inventory(self.saved, self.backup, restore=False)

    def test_round_trip(self):
        self.backup_saved()
        copy_inventory(self.backup, self.restored, restore=True)
        self.assertEqual({p.name for p in self.restored.iterdir()}, set(FILES))
        for name in FILES:
            original = self.saved / name
            for folder in (self.backup, self.restored):
                path = folder / name
                self.assertEqual(folder.stat().st_mode & 0o777, 0o700)
                self.assertEqual(path.stat().st_mode & 0o777, 0o600)
                self.assertEqual(original.read_bytes(), path.read_bytes())
                self.assertFalse(original.samefile(path))
        for role, actions in [("cedar", ["Registered", "Revoked"]), ("birch", ["Registered"])]:
            with closing(sqlite3.connect(self.restored / (role + ".sqlite"))) as db:
                asset = db.execute("SELECT details FROM asset_details WHERE id='demo-07'").fetchone()
                self.assertEqual(json.loads(asset[0])["Kind"], "Hardware" if role == "cedar" else "Software")
                details = db.execute("SELECT id,details FROM ot_details").fetchall()
                expected = [("demo-07", '{"Class":"HMI"}')] if role == "cedar" else []
                self.assertEqual(details, expected)
                events = db.execute("SELECT id,label,action FROM activity ORDER BY seq").fetchall()
                self.assertEqual(events, [("demo-07", role.title() + " radio", a) for a in actions])

    def test_existing_destination(self):
        self.backup_saved()
        with self.assertRaises(FileExistsError):
            copy_inventory(self.backup, self.saved, restore=True)
        with self.assertRaises(FileExistsError):
            self.backup_saved()
        self.assertTrue((self.saved / "login.v1").exists())

    def test_damaged_backup(self):
        self.backup_saved()
        (self.backup / "login.v1").write_bytes(bytes(reversed(range(64))))
        with self.assertRaisesRegex(ValueError, "checksum"):
            copy_inventory(self.backup, self.restored, restore=True)
        self.assertFalse(self.restored.exists())

    def test_bad_owner_cleans_up(self):
        (self.saved / "cedar.sqlite").write_bytes((self.saved / "birch.sqlite").read_bytes())
        with self.assertRaisesRegex(ValueError, "account mismatch"):
            self.backup_saved()
        self.assertFalse(self.backup.exists())

    def test_incomplete_or_unsafe_source(self):
        path = self.saved / "login.v1"
        path.chmod(0o644)
        with self.assertRaises(ValueError):
            self.backup_saved()
        path.unlink()
        with self.assertRaises(ValueError):
            self.backup_saved()
        path.symlink_to("cedar.sqlite")
        with self.assertRaises(ValueError):
            self.backup_saved()
        self.assertFalse(self.backup.exists())
