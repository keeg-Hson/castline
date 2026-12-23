package inventory

import (
	"database/sql"
	"errors"
	"testing"
	"time"
)

func demoKey(t *testing.T) DemoKey {
	t.Helper()
	k, err := NewDemoKey()
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func fixture(t *testing.T, dir string, a, b DemoKey) *Demo {
	t.Helper()
	d, err := OpenDemo(dir, a, b)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := d.Close(); err != nil {
			t.Error(err)
		}
	})
	return d
}

func login(t *testing.T, d *Demo, key DemoKey) *Session {
	t.Helper()
	s, err := d.SignIn(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func approveExample(s *Session, r Record) error {
	draft, err := s.Review(r)
	if err != nil {
		return err
	}
	if _, err := s.Preview(draft); err != nil {
		return err
	}
	return s.Approve(draft)
}

func denied(t *testing.T, s *Session) {
	t.Helper()
	_, listErr := s.List()
	_, readErr := s.Label("demo-01")
	for _, err := range []error{
		listErr, readErr, approveExample(s, Record{"demo-02", "Lamp"}),
		s.Rename("demo-01", "Other"), s.Delete("demo-01"),
	} {
		if !errors.Is(err, ErrAccess) {
			t.Fatalf("expected sign-in requirement, got %v", err)
		}
	}
}

func TestAccessRequiresSignIn(t *testing.T) {
	d := fixture(t, t.TempDir(), demoKey(t), demoKey(t))
	for _, k := range []DemoKey{{}, demoKey(t)} {
		s, err := d.SignIn(k)
		if s != nil || !errors.Is(err, ErrAccess) {
			t.Fatal("unexpected result for invalid key")
		}
	}
	denied(t, nil)
	denied(t, &Session{})
}

func TestAccessRejectsInvalidSetup(t *testing.T) {
	key := demoKey(t)
	for _, other := range []DemoKey{{}, key} {
		if d, err := OpenDemo(t.TempDir(), key, other); err == nil {
			d.Close()
			t.Fatal("accepted empty or duplicate key")
		}
	}
}

func TestAccessAccountIsolation(t *testing.T) {
	a, b := demoKey(t), demoKey(t)
	d := fixture(t, t.TempDir(), a, b)
	alice, bob := login(t, d, a), login(t, d, b)
	record := Record{"demo-01", "Studio tablet"}
	if err := approveExample(alice, record); err != nil {
		t.Fatal(err)
	}
	if rows, err := bob.List(); err != nil || len(rows) != 0 {
		t.Fatalf("expected an empty list, got %v, %v", rows, err)
	}
	_, read := bob.Label(record.ID)
	for _, err := range []error{read, bob.Rename(record.ID, "Other"), bob.Delete(record.ID)} {
		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("expected missing record, got %v", err)
		}
	}
	if err := approveExample(bob, Record{record.ID, "Second tablet"}); err != nil {
		t.Fatal(err)
	}
	if err := bob.Rename(record.ID, "Desk tablet"); err != nil {
		t.Fatal(err)
	}
	if label, err := bob.Label(record.ID); err != nil || label != "Desk tablet" {
		t.Fatalf("unexpected second label %q, %v", label, err)
	}
	if err := bob.Delete(record.ID); err != nil {
		t.Fatal(err)
	}
	if rows, err := alice.List(); err != nil || len(rows) != 1 || rows[0] != record {
		t.Fatalf("first inventory changed: %v, %v", rows, err)
	}
}

func TestAccessLogoutAndReplacement(t *testing.T) {
	a, b := demoKey(t), demoKey(t)
	d := fixture(t, t.TempDir(), a, b)
	old, other := login(t, d, a), login(t, d, b)
	current := login(t, d, a)
	denied(t, old)
	old.Logout()
	if _, err := current.List(); err != nil {
		t.Fatal(err)
	}
	current.Logout()
	denied(t, current)
	if _, err := other.List(); err != nil {
		t.Fatal(err)
	}
}

func TestAccessExpiry(t *testing.T) {
	a := demoKey(t)
	d := fixture(t, t.TempDir(), a, demoKey(t))
	now := time.Unix(100, 0)
	d.now = func() time.Time { return now }
	s := login(t, d, a)
	now = now.Add(15*time.Minute - time.Nanosecond)
	if _, err := s.List(); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Nanosecond)
	denied(t, s)
}

func TestAccessRestart(t *testing.T) {
	dir := t.TempDir()
	a, b := demoKey(t), demoKey(t)
	d := fixture(t, dir, a, b)
	s := login(t, d, a)
	if err := approveExample(s, Record{"demo-01", "Studio tablet"}); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	denied(t, s)
	if _, err := d.SignIn(a); !errors.Is(err, ErrAccess) {
		t.Fatal("closed demo allowed sign-in")
	}
	next := fixture(t, dir, b, a)
	if label, err := login(t, next, a).Label("demo-01"); err != nil || label != "Studio tablet" {
		t.Fatalf("record not restored: %q, %v", label, err)
	}
	if rows, err := login(t, next, b).List(); err != nil || len(rows) != 0 {
		t.Fatalf("second inventory changed: %v, %v", rows, err)
	}
}
