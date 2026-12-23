package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	inventory "example.com/inventorydemo"
)

var names = [2]string{"Cedar", "Birch"}

type verifiers [2][sha256.Size]byte

// The two credentials are generated random keys, never user passwords.
// An explicit local reset replaces both verifiers without changing the stores.
func loadLogin(dir string, reset bool, output io.Writer) (verifiers, error) {
	var hashes verifiers
	path := filepath.Join(dir, "login.v1")
	info, err := os.Lstat(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return hashes, err
	}
	if info != nil {
		if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
			return hashes, errors.New("login.v1 must be a private, regular file")
		}
		if !reset {
			if info.Size() != 2*sha256.Size {
				return hashes, errors.New("incomplete login.v1, restore your backup or reset both keys")
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return hashes, err
			}
			if len(data) != 2*sha256.Size {
				return hashes, errors.New("invalid login.v1")
			}
			copy(hashes[0][:], data[:sha256.Size])
			copy(hashes[1][:], data[sha256.Size:])
			if hashes[0] == hashes[1] || hashes[0] == ([32]byte{}) || hashes[1] == ([32]byte{}) {
				return hashes, errors.New("invalid login verifiers")
			}
			return hashes, nil
		}
	}
	var keys [2]string
	for n := range keys {
		raw, err := inventory.NewDemoKey()
		if err != nil {
			return hashes, err
		}
		keys[n] = "ci1_" + hex.EncodeToString(raw[:])
		hashes[n] = sha256.Sum256([]byte(keys[n]))
	}
	f, err := os.CreateTemp(dir, ".login-*")
	if err != nil {
		return hashes, err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(append(hashes[0][:], hashes[1][:]...))
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return hashes, err
	}
	if reset {
		err = os.Rename(f.Name(), path)
	} else {
		err = os.Link(f.Name(), path)
	}
	if err != nil {
		return hashes, err
	}
	_, err = fmt.Fprintf(output, "Save these private inventory keys now. They are shown only once.\nCedar key: %s\nBirch key: %s\n", keys[0], keys[1])
	return hashes, err
}

type localLogin struct {
	mu       sync.Mutex
	demo     *inventory.Demo
	keys     [2]inventory.DemoKey
	hashes   verifiers
	sessions map[string]*workspace
}

func (l *localLogin) signIn(key string) (string, error) {
	if len(key) != 68 || !strings.HasPrefix(key, "ci1_") {
		return "", inventory.ErrAccess
	}
	hash := sha256.Sum256([]byte(key))
	match := -1
	for i := range l.hashes {
		if subtle.ConstantTimeCompare(hash[:], l.hashes[i][:]) == 1 {
			match = i
		}
	}
	if match < 0 {
		return "", inventory.ErrAccess
	}
	raw, err := inventory.NewDemoKey()
	if err != nil {
		return "", err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	session, err := l.demo.SignIn(l.keys[match])
	if err != nil {
		return "", err
	}
	for token, p := range l.sessions {
		if p.name == names[match] {
			delete(l.sessions, token)
		}
	}
	id := hex.EncodeToString(raw[:])
	l.sessions[id] = &workspace{name: names[match], saved: true, session: session}
	return id, nil
}

func (l *localLogin) lookup(id string, logout bool) *workspace {
	l.mu.Lock()
	defer l.mu.Unlock()
	p := l.sessions[id]
	if logout && p != nil {
		p.session.Logout()
		delete(l.sessions, id)
	}
	return p
}

func (l *localLogin) loginHTTP(w http.ResponseWriter, r *http.Request) {
	id, err := l.signIn(r.Header.Get("X-Inventory-Key"))
	if err != nil {
		http.Error(w, "Sign-in failed. Check your Castline key.", http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	io.WriteString(w, id)
}
