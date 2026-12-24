package inventory

import (
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// OT contains only manually entered descriptions of fictional equipment.
// Empty fields mean unspecified. Copies are independent approval snapshots.
type OT struct {
	Class       string
	Maker       string
	Model       string
	Firmware    string
	Facility    string
	Zone        string
	Criticality string
	Serviced    string
	NextReview  string
	Notes       string
}

var ErrOT = errors.New("check equipment class, criticality, field lengths and maintenance dates")

func (o OT) valid() bool {
	switch o.Class {
	case "", "PLC", "HMI", "RTU", "SCADA server", "Engineering workstation", "Other":
	default:
		return false
	}
	switch o.Criticality {
	case "", "Unknown", "Low", "Medium", "High", "Critical":
	default:
		return false
	}
	for _, v := range []string{o.Maker, o.Model, o.Firmware, o.Facility, o.Zone, o.Notes} {
		if !utf8.ValidString(v) || utf8.RuneCountInString(v) > 48 ||
			strings.TrimSpace(v) != v || strings.IndexFunc(v, unicode.IsControl) >= 0 {
			return false
		}
	}
	for _, v := range []string{o.Serviced, o.NextReview} {
		if v != "" {
			if date, err := time.Parse(time.DateOnly, v); err != nil || date.Year() == 0 {
				return false
			}
		}
	}
	return o.Serviced == "" || o.NextReview == "" || o.NextReview >= o.Serviced
}

func (i *Inventory) addWithOT(r Record, o OT) error {
	if o == (OT{}) {
		return i.Add(r)
	}
	data, err := json.Marshal(o)
	if err != nil {
		return err
	}
	tx, err := i.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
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
	if _, err := tx.Exec("INSERT INTO ot_details(id,details) VALUES(?,?)", r.ID, string(data)); err != nil {
		return err
	}
	return tx.Commit()
}

// Equipment returns a detached map for this account, including revoked items.
func (s *Session) Equipment() (map[string]OT, error) {
	out := make(map[string]OT)
	err := s.use(func(i *Inventory) error {
		rows, err := i.db.Query("SELECT id,details FROM ot_details")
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
			var o OT
			if err := json.Unmarshal(data, &o); err != nil {
				return err
			}
			out[id] = o
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
