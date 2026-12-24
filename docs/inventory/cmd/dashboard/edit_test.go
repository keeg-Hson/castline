package main

import (
	"testing"

	inventory "example.com/inventorydemo"
)

func TestDashboardReviewedEdit(t *testing.T) {
	h := testDashboard(t)
	in := input{Action: "review", ID: "demo-07", Label: "Original"}
	first := post(t, h, "Cedar", in, 200)
	saved := post(t, h, "Cedar", input{Action: "approve", Ticket: first.Ticket}, 200)
	in.Action, in.Revision = "review-edit", saved.History[0].Seq
	post(t, h, "Cedar", in, 400)
	in.Label, in.OT = "Panel", inventory.OT{Class: "HMI", Zone: "Training"}
	post(t, h, "Birch", in, 404)
	draft := post(t, h, "Cedar", in, 200)
	if draft.DraftOT != in.OT || draft.Preview == nil || draft.Preview.Label != in.Label {
		t.Fatal("wrong preview")
	}
	cancel := post(t, h, "Cedar", input{Action: "cancel", Ticket: draft.Ticket}, 200)
	if len(cancel.History) != 1 || len(cancel.OT) != 0 || cancel.Records[0].Label != "Original" {
		t.Fatal("cancel mutated record")
	}
	draft = post(t, h, "Cedar", in, 200)
	approve := input{Action: "approve", Ticket: draft.Ticket, Label: "Ignore"}
	post(t, h, "Birch", approve, 409)
	got := post(t, h, "Cedar", approve, 200)
	if len(got.History) != 2 || got.History[0].Action != "Edited" || got.History[1].Label != "Original" ||
		got.Records[0].Label != in.Label || got.OT[in.ID] != in.OT {
		t.Fatal("wrong edit or history")
	}
	post(t, h, "Cedar", approve, 409)
	post(t, h, "Cedar", in, 409)
	in.Revision, in.OT = got.History[0].Seq, inventory.OT{}
	clear := post(t, h, "Cedar", in, 200)
	got = post(t, h, "Cedar", input{Action: "approve", Ticket: clear.Ticket}, 200)
	if len(got.OT) != 0 || len(got.History) != 3 || got.History[0].Action != "Edited" {
		t.Fatal("metadata-only edit failed")
	}
	revoke := post(t, h, "Cedar", input{Action: "review-revoke", ID: in.ID}, 200)
	post(t, h, "Cedar", input{Action: "revoke", Ticket: revoke.Ticket}, 200)
	post(t, h, "Cedar", in, 409)
}
