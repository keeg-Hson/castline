"""Offline SQLite acceptance example. All records and files are disposable."""

import sqlite3
import unittest
from contextlib import closing
from pathlib import Path
from tempfile import TemporaryDirectory


class InventoryExample(unittest.TestCase):
    def setUp(self):
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.path = Path(folder.name) / "example.sqlite"
        with closing(sqlite3.connect(self.path)) as db:
            db.executescript("""
                BEGIN;
                CREATE TABLE examples (
                    id TEXT PRIMARY KEY NOT NULL CHECK (id GLOB 'demo-[0-9][0-9]'),
                    label TEXT NOT NULL CHECK (length(trim(label)) > 0)
                );
                PRAGMA user_version = 1;
                INSERT INTO examples VALUES ('demo-01', 'Studio tablet');
                COMMIT;
            """)

    def read_label(self, key):
        with closing(sqlite3.connect(self.path)) as db:
            row = db.execute("SELECT label FROM examples WHERE id = ?", (key,)).fetchone()
            if row is None:
                raise KeyError(key)
            return row[0]

    def test_reopen(self):
        with closing(sqlite3.connect(self.path)) as db:
            self.assertEqual(db.execute("PRAGMA user_version").fetchone(), (1,))
        self.assertEqual(self.read_label("demo-01"), "Studio tablet")

    def test_duplicate_preserves_original(self):
        with closing(sqlite3.connect(self.path)) as db:
            with self.assertRaises(sqlite3.IntegrityError), db:
                db.execute("INSERT INTO examples VALUES ('demo-01', 'Replacement')")
        self.assertEqual(self.read_label("demo-01"), "Studio tablet")

    def test_missing_record(self):
        with self.assertRaisesRegex(KeyError, "demo-02"):
            self.read_label("demo-02")

    def test_rename_and_delete(self):
        with closing(sqlite3.connect(self.path)) as db, db:
            db.execute("UPDATE examples SET label = 'Desk tablet' WHERE id = 'demo-01'")
        self.assertEqual(self.read_label("demo-01"), "Desk tablet")
        with closing(sqlite3.connect(self.path)) as db, db:
            db.execute("DELETE FROM examples WHERE id = 'demo-01'")
        with self.assertRaises(KeyError):
            self.read_label("demo-01")

    def test_invalid_input_rolls_back_batch(self):
        with closing(sqlite3.connect(self.path)) as db:
            with self.assertRaises(sqlite3.IntegrityError), db:
                db.executemany("INSERT INTO examples VALUES (?, ?)", [
                    ("demo-02", "Desk laptop"),
                    ("demo-03", "   "),
                ])
        with self.assertRaises(KeyError):
            self.read_label("demo-02")
        self.assertEqual(self.read_label("demo-01"), "Studio tablet")


if __name__ == "__main__":
    unittest.main(verbosity=2)
