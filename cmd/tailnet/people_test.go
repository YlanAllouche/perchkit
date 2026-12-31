package main

import (
	"testing"

	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tailcfg"
	"tailscale.com/types/key"
	"tailscale.com/types/views"
)

func TestPersonalAccounts(t *testing.T) {
	tags := views.SliceOf([]string{"tag:server"})
	s := &ipnstate.Status{
		Peer: map[key.NodePublic]*ipnstate.PeerStatus{},
		User: map[tailcfg.UserID]tailcfg.UserProfile{
			1: {ID: 1, LoginName: "person", DisplayName: "Someone"},
			2: {ID: 2, LoginName: "server"},
			3: {ID: 3, LoginName: "shared"},
			4: {ID: 4, LoginName: "stale"},
			5: {ID: 5, LoginName: "other"},
			6: {ID: 6, LoginName: "absent"},
		},
	}
	for _, peer := range []*ipnstate.PeerStatus{
		{InNetworkMap: true, UserID: 1},
		{InNetworkMap: true, UserID: 1, Online: true},
		{InNetworkMap: true, UserID: 2, Tags: &tags},
		{InNetworkMap: true, UserID: 3, ShareeNode: true},
		{InNetworkMap: true, UserID: 3, AltSharerUserID: 1},
		{UserID: 4},
		{InNetworkMap: true, UserID: 5},
		{InNetworkMap: true, UserID: 10},
	} {
		s.Peer[key.NewNode().Public()] = peer
	}
	got := personalAccounts(s)
	if len(got) != 2 || got[0].ID != "5" || got[1].ID != "1" || got[1].DisplayName != "Someone" {
		t.Fatalf("unexpected directory: %+v", got)
	}
}
