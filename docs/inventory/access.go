package inventory

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var ErrAccess = errors.New("sign-in required")

// DemoKey is a randomly generated local credential, never a user password.
type DemoKey [32]byte

func NewDemoKey() (DemoKey, error) {
	var key DemoKey
	_, err := rand.Read(key[:])
	return key, err
}

const lifetime = 15 * time.Minute

// Demo is a trusted, offline two-account fixture. Only pass Sessions to users.
type Demo struct {
	mu       sync.Mutex
	accounts [2]account
	now      func() time.Time
	closed   bool
}

type account struct {
	digest [32]byte
	store  *Inventory
	active *Session
}

// Session is an in-process handle. A new sign-in replaces the previous handle.
type Session struct {
	demo    *Demo
	owner   *account
	expires time.Time
}

// OpenDemo takes a private directory and two keys from the trusted demo host.
// Each key consistently selects its own database across restarts.
func OpenDemo(dir string, first, second DemoKey) (*Demo, error) {
	if first == (DemoKey{}) || second == (DemoKey{}) || first == second {
		return nil, errors.New("provide two distinct nonempty demo keys")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := func(key DemoKey) string {
		return filepath.Join(dir, fmt.Sprintf("example-%x.sqlite", sha256.Sum256(key[:])))
	}
	return openStores([2]string{path(first), path(second)}, [2]DemoKey{first, second})
}

func openStores(paths [2]string, keys [2]DemoKey) (*Demo, error) {
	d := &Demo{now: time.Now}
	for n, key := range keys {
		digest := sha256.Sum256(key[:])
		store, err := Open(paths[n])
		if err != nil {
			d.Close()
			return nil, err
		}
		d.accounts[n] = account{digest: digest, store: store}
		if err := store.enableHistory(); err != nil {
			d.Close()
			return nil, err
		}
	}
	return d, nil
}

func (d *Demo) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return nil
	}
	d.closed = true
	var err error
	for n := range d.accounts {
		a := &d.accounts[n]
		a.active = nil
		if a.store != nil {
			err = errors.Join(err, a.store.Close())
		}
	}
	return err
}

func (d *Demo) SignIn(key DemoKey) (*Session, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	digest := sha256.Sum256(key[:])
	for n := range d.accounts {
		a := &d.accounts[n]
		if !d.closed && subtle.ConstantTimeCompare(digest[:], a.digest[:]) == 1 {
			s := &Session{demo: d, owner: a, expires: d.now().Add(lifetime)}
			a.active = s
			return s, nil
		}
	}
	return nil, ErrAccess
}

func (s *Session) Logout() {
	if s == nil || s.demo == nil {
		return
	}
	s.demo.mu.Lock()
	defer s.demo.mu.Unlock()
	if s.owner.active == s {
		s.owner.active = nil
	}
}

// Keep the check and operation together so logout cannot race a pending write.
func (s *Session) use(fn func(*Inventory) error) error {
	if s == nil || s.demo == nil {
		return ErrAccess
	}
	d := s.demo
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed || s.owner.active != s || !d.now().Before(s.expires) {
		return ErrAccess
	}
	return fn(s.owner.store)
}

func (s *Session) Rename(id, label string) error {
	return s.use(func(i *Inventory) error { return i.Rename(id, label) })
}

func (s *Session) Delete(id string) error {
	return s.use(func(i *Inventory) error { return i.Delete(id) })
}

func (s *Session) Label(id string) (string, error) {
	var label string
	err := s.use(func(i *Inventory) error {
		var err error
		label, err = i.Label(id)
		return err
	})
	return label, err
}

func (s *Session) List() ([]Record, error) {
	var records []Record
	err := s.use(func(i *Inventory) error {
		rows, err := i.db.Query("SELECT id, label FROM examples ORDER BY id")
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var r Record
			if err := rows.Scan(&r.ID, &r.Label); err != nil {
				return err
			}
			records = append(records, r)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return records, nil
}

// ExpiresAt is fixed when the local session starts. Reads do not extend it.
func (s *Session) ExpiresAt() time.Time { return s.expires }
