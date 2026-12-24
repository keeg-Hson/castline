package inventory

import (
	"database/sql"
	"errors"
	"time"
)

var ErrRevoked = errors.New("registration already revoked")

// Event belongs to the owner of this demo database. At is UTC. Existing
// records imported from older demos have no known registration time.
type Event struct {
	Seq    int64
	ID     string
	Label  string
	Action string
	At     *time.Time
}

// These triggers keep a record and its history in the same transaction.
// Account files are separate, so no credential or session ID is logged.
const historySchema = `
CREATE TABLE IF NOT EXISTS asset_details (
    id TEXT PRIMARY KEY NOT NULL REFERENCES examples(id),
    details TEXT NOT NULL
);
CREATE TRIGGER IF NOT EXISTS remove_asset AFTER DELETE ON examples BEGIN
    DELETE FROM asset_details WHERE id=OLD.id;
END;
CREATE TABLE IF NOT EXISTS ot_details (
    id TEXT PRIMARY KEY NOT NULL REFERENCES examples(id),
    details TEXT NOT NULL
);
CREATE TRIGGER IF NOT EXISTS remove_ot AFTER DELETE ON examples BEGIN
    DELETE FROM ot_details WHERE id=OLD.id;
END;
CREATE TABLE IF NOT EXISTS activity (
    seq INTEGER PRIMARY KEY,
    id TEXT NOT NULL,
    label TEXT NOT NULL,
    action TEXT NOT NULL CHECK(action IN ('Imported','Registered','Revoked','Renamed','Deleted')),
    at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
);
CREATE TABLE IF NOT EXISTS reviewed_edits (seq INTEGER PRIMARY KEY REFERENCES activity(seq));
CREATE INDEX IF NOT EXISTS activity_by_id ON activity(id, seq);
CREATE UNIQUE INDEX IF NOT EXISTS revoke_once ON activity(id) WHERE action='Revoked';
INSERT INTO activity(id,label,action,at)
    SELECT id,label,'Imported',NULL FROM examples e
    WHERE NOT EXISTS (SELECT 1 FROM activity WHERE id=e.id);
CREATE TRIGGER IF NOT EXISTS log_registration AFTER INSERT ON examples BEGIN
    INSERT INTO activity(id,label,action) VALUES(NEW.id,NEW.label,'Registered');
END;
CREATE TRIGGER IF NOT EXISTS log_rename AFTER UPDATE OF label ON examples BEGIN
    SELECT RAISE(ABORT,'revoked record') WHERE EXISTS
        (SELECT 1 FROM activity WHERE id=OLD.id AND action='Revoked');
    INSERT INTO activity(id,label,action) VALUES(NEW.id,NEW.label,'Renamed');
END;
CREATE TRIGGER IF NOT EXISTS log_delete AFTER DELETE ON examples BEGIN
    SELECT RAISE(ABORT,'revoked record') WHERE EXISTS
        (SELECT 1 FROM activity WHERE id=OLD.id AND action='Revoked');
    INSERT INTO activity(id,label,action) VALUES(OLD.id,OLD.label,'Deleted');
END;`

func (i *Inventory) enableHistory() error {
	tx, err := i.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(historySchema); err != nil {
		return err
	}
	return tx.Commit()
}

// Revoke records a terminal status without freeing the ID or erasing its label.
func (s *Session) Revoke(id string) error {
	return s.use(func(i *Inventory) error {
		err := changed(i.db.Exec(`INSERT INTO activity(id,label,action)
			SELECT id,label,'Revoked' FROM examples WHERE id=?
			ON CONFLICT(id) WHERE action='Revoked' DO NOTHING`, id))
		if err == nil {
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if _, lookup := i.Label(id); lookup != nil {
			return lookup
		}
		return ErrRevoked
	})
}

// History returns only this account's events, newest first even for tied times.
func (s *Session) History() ([]Event, error) {
	var events []Event
	err := s.use(func(i *Inventory) error {
		rows, err := i.db.Query(`SELECT a.seq,a.id,a.label,
			CASE WHEN e.seq IS NULL THEN a.action ELSE 'Edited' END,a.at
			FROM activity a LEFT JOIN reviewed_edits e ON e.seq=a.seq ORDER BY a.seq DESC`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var e Event
			var timestamp *string
			if err := rows.Scan(&e.Seq, &e.ID, &e.Label, &e.Action, &timestamp); err != nil {
				return err
			}
			if timestamp != nil {
				at, err := time.Parse(time.RFC3339Nano, *timestamp)
				if err != nil {
					return err
				}
				e.At = &at
			}
			events = append(events, e)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return events, nil
}
