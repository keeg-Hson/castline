package inventory

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
)

// OpenSavedDemo binds two fictional inventories to fixed local files. The
// trusted host supplies fresh, in-memory sign-in keys in Cedar, Birch order.
func OpenSavedDemo(dir string, cedar, birch DemoKey) (*Demo, error) {
	if cedar == (DemoKey{}) || birch == (DemoKey{}) || cedar == birch {
		return nil, errors.New("provide two distinct nonempty demo keys")
	}
	if dir == "" {
		return nil, errors.New("a dedicated inventory directory is required")
	}
	dir = filepath.Clean(dir)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return nil, errors.New("choose a private directory (mode 0700) without a symlink")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	roles := [2]string{"Cedar", "Birch"}
	paths := [2]string{filepath.Join(dir, "cedar.sqlite"), filepath.Join(dir, "birch.sqlite")}
	fresh := len(entries) == 0
	if fresh {
		for _, path := range paths {
			file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if err != nil {
				return nil, err
			}
			if err := file.Close(); err != nil {
				return nil, err
			}
		}
	} else {
		var first os.FileInfo
		for n, path := range paths {
			f, err := os.Lstat(path)
			if err != nil {
				return nil, fmt.Errorf("incomplete inventory directory, restore both account files: %w", err)
			}
			if !f.Mode().IsRegular() || f.Mode().Perm()&0077 != 0 || f.Size() == 0 {
				return nil, fmt.Errorf("expected a private, nonempty database at %s", path)
			}
			if n == 1 && os.SameFile(first, f) {
				return nil, errors.New("the two account databases must be different files")
			}
			first = f
			if err := checkOwner(path, roles[n]); err != nil {
				return nil, err
			}
		}
	}
	d, err := openStores(paths, [2]DemoKey{cedar, birch})
	if err != nil {
		return nil, err
	}
	if fresh {
		for n, role := range roles {
			db := d.accounts[n].store.db
			if _, err := db.Exec("CREATE TABLE local_owner (slot INTEGER PRIMARY KEY CHECK(slot=1), name TEXT NOT NULL)"); err != nil {
				d.Close()
				return nil, err
			}
			if _, err := db.Exec("INSERT INTO local_owner(slot,name) VALUES(1,?)", role); err != nil {
				d.Close()
				return nil, err
			}
		}
	}
	return d, nil
}

// Read the owner before opening the database for migrations or writes.
func checkOwner(path, role string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(abs), RawQuery: "mode=ro"}
	db, err := sql.Open("sqlite3", u.String())
	if err != nil {
		return err
	}
	defer db.Close()
	var owner string
	if err := db.QueryRow("SELECT name FROM local_owner WHERE slot=1").Scan(&owner); err != nil {
		return fmt.Errorf("read account identity in %s: %w", path, err)
	}
	if owner != role {
		return fmt.Errorf("account mismatch in %s, restore the matching database", path)
	}
	return nil
}
