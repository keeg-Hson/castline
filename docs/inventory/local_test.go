package inventory

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func savedPair(t *testing.T, dir string, a, b DemoKey) *Demo {
	t.Helper()
	d, err := OpenSavedDemo(dir, a, b)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func TestSavedRestart(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "private")
	a, b := demoKey(t), demoKey(t)
	d := savedPair(t, dir, a, b)
	cedar, birch := login(t, d, a), login(t, d, b)
	for s, label := range map[*Session]string{cedar: "Radio", birch: "Lamp"} {
		if err := approveExample(s, Record{"demo-07", label}); err != nil {
			t.Fatal(err)
		}
	}
	if err := cedar.Revoke("demo-07"); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	x, y := demoKey(t), demoKey(t)
	next := savedPair(t, dir, x, y)
	if _, err := next.SignIn(a); !errors.Is(err, ErrAccess) {
		t.Fatal("old credential worked after restart")
	}
	for key, label := range map[DemoKey]string{x: "Radio", y: "Lamp"} {
		s := login(t, next, key)
		if got, err := s.Label("demo-07"); err != nil || got != label {
			t.Fatalf("expected %q, got %q, %v", label, got, err)
		}
		events, err := s.History()
		if err != nil {
			t.Fatal(err)
		}
		if key == x && (len(events) != 2 || events[0].Action != "Revoked" || events[1].Action != "Registered") {
			t.Fatalf("wrong Cedar history: %v", events)
		}
		if key == y && (len(events) != 1 || events[0].Action != "Registered") {
			t.Fatalf("wrong Birch history: %v", events)
		}
	}
}

func TestSavedRejectsBrokenPair(t *testing.T) {
	for _, mode := range []string{"missing", "swapped", "shared", "symlink"} {
		t.Run(mode, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "private")
			d := savedPair(t, dir, demoKey(t), demoKey(t))
			if err := d.Close(); err != nil {
				t.Fatal(err)
			}
			c := filepath.Join(dir, "cedar.sqlite")
			b := filepath.Join(dir, "birch.sqlite")
			other := filepath.Join(dir, "other")
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			must(os.Rename(c, other))
			switch mode {
			case "swapped":
				must(os.Rename(b, c))
				must(os.Rename(other, b))
			case "shared":
				must(os.Link(b, c))
			case "symlink":
				must(os.Symlink(other, c))
			}
			if opened, err := OpenSavedDemo(dir, demoKey(t), demoKey(t)); err == nil {
				opened.Close()
				t.Fatal("accepted a broken pair")
			}
			if mode == "missing" {
				if _, err := os.Stat(c); !errors.Is(err, os.ErrNotExist) {
					t.Fatal("missing account silently recreated")
				}
			}
		})
	}
}

func TestSavedRejectsSharedDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if d, err := OpenSavedDemo(dir, demoKey(t), demoKey(t)); err == nil {
		d.Close()
		t.Fatal("accepted a publicly readable directory")
	}
}
