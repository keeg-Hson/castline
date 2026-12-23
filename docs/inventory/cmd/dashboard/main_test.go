package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	inventory "example.com/inventorydemo"
)

const host = "127.0.0.1:4567"

func testDashboard(t *testing.T) http.Handler {
	t.Helper()
	a, err := inventory.NewDemoKey()
	if err != nil {
		t.Fatal(err)
	}
	b, err := inventory.NewDemoKey()
	if err != nil {
		t.Fatal(err)
	}
	d, err := inventory.OpenDemo(t.TempDir(), a, b)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	profiles := map[string]*workspace{}
	for name, key := range map[string]inventory.DemoKey{"Cedar": a, "Birch": b} {
		session, err := d.SignIn(key)
		if err != nil {
			t.Fatal(err)
		}
		profiles[name] = &workspace{name: name, session: session}
	}
	image, err := base64.StdEncoding.DecodeString(logo)
	if err != nil {
		t.Fatal(err)
	}
	return handler(host, profiles, image)
}

func post(t *testing.T, h http.Handler, key string, in input, want int) result {
	t.Helper()
	body, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "http://"+host+"/inventory", strings.NewReader(string(body)))
	req.Header.Set("Origin", "http://"+host)
	req.Header.Set("X-Demo-Key", key)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != want {
		t.Fatalf("%s: got %d, want %d: %s", in.Action, w.Code, want, w.Body)
	}
	var out result
	if want == 200 {
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

func TestDashboardAssets(t *testing.T) {
	h := testDashboard(t)
	for path, marker := range map[string]string{"/": "Castline", "/logo.webp": "WEBP"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "http://"+host+path, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), marker) {
			t.Fatalf("missing asset %s", path)
		}
	}
}

func TestDashboardAccess(t *testing.T) {
	h := testDashboard(t)
	post(t, h, "", input{Action: "list"}, 401)
	post(t, h, "unknown", input{Action: "list"}, 401)
	for _, target := range []string{host, "invalid.example"} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "http://"+target+"/inventory", strings.NewReader("{}"))
		r.Header.Set("X-Demo-Key", "Cedar")
		r.Header.Set("Content-Type", "application/json")
		if target != host {
			r.Header.Set("Origin", "http://"+host)
		}
		h.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatalf("expected origin or host rejection, got %d", w.Code)
		}
	}
}

func TestDashboardRegistration(t *testing.T) {
	h := testDashboard(t)
	review := input{Action: "review", ID: "demo-01", Label: "Studio tablet"}
	draft := post(t, h, "Cedar", review, 200)
	if draft.Preview == nil || draft.Preview.Label != review.Label || draft.Ticket == "" || len(draft.Records) != 0 {
		t.Fatal("expected a preview without a write")
	}
	approve := input{Action: "approve", Ticket: draft.Ticket, Label: "Ignore this"}
	post(t, h, "Birch", approve, 409)
	saved := post(t, h, "Cedar", approve, 200)
	if len(saved.Records) != 1 || saved.Records[0] != *draft.Preview {
		t.Fatal("the saved record differs from the preview")
	}
	post(t, h, "Cedar", approve, 409)
	if len(post(t, h, "Birch", input{Action: "list"}, 200).Records) != 0 {
		t.Fatal("records crossed accounts")
	}
	again := post(t, h, "Cedar", review, 200)
	post(t, h, "Cedar", input{Action: "approve", Ticket: again.Ticket}, 409)
}

func TestDashboardCancellation(t *testing.T) {
	h := testDashboard(t)
	post(t, h, "Cedar", input{Action: "review", ID: "invalid", Label: "Desk"}, 400)
	review := input{Action: "review", ID: "demo-02", Label: "Desk"}
	first := post(t, h, "Cedar", review, 200)
	second := post(t, h, "Cedar", review, 200)
	post(t, h, "Cedar", input{Action: "approve", Ticket: first.Ticket}, 409)
	out := post(t, h, "Cedar", input{Action: "cancel", Ticket: second.Ticket}, 200)
	if len(out.Records) != 0 {
		t.Fatal("cancel saved a record")
	}
	post(t, h, "Cedar", input{Action: "approve", Ticket: second.Ticket}, 409)
}

func TestDashboardRevoke(t *testing.T) {
	h := testDashboard(t)
	rec := input{Action: "review", ID: "demo-05", Label: "Printer"}
	draft := post(t, h, "Cedar", rec, 200)
	post(t, h, "Cedar", input{Action: "revoke", Ticket: draft.Ticket}, 409)
	post(t, h, "Cedar", input{Action: "approve", Ticket: draft.Ticket}, 200)
	review := input{Action: "review-revoke", ID: rec.ID}
	post(t, h, "Birch", review, 404)
	confirm := post(t, h, "Cedar", review, 200)
	if confirm.Preview == nil || confirm.Preview.Label != rec.Label || confirm.Ticket == "" {
		t.Fatal("missing revocation preview")
	}
	revoke := input{Action: "revoke", Ticket: confirm.Ticket, ID: "demo-99"}
	post(t, h, "Birch", revoke, 409)
	post(t, h, "Cedar", input{Action: "approve", Ticket: confirm.Ticket}, 409)
	out := post(t, h, "Cedar", revoke, 200)
	if len(out.Records) != 1 || len(out.History) != 2 || out.History[0].ID != rec.ID ||
		out.History[0].Action != "Revoked" || out.History[1].Action != "Registered" {
		t.Fatalf("unexpected result: %+v", out)
	}
	post(t, h, "Cedar", revoke, 409)
	post(t, h, "Cedar", review, 409)
	if len(post(t, h, "Birch", input{Action: "list"}, 200).History) != 0 {
		t.Fatal("history crossed accounts")
	}
}

func TestDashboardCancelRevocation(t *testing.T) {
	h := testDashboard(t)
	draft := post(t, h, "Cedar", input{Action: "review", ID: "demo-10", Label: "Desk"}, 200)
	post(t, h, "Cedar", input{Action: "approve", Ticket: draft.Ticket}, 200)
	confirm := post(t, h, "Cedar", input{Action: "review-revoke", ID: "demo-10"}, 200)
	out := post(t, h, "Cedar", input{Action: "cancel", Ticket: confirm.Ticket}, 200)
	if len(out.History) != 1 || out.History[0].Action != "Registered" {
		t.Fatalf("cancellation changed history: %+v", out.History)
	}
	post(t, h, "Cedar", input{Action: "revoke", Ticket: confirm.Ticket}, 409)
}
