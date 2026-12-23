package main

import (
	"net"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLocalPort(t *testing.T) {
	for _, port := range []int{-1, 65536} {
		if ln, err := listenLocal(port); err == nil {
			ln.Close()
			t.Fatalf("accepted invalid port %d", port)
		}
	}
	ln, err := listenLocal(0)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	addr := ln.Addr().(*net.TCPAddr)
	if addr.IP.String() != "127.0.0.1" || addr.Port == 0 {
		t.Fatalf("unexpected address %v", addr)
	}
	if second, err := listenLocal(addr.Port); err == nil {
		second.Close()
		t.Fatal("accepted an occupied port")
	}
}

func TestLocalHealth(t *testing.T) {
	h := testDashboard(t)
	for method, body := range map[string]string{"GET": "ok\n", "HEAD": ""} {
		r := httptest.NewRequest(method, "http://"+host+"/healthz", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 || w.Body.String() != body || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("unexpected %s response: %d %q", method, w.Code, w.Body.String())
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://invalid.example/healthz", nil))
	if w.Code != 403 {
		t.Fatal("health check accepted an unexpected host")
	}
}

func TestDashboardFixedExpiry(t *testing.T) {
	start := time.Now()
	h := testDashboard(t)
	list := input{Action: "list"}
	first := post(t, h, "Cedar", list, 200)
	second := post(t, h, "Cedar", list, 200)
	if first.Expiry != second.Expiry || first.Expiry < start.Add(15*time.Minute).UnixMilli() ||
		first.Expiry > time.Now().Add(15*time.Minute).UnixMilli() {
		t.Fatalf("unexpected session deadlines: %d, %d", first.Expiry, second.Expiry)
	}
}
