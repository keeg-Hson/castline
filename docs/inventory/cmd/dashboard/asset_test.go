package main

import (
	"testing"

	inventory "example.com/inventorydemo"
)

func TestDashboardAssetTypes(t *testing.T) {
	h := testDashboard(t)
	software := inventory.Asset{Kind: "Software", Publisher: "Demo", Version: "2", License: "Open source", Lifecycle: "Active"}
	hardware := inventory.Asset{Kind: "Hardware", Device: "Server", Tag: "Bench A"}
	in := input{Action: "review", ID: "demo-07", Label: "Demo", Asset: &inventory.Asset{Kind: "Hardware", Version: "2"}}
	post(t, h, "Cedar", in, 400)
	in.Asset = &software
	draft := post(t, h, "Cedar", in, 200)
	if draft.DraftAsset != software || len(draft.Assets) != 0 {
		t.Fatal("wrong software preview")
	}
	approve := func(ticket string) result {
		return post(t, h, "Cedar", input{Action: "approve", Ticket: ticket, Asset: &hardware}, 200)
	}
	out := approve(draft.Ticket)
	if out.Assets[in.ID] != software || len(out.OT) != 0 {
		t.Fatal("approved fields differed from preview")
	}
	if other := post(t, h, "Birch", input{Action: "list"}, 200); len(other.Assets) != 0 {
		t.Fatal("software visible across accounts")
	}
	in.Action, in.Revision, in.Asset = "review-edit", out.History[0].Seq, &hardware
	in.OT = inventory.OT{Class: "SCADA server"}
	change := post(t, h, "Cedar", in, 200)
	cancel := post(t, h, "Cedar", input{Action: "cancel", Ticket: change.Ticket}, 200)
	if cancel.Assets[in.ID] != software || len(cancel.History) != 1 {
		t.Fatal("cancellation changed software")
	}
	out = approve(post(t, h, "Cedar", in, 200).Ticket)
	if out.Assets[in.ID] != hardware || out.OT[in.ID] != in.OT {
		t.Fatal("hardware or OT mismatch")
	}
	in.Revision, in.Asset, in.Label = out.History[0].Seq, nil, "Renamed"
	out = approve(post(t, h, "Cedar", in, 200).Ticket)
	if out.Assets[in.ID] != hardware {
		t.Fatal("omitted type removed existing fields")
	}
	in.Revision, in.Asset = out.History[0].Seq, &inventory.Asset{}
	out = approve(post(t, h, "Cedar", in, 200).Ticket)
	if len(out.Assets) != 0 || out.OT[in.ID] != in.OT {
		t.Fatal("clearing type affected OT")
	}
}
