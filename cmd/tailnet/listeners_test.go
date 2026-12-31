package main

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/YlanAllouche/perchkit/internal/gateway"
	"github.com/YlanAllouche/perchkit/internal/model"
	"tailscale.com/client/tailscale/apitype"
	"tailscale.com/tailcfg"
)

type mixedRepo struct{ fake }

func (*mixedRepo) App(context.Context, string) (model.App, error) {
	return model.App{Slug: "blog", Access: "mixed", OwnerID: "54321", URL: "https://apps.example.ts.net/blog/"}, nil
}

func TestSameAddressDifferentListeners(t *testing.T) {
	repo := new(mixedRepo)
	g := &gateway.Gateway{Repo: repo, Backend: repo, SubjectKey: make([]byte, 32)}
	peer := &tailcfg.Node{StableID: "device"}
	resolve := func(_ context.Context, address string) (*apitype.WhoIsResponse, error) {
		if address != "100.64.0.1:4567" {
			t.Fatal("lookup must use the real peer")
		}
		return &apitype.WhoIsResponse{Node: peer, UserProfile: &tailcfg.UserProfile{ID: 54321, LoginName: "organizer"}}, nil
	}
	const host = "apps.example.ts.net"
	req := httptest.NewRequest("GET", "https://"+host+"/blog/_perchkit/viewer", nil)
	req.RemoteAddr = "100.64.0.1:4567"
	req.Header.Set("Tailscale-User-Login", "organizer")
	req.Header.Set("X-Forwarded-For", "100.64.0.2")
	for _, tt := range []struct {
		lookup            lookup
		tagged, organizer bool
	}{{nil, false, false}, {resolve, false, true}, {resolve, true, false}} {
		if tt.tagged {
			peer.Tags = []string{"tag:machine"}
		}
		w := httptest.NewRecorder()
		appHandler(g, host, tt.lookup, "", "", true).ServeHTTP(w, req)
		if w.Code != 200 || strings.Contains(w.Body.String(), "organizer") != tt.organizer || strings.Contains(w.Body.String(), "54321") {
			t.Errorf("%d %s", w.Code, w.Body)
		}
	}
	req.Host = host + ":9443"
	w := httptest.NewRecorder()
	appHandler(g, host, nil, "", "", true).ServeHTTP(w, req)
	if w.Code != 404 {
		t.Fatal("wrong host or port accepted")
	}
}

func TestNodeRoles(t *testing.T) {
	base := listenerConfig{node: "perch", state: "state", mode: "private"}
	for _, mode := range []string{"private", "management", "funnel"} {
		c := base
		c.mode = mode
		if mode == "management" {
			c.profile = "profile.json"
		}
		if mode == "funnel" {
			c.funnel = "on"
		}
		if err := c.validate(); err != nil {
			t.Fatal(err)
		}
		if !c.matches("perch.tail.ts.net") || c.matches("perch-1.tail.ts.net") {
			t.Fatal("hostname check")
		}
		c.services = "perch"
		if c.validate() == nil {
			t.Fatal("allowed service on dedicated node")
		}
		c.services = ""
		c.funnel, c.profile = "on", "profile.json"
		if c.validate() == nil {
			t.Fatal("allowed management on public node")
		}
	}
	for _, c := range []listenerConfig{
		{mode: "private", node: "perch"},
		{mode: "private", node: "perch", state: "state", mount: "../app"},
		{mode: "management", node: "perch", state: "state"},
		{mode: "funnel", node: "perch", state: "state"},
		{mode: "unknown", node: "perch", state: "state"},
	} {
		if c.validate() == nil {
			t.Fatalf("accepted invalid config %+v", c)
		}
	}
	base.mount = "notes"
	if base.validate() != nil {
		t.Fatal("private mount rejected")
	}
	if (listenerConfig{services: "perch,finance=ledger", profile: "profile.json", funnel: "on"}).validate() != nil {
		t.Fatal("legacy configuration rejected")
	}
}
