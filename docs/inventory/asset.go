package inventory

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Asset describes a fictional software or hardware item independently of OT.
// The zero value is a general record, including records from earlier versions.
type Asset struct {
	Kind         string
	Publisher    string
	Version      string
	License      string
	Lifecycle    string
	Device       string
	Manufacturer string
	Model        string
	Tag          string
}

var ErrAsset = errors.New("check the asset type and its fields (48 characters maximum per text field)")

func (a Asset) valid() bool {
	for _, text := range []string{a.Publisher, a.Version, a.Manufacturer, a.Model, a.Tag} {
		if !utf8.ValidString(text) || utf8.RuneCountInString(text) > 48 ||
			strings.TrimSpace(text) != text || strings.IndexFunc(text, unicode.IsControl) >= 0 {
			return false
		}
	}
	switch a.Kind {
	case "":
		return a == (Asset{})
	case "Software":
		switch a.License {
		case "", "Open source", "Subscription", "Perpetual", "Freeware", "Other":
		default:
			return false
		}
		switch a.Lifecycle {
		case "", "Planned", "Active", "Deprecated", "Retired":
		default:
			return false
		}
		return a.Device == "" && a.Manufacturer == "" && a.Model == "" && a.Tag == ""
	case "Hardware":
		switch a.Device {
		case "", "Computer", "Server", "Peripheral", "Network equipment", "Other":
		default:
			return false
		}
		return a.Publisher == "" && a.Version == "" && a.License == "" && a.Lifecycle == ""
	}
	return false
}

func saveAsset(tx *sql.Tx, id string, a Asset) error {
	if a == (Asset{}) {
		_, err := tx.Exec("DELETE FROM asset_details WHERE id=?", id)
		return err
	}
	data, err := json.Marshal(a)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO asset_details(id,details) VALUES(?,?)
		ON CONFLICT(id) DO UPDATE SET details=excluded.details`, id, string(data))
	return err
}

func (s *Session) Assets() (map[string]Asset, error) {
	out := make(map[string]Asset)
	err := s.use(func(i *Inventory) error {
		rows, err := i.db.Query("SELECT id,details FROM asset_details")
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			var data []byte
			if err := rows.Scan(&id, &data); err != nil {
				return err
			}
			var a Asset
			if err := json.Unmarshal(data, &a); err != nil {
				return err
			}
			out[id] = a
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (i *Inventory) addWithDetails(r Record, o OT, a Asset) error {
	if o == (OT{}) && a == (Asset{}) {
		return i.Add(r)
	}
	tx, err := i.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := insertDetails(tx, r, o, a); err != nil {
		return err
	}
	return tx.Commit()
}

func insertDetails(tx *sql.Tx, r Record, o OT, a Asset) error {
	data, err := json.Marshal(o)
	if err != nil {
		return err
	}
	result, err := tx.Exec("INSERT INTO examples(id,label) VALUES(?,?) ON CONFLICT(id) DO NOTHING", r.ID, r.Label)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrDuplicate
	}
	if o != (OT{}) {
		if _, err := tx.Exec("INSERT INTO ot_details(id,details) VALUES(?,?)", r.ID, string(data)); err != nil {
			return err
		}
	}
	return saveAsset(tx, r.ID, a)
}
