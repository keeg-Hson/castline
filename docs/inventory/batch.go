package inventory

// ApproveBatch consumes reviewed new registrations together. A uniqueness
// conflict at commit time rolls back every insert and its history event.
func (s *Session) ApproveBatch(drafts []Registration) error {
	return s.use(func(i *Inventory) error {
		if len(drafts) == 0 || len(drafts) > 100 {
			return ErrInvalidRecord
		}
		for _, draft := range drafts {
			d := draft.state
			if d == nil || d.owner != s || d.revision != 0 {
				return ErrAccess
			}
			if d.done {
				return ErrDecided
			}
			if !d.seen {
				return ErrNeedsPreview
			}
		}
		for _, draft := range drafts {
			draft.state.done = true
		}
		tx, err := i.db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		for _, draft := range drafts {
			d := draft.state
			if err := insertDetails(tx, d.record, d.ot, d.asset); err != nil {
				return err
			}
		}
		return tx.Commit()
	})
}
