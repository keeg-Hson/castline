package main

import (
	"bytes"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	inventory "example.com/inventorydemo"
)

func provision(t *testing.T, dir string, reset bool) (verifiers, [2]string) {
	t.Helper()
	var out bytes.Buffer
	hashes, err := loadLogin(dir, reset, &out)
	if err != nil {
		t.Fatal(err)
	}
	var keys [2]string
	for _, line := range strings.Split(out.String(), "\n") {
		for i, name := range names {
			if key, ok := strings.CutPrefix(line, name+" key: "); ok {
				keys[i] = key
			}
		}
	}
	if len(keys[0]) != 68 || len(keys[1]) != 68 || keys[0] == keys[1] {
		t.Fatal("expected two different generated keys")
	}
	return hashes, keys
}

func TestLoginStorage(t *testing.T) {
	dir := t.TempDir()
	hashes, keys := provision(t, dir, false)
	path := filepath.Join(dir, "login.v1")
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) != 64 || bytes.Contains(raw, []byte(keys[0])) {
		t.Fatal("unexpected verifier file")
	}
	var out bytes.Buffer
	reopened, err := loadLogin(dir, false, &out)
	if err != nil || reopened != hashes || out.Len() != 0 {
		t.Fatal("reopening should reuse verifiers without printing keys")
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadLogin(dir, false, io.Discard); err == nil {
		t.Fatal("accepted shared verifier file")
	}
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, 20); err != nil {
		t.Fatal(err)
	}
	if _, err := loadLogin(dir, false, io.Discard); err == nil {
		t.Fatal("silently replaced incomplete verifier file")
	}
}

func withLogin(t *testing.T, dir string, issued *[2]string) http.Handler {
	t.Helper()
	var keys [2]inventory.DemoKey
	for i := range keys {
		k, err := inventory.NewDemoKey()
		if err != nil {
			t.Fatal(err)
		}
		keys[i] = k
	}
	d, err := inventory.OpenSavedDemo(dir, keys[0], keys[1])
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	var hashes verifiers
	if issued != nil {
		hashes, *issued = provision(t, dir, false)
	} else {
		hashes, err = loadLogin(dir, false, io.Discard)
		if err != nil {
			t.Fatal(err)
		}
	}
	image, err := base64.StdEncoding.DecodeString(logo)
	if err != nil {
		t.Fatal(err)
	}
	l := &localLogin{demo: d, keys: keys, hashes: hashes, sessions: make(map[string]*workspace)}
	return dashboardHandler(host, nil, image, l)
}

func authPost(t *testing.T, h http.Handler, path, value string, status int) string {
	t.Helper()
	r := httptest.NewRequest("POST", "http://"+host+path, nil)
	r.Header.Set("Origin", "http://"+host)
	r.Header.Set("Content-Type", "application/json")
	if path == "/login" {
		r.Header.Set("X-Inventory-Key", value)
	} else {
		r.Header.Set("X-Demo-Key", value)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s: expected %d, got %d", path, status, w.Code)
	}
	return w.Body.String()
}

func TestLoginReplacementAndLogout(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "saved")
	var keys [2]string
	h := withLogin(t, dir, &keys)
	list := input{Action: "list"}
	authPost(t, h, "/login", "ci1_"+strings.Repeat("0", 64), 401)
	post(t, h, keys[0], list, 401)
	cedar := authPost(t, h, "/login", keys[0], 200)
	birch := authPost(t, h, "/login", keys[1], 200)
	if post(t, h, cedar, list, 200).Name != "Cedar" || post(t, h, birch, list, 200).Name != "Birch" {
		t.Fatal("incorrect account")
	}
	draft := post(t, h, cedar, input{Action: "review", ID: "demo-12", Label: "Radio"}, 200)
	fresh := authPost(t, h, "/login", keys[0], 200)
	post(t, h, cedar, list, 401)
	post(t, h, fresh, input{Action: "approve", Ticket: draft.Ticket}, 409)
	authPost(t, h, "/logout", fresh, 204)
	post(t, h, fresh, list, 401)
	post(t, h, birch, list, 200)
}

func TestLoginRestartAndReset(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "saved")
	var old string
	var keys [2]string
	list := input{Action: "list"}
	t.Run("register", func(t *testing.T) {
		h := withLogin(t, dir, &keys)
		old = authPost(t, h, "/login", keys[0], 200)
		r := post(t, h, old, input{Action: "review", ID: "demo-07", Label: "Lamp"}, 200)
		post(t, h, old, input{Action: "approve", Ticket: r.Ticket}, 200)
	})
	t.Run("restart", func(t *testing.T) {
		h := withLogin(t, dir, nil)
		post(t, h, old, list, 401)
		token := authPost(t, h, "/login", keys[0], 200)
		if len(post(t, h, token, list, 200).Records) != 1 {
			t.Fatal("record lost after restart")
		}
	})
	_, replacement := provision(t, dir, true)
	h := withLogin(t, dir, nil)
	authPost(t, h, "/login", keys[0], 401)
	authPost(t, h, "/login", keys[1], 401)
	token := authPost(t, h, "/login", replacement[0], 200)
	if len(post(t, h, token, list, 200).History) != 1 {
		t.Fatal("history lost after key reset")
	}
}
