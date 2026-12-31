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
