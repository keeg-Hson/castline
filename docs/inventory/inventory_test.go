package inventory

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
)

func openDemo(t *testing.T, path string) *Inventory {
	t.Helper()
	i, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := i.Close(); err != nil {
			t.Error(err)
		}
	})
	return i
}

func seed(t *testing.T) (*Inventory, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "example.sqlite")
	i := openDemo(t, path)
	if err := i.Add(Record{"demo-01", "Studio tablet"}); err != nil {
		t.Fatal(err)
	}
	return i, path
}

func checkLabel(t *testing.T, i *Inventory, want string) {
	t.Helper()
	got, err := i.Label("demo-01")
	if err != nil || got != want {
		t.Fatalf("got %q, %v; want %q", got, err, want)
	}
}

func TestReopen(t *testing.T) {
	i, path := seed(t)
	if err := i.Close(); err != nil {
		t.Fatal(err)
	}
	reopened := openDemo(t, path)
	var version int
	if err := reopened.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 1 {
		t.Fatalf("schema version %d, error %v", version, err)
	}
	checkLabel(t, reopened, "Studio tablet")
}

func TestDuplicatePreservesOriginal(t *testing.T) {
	i, _ := seed(t)
	if err := i.Add(Record{"demo-01", "Replacement"}); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("expected duplicate error, got %v", err)
	}
	checkLabel(t, i, "Studio tablet")
}

func TestMissingRecord(t *testing.T) {
	i, _ := seed(t)
	_, lookup := i.Label("demo-02")
	for _, err := range []error{lookup, i.Rename("demo-02", "Absent"), i.Delete("demo-02")} {
		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("expected missing record, got %v", err)
		}
	}
}

func TestRenameAndDelete(t *testing.T) {
	i, _ := seed(t)
	if err := i.Rename("demo-01", "Desk tablet"); err != nil {
		t.Fatal(err)
	}
	checkLabel(t, i, "Desk tablet")
	if err := i.Delete("demo-01"); err != nil {
		t.Fatal(err)
	}
	if _, err := i.Label("demo-01"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected deleted record to be absent, got %v", err)
	}
}

func TestInvalidInputRollsBackBatch(t *testing.T) {
	i, _ := seed(t)
	err := i.Add(Record{"demo-02", "Desk laptop"}, Record{"demo-03", "   "})
	if err == nil {
		t.Fatal("accepted a blank label")
	}
	if _, err := i.Label("demo-02"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected batch rollback, got %v", err)
	}
	checkLabel(t, i, "Studio tablet")
}
