package inventory

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestOTValidation(t *testing.T) {
	s := signedIn(t)
	for _, o := range []OT{
		{Class: "invalid"}, {Criticality: "Extreme"}, {Maker: "bad\nvalue"},
		{Model: strings.Repeat("a", 49)}, {Serviced: "2026-02-29"},
		{Serviced: "2026-12-01", NextReview: "2026-11-30"},
	} {
		if _, err := s.ReviewOT(Record{"demo-07", "Test"}, o); !errors.Is(err, ErrOT) {
			t.Fatalf("invalid details accepted: %+v, %v", o, err)
		}
	}
}

func TestOTRollback(t *testing.T) {
	s := signedIn(t)
	draft, err := s.ReviewOT(Record{"demo-07", "Test"}, OT{Class: "PLC"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Preview(draft); !errors.Is(err, ErrNeedsPreview) {
		t.Fatal("plain preview allowed hidden equipment")
	}
	if _, _, err := s.PreviewOT(draft); err != nil {
		t.Fatal(err)
	}
	if _, err := s.owner.store.db.Exec("DROP TABLE ot_details"); err != nil {
		t.Fatal(err)
	}
	if err := s.Approve(draft); err == nil {
		t.Fatal("unexpected approval without metadata storage")
	}
	if rows, err := s.List(); err != nil || len(rows) != 0 {
		t.Fatalf("record rollback: %v %v", rows, err)
	}
	if events, err := s.History(); err != nil || len(events) != 0 {
		t.Fatalf("history rollback: %v %v", events, err)
	}
}

func TestOTUpgradeAndRestart(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "private")
	a, b := demoKey(t), demoKey(t)
	d := savedPair(t, dir, a, b)
	s := login(t, d, a)
	if err := approveExample(s, Record{"demo-01", "Original"}); err != nil {
		t.Fatal(err)
	}
	// Simulate an rc.4 account with history and no equipment schema.
	if _, err := s.owner.store.db.Exec("DROP TRIGGER remove_ot; DROP TABLE ot_details"); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	d = savedPair(t, dir, a, b)
	s = login(t, d, a)
	if equipment, err := s.Equipment(); err != nil || len(equipment) != 0 {
		t.Fatalf("legacy record classified: %v %v", equipment, err)
	}
	want := OT{Class: "HMI", Criticality: "Unknown", NextReview: "2027-02-01"}
	r := Record{"demo-07", "Training panel"}
	draft, err := s.ReviewOT(r, want)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.PreviewOT(draft); err != nil {
		t.Fatal(err)
	}
	if err := s.Approve(draft); err != nil {
		t.Fatal(err)
	}
	if err := s.Revoke(r.ID); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	d = savedPair(t, dir, a, b)
	s = login(t, d, a)
	if got, err := s.Equipment(); err != nil || len(got) != 1 || got[r.ID] != want {
		t.Fatalf("unexpected equipment after restart: %v %v", got, err)
	}
	if events, err := s.History(); err != nil || len(events) != 3 ||
		events[0].Action != "Revoked" || events[2].Label != "Original" {
		t.Fatalf("history changed: %v %v", events, err)
	}
}
