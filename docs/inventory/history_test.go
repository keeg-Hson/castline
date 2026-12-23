package inventory

import (
	"database/sql"
	"errors"
	"testing"
)

func TestHistoryReopen(t *testing.T) {
	dir := t.TempDir()
	a, b := demoKey(t), demoKey(t)
	d := fixture(t, dir, a, b)
	s := login(t, d, a)
	r := Record{"demo-03", "Desk"}
	if err := approveExample(s, r); err != nil {
		t.Fatal(err)
	}
	if err := s.Revoke(r.ID); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	fresh := login(t, fixture(t, dir, a, b), a)
	events, err := fresh.History()
	if err != nil || len(events) != 2 {
		t.Fatalf("history after reopen: %v, %v", events, err)
	}
	for i, action := range []string{"Revoked", "Registered"} {
		e := events[i]
		if e.ID != r.ID || e.Label != r.Label || e.Action != action || e.At == nil || e.At.IsZero() {
			t.Fatalf("unexpected event: %+v", e)
		}
	}
	if err := fresh.Rename(r.ID, "Other"); err == nil {
		t.Fatal("renamed a revoked record")
	}
	if err := fresh.Delete(r.ID); err == nil {
		t.Fatal("deleted a revoked record")
	}
	if label, err := fresh.Label(r.ID); err != nil || label != r.Label {
		t.Fatal("lost revoked record")
	}
}

func TestHistoryIsolation(t *testing.T) {
	a, b := demoKey(t), demoKey(t)
	d := fixture(t, t.TempDir(), a, b)
	first, second := login(t, d, a), login(t, d, b)
	if err := approveExample(first, Record{"demo-08", "Desk"}); err != nil {
		t.Fatal(err)
	}
	if err := second.Revoke("demo-08"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected missing record, got %v", err)
	}
	if events, err := second.History(); err != nil || len(events) != 0 {
		t.Fatalf("unexpected second history: %v, %v", events, err)
	}
	first.Logout()
	if _, err := first.History(); !errors.Is(err, ErrAccess) {
		t.Fatal("logged-out session read history")
	}
	if err := first.Revoke("demo-08"); !errors.Is(err, ErrAccess) {
		t.Fatal("logged-out session revoked a record")
	}
}

func TestHistoryConcurrentRevocation(t *testing.T) {
	s := signedIn(t)
	r := Record{"demo-04", "Lamp"}
	if err := approveExample(s, r); err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	for n := 0; n < 2; n++ {
		go func() { results <- s.Revoke(r.ID) }()
	}
	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}
	if first != nil || !errors.Is(second, ErrRevoked) {
		t.Fatalf("expected one revocation, got %v, %v", first, second)
	}
	if events, err := s.History(); err != nil || len(events) != 2 {
		t.Fatalf("unexpected history: %v, %v", events, err)
	}
}

func TestHistoryRollback(t *testing.T) {
	s := signedIn(t)
	err := s.owner.store.Add(Record{"demo-01", "Lamp"}, Record{"demo-02", " "})
	if err == nil {
		t.Fatal("invalid batch succeeded")
	}
	if events, err := s.History(); err != nil || len(events) != 0 {
		t.Fatalf("rollback retained events: %v, %v", events, err)
	}
}
