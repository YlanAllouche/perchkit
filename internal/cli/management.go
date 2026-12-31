package cli

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/YlanAllouche/perchkit/internal/deploy"
	"github.com/YlanAllouche/perchkit/internal/store"
)

// NewManagement serves /api/ on a dedicated, tailnet-only HTTPS origin.
// The listener must check Host and identify the actual untagged peer via
// WhoIs. Management must never be reachable via the public Funnel listener.
func NewManagement(ctx context.Context, profilePath string, admins []string, identify func(*http.Request) (Principal, error), directory func(context.Context) ([]Principal, error)) (http.Handler, error) {
	m := &management{admins: map[string]bool{}, identify: identify, directory: directory, upload: make(chan struct{}, 1)}
	if len(admins) == 0 || identify == nil {
		return nil, errors.New("management requires administrator user IDs and WhoIs")
	}
	for _, id := range admins {
		if !validUserID(id) {
			return nil, errors.New("invalid management administrator user ID")
		}
		m.admins[id] = true
	}
	p, err := loadProfile(profilePath)
	if err != nil {
		return nil, err
	}
	if p.ManagementURL != "" {
		return nil, errors.New("management server requires a direct AWS profile")
	}
	m.client, err = connect(ctx, p)
	if err != nil {
		return nil, err
	}
	return m, nil
}

type management struct {
	client    *client
	identify  func(*http.Request) (Principal, error)
	directory func(context.Context) ([]Principal, error)
	admins    map[string]bool
	upload    chan struct{}
}

// Only errors explicitly classified as safe may be returned to callers.
type inputError string

func (e inputError) Error() string { return string(e) }

func userMutation(cmd string) bool {
	switch cmd {
	case "add-user", "grant", "revoke-creator", "disable-user", "enable-user":
		return true
	}
	return false
}
func mutation(cmd string) bool {
	switch cmd {
	case "deploy", "pause", "resume", "transfer", "share", "revoke", "rollback", "access", "expire", "remove":
		return true
	}
	return userMutation(cmd)
}

func managementPath(path string) (string, string, bool) {
	route, ok := strings.CutPrefix(path, "/api/")
	if !ok {
		return "", "", false
	}
	route = strings.TrimPrefix(route, "v1/")
	cmd, arg, pair := strings.Cut(route, "/")
	if pair && arg == "" {
		return "", "", false
	}
	switch cmd {
	case "users", "directory", "whoami", "list", "doctor", "costs":
		return cmd, arg, !pair
	case "add-user", "grant", "revoke-creator", "disable-user", "enable-user":
		return cmd, arg, validUserID(arg)
	case "audit", "activity", "stats":
		return cmd, arg, !pair || deploy.ValidSlug(arg)
	case "deploy", "status", "logs", "shares", "releases", "pause", "resume", "transfer", "share", "revoke", "rollback", "access", "expire", "remove":
		return cmd, arg, deploy.ValidSlug(arg)
	}
	return "", "", false
}

func queryOptions(cmd, query string) (options, error) {
	q, err := url.ParseQuery(query)
	if err != nil {
		return nil, err
	}
	o := options{}
	for name, values := range q {
		if len(values) != 1 || values[0] == "" || len(values[0]) > 1024 || strings.ContainsAny(name, " \r\n\t") || name == "" {
			return nil, errors.New("invalid parameter")
		}
		switch name {
		case "spa", "denied", "trust-shared-origin":
			if values[0] != "true" {
				return nil, errors.New("expected true")
			}
		case "name", "output", "api", "dry-run", "no-build", "json":
			return nil, errors.New("local CLI option")
		}
		o[name] = values[0]
	}
	if exp := o["expires"]; exp != "" && (cmd == "share" || exp != "never") {
		if _, err := relativeTime(exp, true); err != nil {
			return nil, err
		}
	}
	if _, err := relativeTime(o["since"], false); err != nil {
		return nil, err
	}
	manifest := o["manifest-access"]
	if cmd == "deploy" {
		delete(o, "manifest-access")
	}
	if err := validateOptions(cmd, o); err != nil {
		return nil, err
	}
	if manifest != "" {
		o["manifest-access"] = manifest
	}
	return o, nil
}

func (m *management) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	fail := func(code int, msg string) {
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
	}
	cmd, arg, ok := managementPath(r.URL.Path)
	if !ok || r.URL.RawPath != "" {
		fail(404, "unknown endpoint")
		return
	}
	if origin := r.Header.Get("Origin"); origin != "" && origin != "https://"+r.Host {
		fail(403, "invalid origin")
		return
	}
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
		fail(403, "invalid request context")
		return
	}
	if mutation(cmd) {
		if r.Method != "POST" || r.Header.Get("X-Perchkit") != "1" {
			fail(403, "use POST with X-Perchkit: 1")
			return
		}
	} else if r.Method != "GET" {
		fail(405, "expected GET")
		return
	}
	o, err := queryOptions(cmd, r.URL.RawQuery)
	if err != nil {
		fail(400, "invalid options")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Minute)
	defer cancel()
	peer, err := m.identify(r.WithContext(ctx))
	if err != nil || !validUserID(peer.ID) {
		fail(403, "a personal Tailscale device is required")
		return
	}
	p, err := m.client.discover(ctx, peer)
	if err != nil {
		fail(502, "cannot read management permissions")
		return
	}
	p = m.permissions(p)
	if p.Disabled && cmd != "whoami" {
		fail(403, "management access disabled")
		return
	}
	if (cmd == "users" || cmd == "directory" || userMutation(cmd) || cmd == "transfer" || cmd == "remove" || cmd == "costs" || o["host"] != "") && !p.Admin {
		fail(403, "administrator access required")
		return
	}
	if userMutation(cmd) && m.admins[arg] {
		fail(403, "administrators are configured on the gateway")
		return
	}
	if cmd == "grant" && o["trust-shared-origin"] != "true" {
		fail(400, "trusted publishers only, pass --trust-shared-origin")
		return
	}
	if cmd == "transfer" && !validUserID(o["id"]) {
		fail(400, "transfer requires --id USER_ID")
		return
	}
	c := *m.client
	c.actor = "tailscale:" + p.ID
	c.principal = &p
	c.admins = m.admins
	if !p.Admin {
		c.DefaultAccess = "me"
	}
	var result any
	switch {
	case cmd == "whoami":
		result = p
	case cmd == "doctor":
		result = map[string]any{"ok": true, "caller": c.actor, "defaultAccess": c.DefaultAccess, "canCreate": p.CanCreate}
	case cmd == "users":
		result, err = m.users(ctx)
	case cmd == "directory" || cmd == "add-user":
		if m.directory == nil {
			fail(503, "Tailscale directory unavailable")
			return
		}
		var people []Principal
		people, err = m.directory(ctx)
		if err == nil {
			if cmd == "directory" {
				result = people
			} else {
				result, err = c.addUser(ctx, arg, people)
			}
		}
	case userMutation(cmd):
		result, err = c.updateUser(ctx, arg, cmd, o)
	default:
		var b *deploy.Bundle
		if cmd == "deploy" {
			if r.Header.Get("Content-Type") != "application/x-tar" {
				fail(415, "expected a deployment tar archive")
				return
			}
			if !p.Admin && !p.CanCreate {
				a, e := c.App(ctx, arg)
				if e != nil || !c.manages(a) {
					fail(403, "creation permission required")
					return
				}
			}
			select {
			case m.upload <- struct{}{}:
				defer func() { <-m.upload }()
			default:
				fail(429, "another upload is in progress")
				return
			}
			if r.ContentLength > deploy.MaxUpload {
				fail(413, "deployment exceeds 32 MiB")
				return
			}
			access := o["access"]
			if access == "" {
				access = o["manifest-access"]
			}
			b, err = deploy.ReadUpload(http.MaxBytesReader(w, r.Body, deploy.MaxUpload), arg, access)
			if err != nil {
				fail(400, "invalid deployment archive")
				return
			}
			// Uploads can take minutes. Re-check revocation before mutation.
			if !p.Admin {
				current, e := c.user(ctx, p.ID)
				if e != nil || current.Disabled {
					fail(403, "management access unavailable")
					return
				}
				p.CanCreate = current.CanCreate
			}
		}
		result, err = c.execute(ctx, cmd, arg, b, o)
	}
	if err != nil {
		var invalid inputError
		switch {
		case errors.As(err, &invalid):
			fail(400, invalid.Error())
		case errors.Is(err, store.ErrNotFound):
			fail(404, "app or user not found")
		case errors.Is(err, errForbidden):
			fail(403, "not permitted")
		case errors.Is(err, errReserved):
			fail(409, errReserved.Error())
		default:
			// Never relay SDK diagnostics, request IDs, credentials or object keys.
			log.Printf("management %s failed (%T)", cmd, err)
			fail(502, "management operation failed, verify the app and request options")
		}
		return
	}
	_ = json.NewEncoder(w).Encode(c.profile.output(result))
}
