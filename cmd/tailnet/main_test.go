package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/YlanAllouche/perchkit/internal/gateway"
	"github.com/YlanAllouche/perchkit/internal/model"
)

type fake struct {
	gateway.Repository
	gateway.Backend
	event   model.Event
	request gateway.Request
}

func (f *fake) App(_ context.Context, slug string) (model.App, error) {
	return model.App{Slug: slug, Access: "me", Version: "v1", Function: "fn:1", URL: "https://apps.example.test/files/"}, nil
}
func (f *fake) Record(_ context.Context, e model.Event) error { f.event = e; return nil }
func (f *fake) Invoke(_ context.Context, _ string, r gateway.Request) (gateway.Response, error) {
	f.request = r
	return gateway.Response{StatusCode: 200, Body: r.Body, IsBase64Encoded: r.IsBase64Encoded}, nil
}
func TestPrivateAdapter(t *testing.T) {
	f := new(fake)
	g := &gateway.Gateway{Repo: f, Backend: f, Owners: []string{"owner@example.com"}}
	src := []byte{0xff, 0, 0xff}
	req := httptest.NewRequest("POST", "https://apps.example.test/files/api/echo", bytes.NewReader(src))
	req.Header.Set("Origin", "https://apps.example.test")
	req.Header.Set("Tailscale-User-Login", "owner@example.com")
	w := httptest.NewRecorder()
	id := &gateway.Identity{Node: "tagged", Name: "infra", Service: "apps"}
	respond(w, req, g, id)
	if w.Code != http.StatusNotFound || f.event.Actor != "" {
		t.Fatal("spoofed owner")
	}
	id.Login = "owner@example.com"
	w = httptest.NewRecorder()
	req = httptest.NewRequest("POST", "https://apps.example.test/files/api/echo", bytes.NewReader(src))
	req.Header.Set("Origin", "https://apps.example.test")
	respond(w, req, g, id)
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), src) || f.request.Body != base64.StdEncoding.EncodeToString(src) || !f.request.IsBase64Encoded {
		t.Fatal("binary request did not round-trip")
	}
}
