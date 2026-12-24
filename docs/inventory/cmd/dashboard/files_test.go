package main

import (
	"slices"
	"strings"
	"testing"

	inventory "example.com/inventorydemo"
)

func TestFilesRoundTrip(t *testing.T) {
	want := []fileRow{
		{ID: "demo-07", Label: "=1+1", Asset: inventory.Asset{Kind: "Software", Publisher: "A, B",
			Version: "1.0", License: "Freeware", Lifecycle: "Active"}},
		{ID: "demo-08", Label: "Panel \"B\"", Asset: inventory.Asset{Kind: "Hardware", Device: "Computer",
			Manufacturer: "Demo", Model: "Panel", Tag: "'@Tag"}, OT: inventory.OT{Class: "HMI",
			Maker: "Example", Model: "M2", Firmware: "3", Facility: "North", Zone: "B", Criticality: "High",
			Serviced: "2025-09-12", NextReview: "2026-01-19", Notes: "+Check"}},
	}
	for _, format := range []string{"json", "csv"} {
		data, err := encodeFile(format, want)
		if err != nil {
			t.Fatal(err)
		}
		if format == "csv" && (!strings.Contains(data, "'=1+1") || !strings.Contains(data, "'+Check")) {
			t.Fatal("unescaped spreadsheet expression")
		}
		got, err := decodeFile(format, data)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("%s round trip: %+v %v", format, got, err)
		}
	}
}

func TestFilesReview(t *testing.T) {
	h := testDashboard(t)
	in := input{Action: "review-import", Format: "json", Data: `[
		{"ID":"demo-08","Label":"First","Asset":{"Kind":"Software"}},
		{"ID":"demo-09","Label":"Second","OT":{"Class":"HMI"}}]`}
	draft := post(t, h, "Cedar", in, 200)
	if len(draft.Rows) != 2 || len(draft.Records)+len(draft.History) != 0 {
		t.Fatal("incorrect preview")
	}
	cancel := post(t, h, "Cedar", input{Action: "cancel", Ticket: draft.Ticket}, 200)
	if len(cancel.History)+len(cancel.Records) != 0 {
		t.Fatal("cancel wrote data")
	}
	post(t, h, "Cedar", input{Action: "approve-import", Ticket: draft.Ticket}, 409)
	draft = post(t, h, "Cedar", in, 200)
	approve := input{Action: "approve-import", Ticket: draft.Ticket, Data: "ignored"}
	post(t, h, "Birch", approve, 409)
	post(t, h, "Cedar", input{Action: "approve", Ticket: draft.Ticket}, 409)
	out := post(t, h, "Cedar", approve, 200)
	if len(out.Records) != 2 || len(out.History) != 2 || out.Assets["demo-08"].Kind != "Software" || out.OT["demo-09"].Class != "HMI" {
		t.Fatal("wrong approved batch")
	}
	post(t, h, "Cedar", approve, 409)
	post(t, h, "Cedar", in, 400)
	revoke := post(t, h, "Cedar", input{Action: "review-revoke", ID: "demo-08"}, 200)
	post(t, h, "Cedar", input{Action: "revoke", Ticket: revoke.Ticket}, 200)
	export := input{Action: "export", Format: "json"}
	rows, err := decodeFile("json", post(t, h, "Cedar", export, 200).File)
	if err != nil || len(rows) != 1 || rows[0].ID != "demo-09" {
		t.Fatal("export included a revoked record")
	}
	if post(t, h, "Birch", export, 200).File != "[]" {
		t.Fatal("export crossed accounts")
	}
}

func TestFilesInvalid(t *testing.T) {
	h := testDashboard(t)
	for _, data := range []string{
		`[]`, `[{"ID":"demo-01","Label":"One","Status":"Revoked"}]`,
		`[{"ID":"demo-01","Label":"One"},{"ID":"demo-01","Label":"Two"}]`,
		`[{"ID":"demo-01","Label":"One"},{"ID":"bad","Label":"Two"}]`,
		`[{"ID":"demo-01","Label":"One","OT":{"Class":"bad"}}]`,
	} {
		post(t, h, "Cedar", input{Action: "review-import", Format: "json", Data: data}, 400)
	}
	if _, err := decodeFile("csv", "ID,Label\ndemo-07,Item"); err == nil {
		t.Fatal("accepted incomplete CSV header")
	}
	if out := post(t, h, "Cedar", input{Action: "list"}, 200); len(out.Records)+len(out.History) != 0 {
		t.Fatal("invalid input changed data")
	}
}
