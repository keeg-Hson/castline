package inventory

import (
	"errors"
	"strings"
)

var (
	ErrInvalidRecord = errors.New("use demo-00 through demo-99 and a nonblank label")
	ErrNeedsPreview  = errors.New("preview the record before approval")
	ErrDecided       = errors.New("registration already decided")
)

// Registration copies share one decision. The originating demo lock protects it.
type Registration struct{ state *decision }

type decision struct {
	owner  *Session
	record Record
	seen   bool
	done   bool
}

// Review returns a snapshot of the two fields that approval would store.
// Nothing is written until the originating session approves that exact snapshot.
func (s *Session) Review(r Record) (Registration, error) {
	var draft Registration
	err := s.use(func(_ *Inventory) error {
		if len(r.ID) != 7 || !strings.HasPrefix(r.ID, "demo-") ||
			r.ID[5] < '0' || r.ID[5] > '9' || r.ID[6] < '0' || r.ID[6] > '9' ||
			strings.TrimSpace(r.Label) == "" || strings.ContainsRune(r.Label, 0) {
			return ErrInvalidRecord
		}
		draft.state = &decision{owner: s, record: r}
		return nil
	})
	return draft, err
}

func (s *Session) Preview(draft Registration) (Record, error) {
	var r Record
	err := s.withDraft(draft, func(_ *Inventory, d *decision) error {
		d.seen = true
		r = d.record
		return nil
	})
	return r, err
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
		return i.Add(d.record)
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
