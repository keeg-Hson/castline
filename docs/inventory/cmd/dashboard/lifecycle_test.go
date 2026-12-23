package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Exercise real HTTP serialization, the dashboard handler and both SQLite
// files without sending traffic outside the loopback test server.
func TestInventoryLifecycleHTTP(t *testing.T) {
	server := httptest.NewServer(testDashboard(t))
	defer server.Close()
	client := server.Client()
	client.Timeout = 5 * time.Second
	call := func(account string, in input, status int) result {
		t.Helper()
		body, err := json.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequest(http.MethodPost, server.URL+"/inventory", bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Host = host
		req.Header.Set("Origin", "http://"+host)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Demo-Key", account)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != status {
			t.Fatalf("%s %s returned %d, want %d", account, in.Action, resp.StatusCode, status)
		}
		var out result
		if status == http.StatusOK {
			if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
				t.Fatal(err)
			}
		}
		return out
	}
	list := input{Action: "list"}
	review := input{Action: "review", ID: "demo-07", Label: "Cedar radio"}
	first := call("Cedar", review, 200)
	call("Cedar", input{Action: "cancel", Ticket: first.Ticket}, 200)
	if out := call("Cedar", list, 200); len(out.Records)+len(out.History) != 0 {
		t.Fatal("cancel created data")
	}
	for _, name := range []string{"Cedar", "Birch"} {
		review.Label = name + " radio"
		draft := call(name, review, 200)
		call(name, input{Action: "approve", Ticket: draft.Ticket}, 200)
	}
	check := call("Cedar", input{Action: "review-revoke", ID: review.ID}, 200)
	revoke := input{Action: "revoke", Ticket: check.Ticket}
	call("Birch", revoke, 409)
	call("Cedar", revoke, 200)
	call("Cedar", revoke, 409)
	for name, count := range map[string]int{"Cedar": 2, "Birch": 1} {
		out := call(name, list, 200)
		if out.Name != name || len(out.Records) != 1 || len(out.History) != count {
			t.Fatalf("wrong inventory for %s: %+v", name, out)
		}
		for i, e := range out.History {
			action := "Registered"
			if i == 0 && name == "Cedar" {
				action = "Revoked"
			}
			if e.Action != action || e.At == nil || e.Label != name+" radio" || e.Label != out.Records[0].Label {
				t.Fatalf("unexpected %s history: %+v", name, e)
			}
		}
	}
}

func TestDashboardRejectsBadRequests(t *testing.T) {
	h := testDashboard(t)
	for body, status := range map[string]int{
		"{":                          400,
		`{"Action":"list"}{}`:        400,
		`{"Action":"list","bad":1}`: 400,
		strings.Repeat(" ", 2049):   413,
	} {
		req := httptest.NewRequest("POST", "http://"+host+"/inventory", strings.NewReader(body))
		req.Header.Set("Origin", "http://"+host)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Demo-Key", "Cedar")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("request length %d: got %d, want %d", len(body), w.Code, status)
		}
	}
	if out := post(t, h, "Cedar", input{Action: "list"}, 200); len(out.History)+len(out.Records) != 0 {
		t.Fatal("invalid request modified inventory")
	}
}
