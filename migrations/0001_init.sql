-- Illustrative SQLite-compatible schema; not applied by the demo.
CREATE TABLE IF NOT EXISTS events (id INTEGER PRIMARY KEY, message TEXT NOT NULL, created_at TEXT NOT NULL);
