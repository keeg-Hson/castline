package inventory

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestAssetValidation(t *testing.T) {
	s := signedIn(t)
	for _, a := range []Asset{
		{Kind: "Invalid"}, {Publisher: "Missing kind"}, {Kind: "Hardware", Publisher: "Invalid"},
		{Kind: "Software", Tag: "Invalid"}, {Kind: "Software", Lifecycle: "Invalid"},
		{Kind: "Software", License: "Invalid"}, {Kind: "Hardware", Device: "Invalid"},
		{Kind: "Hardware", Model: strings.Repeat("x", 49)}, {Kind: "Hardware", Tag: "a\nb"},
	} {
		if _, err := s.ReviewAsset(Record{"demo-07", "Test"}, OT{}, a); !errors.Is(err, ErrAsset) {
			t.Fatalf("invalid asset accepted: %+v, %v", a, err)
		}
	}
}

func TestAssetUpgradeAndRestart(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "private")
	a, b := demoKey(t), demoKey(t)
	d := savedPair(t, dir, a, b)
	s := login(t, d, a)
	if err := approveExample(s, Record{"demo-01", "Legacy"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.owner.store.db.Exec("DROP TRIGGER remove_asset; DROP TABLE asset_details"); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	d = savedPair(t, dir, a, b)
	s = login(t, d, a)
	r := Record{"demo-07", "Panel"}
	want := Asset{Kind: "Hardware", Manufacturer: "Training", Model: "P1", Tag: "A7"}
	ot := OT{Class: "HMI"}
	draft, err := s.ReviewAsset(r, ot, want)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.PreviewOT(draft); !errors.Is(err, ErrNeedsPreview) {
		t.Fatal("partial preview accepted")
	}
	if _, _, got, err := s.PreviewAsset(draft); err != nil || got != want {
		t.Fatal("asset preview mismatch")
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
	if assets, err := s.Assets(); err != nil || len(assets) != 1 || assets[r.ID] != want {
		t.Fatalf("unexpected types after restart: %v, %v", assets, err)
	}
	if details, err := s.Equipment(); err != nil || details[r.ID] != ot {
		t.Fatal("lost OT overlay")
	}
	if label, err := s.Label("demo-01"); err != nil || label != "Legacy" {
		t.Fatal("legacy record missing")
	}
}

func TestAssetRollback(t *testing.T) {
	s := signedIn(t)
	draft, err := s.ReviewAsset(Record{"demo-07", "Test"}, OT{Class: "HMI"}, Asset{Kind: "Hardware"})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := s.PreviewAsset(draft); err != nil {
		t.Fatal(err)
	}
	if _, err := s.owner.store.db.Exec("DROP TABLE asset_details"); err != nil {
		t.Fatal(err)
	}
	if err := s.Approve(draft); err == nil {
		t.Fatal("saved without asset storage")
	}
	if rows, err := s.List(); err != nil || len(rows) != 0 {
		t.Fatal("record survived rollback")
	}
	if rows, err := s.Equipment(); err != nil || len(rows) != 0 {
		t.Fatal("OT survived rollback")
	}
	if events, err := s.History(); err != nil || len(events) != 0 {
		t.Fatal("event survived rollback")
	}
}
