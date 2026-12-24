package inventory

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

var (
	ErrStaleEdit     = errors.New("record changed, refresh and review again")
	ErrUnchanged     = errors.New("change the name or equipment details before previewing")
	ErrInvalidRecord = errors.New("use demo-00 through demo-99 and a nonblank label")
	ErrNeedsPreview  = errors.New("preview the record before approval")
	ErrDecided       = errors.New("registration already decided")
)

// Registration copies share one decision. The originating demo lock protects it.
type Registration struct{ state *decision }

type decision struct {
	owner    *Session
	revision int64
	record   Record
	ot       OT
	seen     bool
	done     bool
}

// Review returns a snapshot of the two fields that approval would store.
// Nothing is written until the originating session approves that exact snapshot.
func (s *Session) Review(r Record) (Registration, error) {
	return s.ReviewOT(r, OT{})
}

// ReviewOT binds the optional equipment fields to the same single-use decision.
func (s *Session) ReviewOT(r Record, ot OT) (Registration, error) {
	var draft Registration
	err := s.use(func(_ *Inventory) error {
		if len(r.ID) != 7 || !strings.HasPrefix(r.ID, "demo-") ||
			r.ID[5] < '0' || r.ID[5] > '9' || r.ID[6] < '0' || r.ID[6] > '9' ||
			strings.TrimSpace(r.Label) == "" || strings.ContainsRune(r.Label, 0) {
			return ErrInvalidRecord
		}
		if !ot.valid() {
			return ErrOT
		}
		draft.state = &decision{owner: s, record: r, ot: ot}
		return nil
	})
	return draft, err
}

func (s *Session) Preview(draft Registration) (Record, error) {
	r, _, err := s.preview(draft, false)
	return r, err
}

// PreviewOT returns the exact record and equipment snapshot approval will save.
func (s *Session) PreviewOT(draft Registration) (Record, OT, error) {
	return s.preview(draft, true)
}

func (s *Session) preview(draft Registration, includeOT bool) (Record, OT, error) {
	var r Record
	var ot OT
	err := s.withDraft(draft, func(_ *Inventory, d *decision) error {
		if !includeOT && d.ot != (OT{}) {
			return ErrNeedsPreview
		}
		ot = d.ot
		d.seen = true
		r = d.record
		return nil
	})
	return r, ot, err
}

func (s *Session) Cancel(draft Registration) error {
	return s.withDraft(draft, func(_ *Inventory, d *decision) error {
		d.done = true
		return nil
	})
}

// Approve consumes the draft even if insertion fails. A retry needs a new review.
func (s *Session) Approve(draft Registration) error {
	return s.withDraft(draft, func(i *Inventory, d *decision) error {
		if !d.seen {
			return ErrNeedsPreview
		}
		d.done = true
		if d.revision != 0 {
			return i.applyEdit(d)
		}
		return i.addWithOT(d.record, d.ot)
	})
}

func (s *Session) withDraft(draft Registration, fn func(*Inventory, *decision) error) error {
	return s.use(func(i *Inventory) error {
		d := draft.state
		if d == nil || d.owner != s {
			return ErrAccess
		}
		if d.done {
			return ErrDecided
		}
		return fn(i, d)
	})
}

// ReviewEdit binds the proposed values to the last event the editor saw.
func (s *Session) ReviewEdit(r Record, ot OT, revision int64) (Registration, error) {
	draft, err := s.ReviewOT(r, ot)
	if err != nil {
		return Registration{}, err
	}
	err = s.withDraft(draft, func(i *Inventory, d *decision) error {
		var label, details, action string
		var seq int64
		err := i.db.QueryRow(`SELECT e.label,COALESCE(o.details,'{}'),a.seq,a.action
			FROM examples e LEFT JOIN ot_details o ON e.id=o.id
			JOIN activity a ON e.id=a.id WHERE e.id=? ORDER BY a.seq DESC LIMIT 1`, r.ID).
			Scan(&label, &details, &seq, &action)
		if err != nil {
			return err
		}
		if action == "Revoked" {
			return ErrRevoked
		}
		if revision <= 0 || revision != seq {
			return ErrStaleEdit
		}
		var previous OT
		if err := json.Unmarshal([]byte(details), &previous); err != nil {
			return err
		}
		if r.Label == label && ot == previous {
			return ErrUnchanged
		}
		d.revision = seq
		return nil
	})
	if err != nil {
		return Registration{}, err
	}
	return draft, nil
}

func (i *Inventory) applyEdit(d *decision) error {
	tx, err := i.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	id := d.record.ID
	// The existing label trigger emits exactly one history row, even for
	// metadata-only edits. Mark that row as an edit for the history view.
	err = changed(tx.Exec(`UPDATE examples SET label=? WHERE id=?
		AND (SELECT MAX(seq) FROM activity WHERE id=?)=?
		AND NOT EXISTS (SELECT 1 FROM activity WHERE id=? AND action='Revoked')`,
		d.record.Label, id, id, d.revision, id))
	if errors.Is(err, sql.ErrNoRows) {
		return ErrStaleEdit
	}
	if err != nil {
		return err
	}
	if d.ot == (OT{}) {
		_, err = tx.Exec("DELETE FROM ot_details WHERE id=?", id)
	} else {
		data, marshalErr := json.Marshal(d.ot)
		if marshalErr != nil {
			return marshalErr
		}
		_, err = tx.Exec(`INSERT INTO ot_details(id,details) VALUES(?,?)
			ON CONFLICT(id) DO UPDATE SET details=excluded.details`, id, string(data))
	}
	if err != nil {
		return err
	}
	if err := changed(tx.Exec(`INSERT INTO reviewed_edits(seq)
		SELECT seq FROM activity WHERE id=? AND seq>? AND action='Renamed'`, id, d.revision)); err != nil {
		return err
	}
	return tx.Commit()
}
