package inventory

import (
	"errors"
	"testing"
	"time"
)

func signedIn(t *testing.T) *Session {
	t.Helper()
	key := demoKey(t)
	return login(t, fixture(t, t.TempDir(), key, demoKey(t)), key)
}

func reviewed(t *testing.T, s *Session, r Record) Registration {
	t.Helper()
	draft, err := s.Review(r)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.Preview(draft); err != nil || got != r {
		t.Fatalf("preview = %v, %v; want %v", got, err, r)
	}
	return draft
}

func emptyInventory(t *testing.T, s *Session) {
	t.Helper()
	if rows, err := s.List(); err != nil || len(rows) != 0 {
		t.Fatalf("expected empty inventory, got %v, %v", rows, err)
	}
}

func TestRegistrationPreview(t *testing.T) {
	s := signedIn(t)
	want := Record{"demo-01", "Studio tablet"}
	draft, err := s.Review(want)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Approve(draft); !errors.Is(err, ErrNeedsPreview) {
		t.Fatalf("approval before preview: %v", err)
	}
	got, err := s.Preview(draft)
	if err != nil || got != want {
		t.Fatalf("unexpected preview %v, %v", got, err)
	}
	got.Label = "Edited copy"
	emptyInventory(t, s)
	if err := s.Approve(draft); err != nil {
		t.Fatal(err)
	}
	if rows, err := s.List(); err != nil || len(rows) != 1 || rows[0] != want {
		t.Fatalf("unexpected saved record %v, %v", rows, err)
	}
}

func TestRegistrationCancel(t *testing.T) {
	s := signedIn(t)
	draft := reviewed(t, s, Record{"demo-02", "Lamp"})
	copyOfDraft := draft
	if err := s.Cancel(draft); err != nil {
		t.Fatal(err)
	}
	if err := s.Approve(copyOfDraft); !errors.Is(err, ErrDecided) {
		t.Fatalf("approval after cancellation: %v", err)
	}
	emptyInventory(t, s)
}

func TestRegistrationDuplicate(t *testing.T) {
	s := signedIn(t)
	r := Record{"demo-08", "Original"}
	if err := approveExample(s, r); err != nil {
		t.Fatal(err)
	}
	draft := reviewed(t, s, Record{r.ID, "Replacement"})
	if err := s.Approve(draft); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("duplicate approval: %v", err)
	}
	if label, err := s.Label(r.ID); err != nil || label != r.Label {
		t.Fatalf("original changed: %q, %v", label, err)
	}
	if err := s.Approve(draft); !errors.Is(err, ErrDecided) {
		t.Fatalf("replayed duplicate: %v", err)
	}
}

func TestRegistrationIsolation(t *testing.T) {
	a, b := demoKey(t), demoKey(t)
	d := fixture(t, t.TempDir(), a, b)
	first, second := login(t, d, a), login(t, d, b)
	draft := reviewed(t, first, Record{"demo-03", "Desk"})
	_, read := second.Preview(draft)
	for _, err := range []error{read, second.Cancel(draft), second.Approve(draft), first.Approve(Registration{})} {
		if !errors.Is(err, ErrAccess) {
			t.Fatalf("expected access denial, got %v", err)
		}
	}
	if err := first.Approve(draft); err != nil {
		t.Fatal(err)
	}
	emptyInventory(t, second)
}

func TestRegistrationExpiredSession(t *testing.T) {
	key := demoKey(t)
	d := fixture(t, t.TempDir(), key, demoKey(t))
	now := time.Unix(100, 0)
	d.now = func() time.Time { return now }
	s := login(t, d, key)
	draft := reviewed(t, s, Record{"demo-04", "Monitor"})
	now = now.Add(lifetime)
	if err := s.Approve(draft); !errors.Is(err, ErrAccess) {
		t.Fatalf("expired approval: %v", err)
	}
	fresh := login(t, d, key)
	if err := fresh.Approve(draft); !errors.Is(err, ErrAccess) {
		t.Fatalf("transferred draft: %v", err)
	}
	emptyInventory(t, fresh)
}

func TestRegistrationInvalidInput(t *testing.T) {
	s := signedIn(t)
	for _, r := range []Record{{"", "Desk"}, {"demo-1x", "Desk"}, {"demo-10", " \t "}, {"demo-10", "a\x00b"}} {
		if _, err := s.Review(r); !errors.Is(err, ErrInvalidRecord) {
			t.Fatalf("review %q: %v", r, err)
		}
	}
	emptyInventory(t, s)
}

func TestRegistrationConcurrentApproval(t *testing.T) {
	s := signedIn(t)
	draft := reviewed(t, s, Record{"demo-05", "Printer"})
	results := make(chan error, 2)
	for n := 0; n < 2; n++ {
		go func() { results <- s.Approve(draft) }()
	}
	a, b := <-results, <-results
	if a != nil {
		a, b = b, a
	}
	if a != nil || !errors.Is(b, ErrDecided) {
		t.Fatalf("expected one approval and one rejection, got %v, %v", a, b)
	}
	if rows, err := s.List(); err != nil || len(rows) != 1 {
		t.Fatalf("unexpected inventory %v, %v", rows, err)
	}
}
