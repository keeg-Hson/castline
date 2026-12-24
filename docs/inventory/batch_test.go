package inventory

import (
	"errors"
	"testing"
)

func TestBatchConflictRollback(t *testing.T) {
	s := signedIn(t)
	first, err := s.ReviewAsset(Record{"demo-08", "Panel"}, OT{Class: "HMI"}, Asset{Kind: "Hardware"})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := s.PreviewAsset(first); err != nil {
		t.Fatal(err)
	}
	second := reviewed(t, s, Record{"demo-09", "Second"})
	if err := approveExample(s, Record{"demo-09", "Concurrent"}); err != nil {
		t.Fatal(err)
	}
	batch := []Registration{first, second}
	if err := s.ApproveBatch(batch); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("expected conflict, got %v", err)
	}
	if err := s.ApproveBatch(batch); !errors.Is(err, ErrDecided) {
		t.Fatal("replayed batch")
	}
	if got, err := s.List(); err != nil || len(got) != 1 || got[0].Label != "Concurrent" {
		t.Fatal("partial import")
	}
	if got, err := s.History(); err != nil || len(got) != 1 {
		t.Fatal("partial history")
	}
	if got, err := s.Assets(); err != nil || len(got) != 0 {
		t.Fatal("partial assets")
	}
	if got, err := s.Equipment(); err != nil || len(got) != 0 {
		t.Fatal("partial OT")
	}
}

func TestBatchPreviewAndSession(t *testing.T) {
	s := signedIn(t)
	draft, err := s.Review(Record{"demo-07", "Panel"})
	if err != nil {
		t.Fatal(err)
	}
	batch := []Registration{draft}
	if err := s.ApproveBatch(batch); !errors.Is(err, ErrNeedsPreview) {
		t.Fatal("approved without preview")
	}
	if _, err := s.Preview(draft); err != nil {
		t.Fatal(err)
	}
	if err := signedIn(t).ApproveBatch(batch); !errors.Is(err, ErrAccess) {
		t.Fatal("accepted another account's draft")
	}
	s.Logout()
	if err := s.ApproveBatch(batch); !errors.Is(err, ErrAccess) {
		t.Fatal("approved after logout")
	}
}
