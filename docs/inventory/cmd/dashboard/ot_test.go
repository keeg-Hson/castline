package main

import (
	"testing"

	inventory "example.com/inventorydemo"
)

func TestDashboardOTApproval(t *testing.T) {
	h := testDashboard(t)
	in := input{Action: "review", ID: "demo-07", Label: "Training panel", OT: inventory.OT{Class: "Invalid"}}
	post(t, h, "Cedar", in, 400)
	in.OT = inventory.OT{Class: "HMI", Maker: "Demo", Model: "Panel", Firmware: "1.0",
		Facility: "Training", Zone: "A", Criticality: "High", Serviced: "2026-10-15",
		NextReview: "2027-04-15", Notes: "Review display"}
	first := post(t, h, "Cedar", in, 200)
	if first.DraftOT != in.OT || len(first.OT) != 0 {
		t.Fatal("incorrect draft or premature save")
	}
	cancel := post(t, h, "Cedar", input{Action: "cancel", Ticket: first.Ticket}, 200)
	if len(cancel.OT)+len(cancel.Records)+len(cancel.History) != 0 {
		t.Fatal("cancel left data")
	}
	draft := post(t, h, "Cedar", in, 200)
	approve := input{Action: "approve", Ticket: draft.Ticket, OT: inventory.OT{Class: "RTU"}}
	out := post(t, h, "Cedar", approve, 200)
	if out.OT[in.ID] != in.OT {
		t.Fatal("approval changed reviewed details")
	}
	other := post(t, h, "Birch", input{Action: "list"}, 200)
	if len(other.OT) != 0 {
		t.Fatal("equipment visible across accounts")
	}
	in.OT.Class = "PLC"
	duplicate := post(t, h, "Cedar", in, 200)
	post(t, h, "Cedar", input{Action: "approve", Ticket: duplicate.Ticket}, 409)
	if got := post(t, h, "Cedar", input{Action: "list"}, 200); got.OT[in.ID] != draft.DraftOT || len(got.History) != 1 {
		t.Fatal("duplicate replaced details or changed history")
	}
}
