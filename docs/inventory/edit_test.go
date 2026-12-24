package inventory

import (
	"errors"
	"testing"
)

func editFixture(t *testing.T) (*Session, Record, int64) {
	t.Helper()
	s := signedIn(t)
	r := Record{"demo-07", "Original"}
	if err := approveExample(s, r); err != nil {
		t.Fatal(err)
	}
	events, err := s.History()
	if err != nil || len(events) != 1 {
		t.Fatalf("registration: %v %v", events, err)
	}
	return s, r, events[0].Seq
}

func TestEditConflict(t *testing.T) {
	s, r, revision := editFixture(t)
	r.Label = "First"
	draft, err := s.ReviewEdit(r, OT{}, revision)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Approve(draft); !errors.Is(err, ErrNeedsPreview) {
		t.Fatal("approved before preview")
	}
	if _, _, err := s.PreviewOT(draft); err != nil {
		t.Fatal(err)
	}
	if err := s.Rename(r.ID, "Second"); err != nil {
		t.Fatal(err)
	}
	if err := s.Approve(draft); !errors.Is(err, ErrStaleEdit) {
		t.Fatalf("stale edit: %v", err)
	}
	if got, err := s.Label(r.ID); err != nil || got != "Second" {
		t.Fatal("overwrote newer record")
	}
}

func TestEditRollback(t *testing.T) {
	s, r, revision := editFixture(t)
	r.Label = "Replacement"
	draft, err := s.ReviewEdit(r, OT{Class: "PLC"}, revision)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.PreviewOT(draft); err != nil {
		t.Fatal(err)
	}
	if _, err := s.owner.store.db.Exec("DROP TABLE reviewed_edits"); err != nil {
		t.Fatal(err)
	}
	if err := s.Approve(draft); err == nil {
		t.Fatal("committed without history")
	}
	if got, err := s.Label(r.ID); err != nil || got != "Original" {
		t.Fatal("label was not rolled back")
	}
	if got, err := s.Equipment(); err != nil || len(got) != 0 {
		t.Fatal("details were not rolled back")
	}
	var n int
	if err := s.owner.store.db.QueryRow("SELECT COUNT(*) FROM activity").Scan(&n); err != nil || n != 1 {
		t.Fatal("history was not rolled back")
	}
}
