// Package inventory demonstrates local storage of fictional equipment labels.
package inventory

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"

	"github.com/mattn/go-sqlite3"
)

type Record struct {
	ID    string
	Label string
}

type Inventory struct{ db *sql.DB }

var ErrDuplicate = errors.New("duplicate demo ID")

const schema = `CREATE TABLE examples (
	id TEXT PRIMARY KEY NOT NULL CHECK (id GLOB 'demo-[0-9][0-9]'),
	label TEXT NOT NULL CHECK (length(trim(label)) > 0)
)`

// Open initializes a dedicated demo file or reopens a version 1 database.
func Open(path string) (*Inventory, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}
	db, err := sql.Open("sqlite3", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := initialize(db); err != nil {
		db.Close()
		return nil, err
	}
	return &Inventory{db: db}, nil
}

func initialize(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err := tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	switch version {
	case 0:
		var objects int
		if err := tx.QueryRow("SELECT count(*) FROM sqlite_master").Scan(&objects); err != nil {
			return err
		}
		if objects != 0 {
			return errors.New("expected an empty demo database")
		}
		if _, err := tx.Exec(schema); err != nil {
			return err
		}
		if _, err := tx.Exec("PRAGMA user_version = 1"); err != nil {
			return err
		}
	case 1:
		rows, err := tx.Query("SELECT id, label FROM examples LIMIT 0")
		if err != nil {
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported demo schema version %d", version)
	}
	return tx.Commit()
}

func (i *Inventory) Close() error { return i.db.Close() }

// Add inserts the entire batch or leaves the inventory unchanged.
func (i *Inventory) Add(records ...Record) error {
	tx, err := i.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, r := range records {
		_, err := tx.Exec("INSERT INTO examples (id, label) VALUES (?, ?)", r.ID, r.Label)
		if err != nil {
			var e sqlite3.Error
			if errors.As(err, &e) && e.ExtendedCode == sqlite3.ErrConstraintPrimaryKey {
				return fmt.Errorf("%w: %s", ErrDuplicate, r.ID)
			}
			return err
		}
	}
	return tx.Commit()
}

// Label, Rename and Delete return sql.ErrNoRows for missing IDs.
func (i *Inventory) Label(id string) (string, error) {
	var label string
	err := i.db.QueryRow("SELECT label FROM examples WHERE id = ?", id).Scan(&label)
	return label, err
}

func (i *Inventory) Rename(id, label string) error {
	return changed(i.db.Exec("UPDATE examples SET label = ? WHERE id = ?", label, id))
}

func (i *Inventory) Delete(id string) error {
	return changed(i.db.Exec("DELETE FROM examples WHERE id = ?", id))
}

func changed(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}
