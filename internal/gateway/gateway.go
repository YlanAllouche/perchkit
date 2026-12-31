// Package gateway serves app releases to both private and public clients.
package gateway

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"log"
	"mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/YlanAllouche/perchkit/internal/model"
	"github.com/YlanAllouche/perchkit/internal/store"
	"github.com/aws/aws-lambda-go/events"
)

type Request = events.APIGatewayV2HTTPRequest
type Response = events.APIGatewayV2HTTPResponse
type Repository interface {
	IsCreator(context.Context, string) (bool, error)
	App(context.Context, string) (model.App, error)
	Record(context.Context, model.Event) error
	Session(context.Context, string, string) (model.Share, error)
	Redeem(ctx context.Context, slug, token string, confirmed bool) (session, shareID string, err error)
}
type Backend interface {
	Asset(context.Context, string) ([]byte, error)
	Invoke(context.Context, string, Request) (Response, error)
}
type Gateway struct {
	FunnelHost       string // verified local tsnet DNS name, never a request header
	Repo             Repository
	Backend          Backend
	Secret           string
	Owners           []string
	Organizers       map[string][]string // app slug to verified user IDs or the "creators" group
	SubjectKey       []byte              // persistent per-installation key for app-scoped subjects
	DisableAnalytics bool
}

// Only direct tailnet connections may supply Identity, after WhoIs resolution.
// UserID is the stable user ID and must be empty for tagged peers.
type Identity struct {
	UserID, Login, Node, Name, OS string
	Host, Mount                   string
}

func (id *Identity) matches(allowed []string) bool {
	for _, v := range allowed {
		if v != "" && (id.Node == v || id.Login != "" && strings.EqualFold(v, id.Login)) {
			return true
		}
	}
	return false
}
func (g *Gateway) allowed(a model.App, id *Identity, shared, mixed bool) bool {
	if a.Paused || a.Suspended {
		return false
	}
	if mixed {
		return !shared && (a.Access == "mixed" || a.Access == "public" || a.Access == "link")
	}
	if a.Funnel {
		return false
	}
	if id == nil {
		return shared && a.Access == "link" || !shared && a.Access == "public"
	}
	if id.Node == "" || id.Mount != "" && a.Host != id.Host || id.Mount == "" && a.Host != "" {
		return false
	}
	owner := id.UserID != "" && id.UserID == a.OwnerID || id.matches(g.Owners)
	switch a.Access {
	case "tailnet", "tailnet-link":
		return true
	case "team":
		return id.matches(a.Allowed) || owner
	case "me":
		return owner
	}
	return false
}

var slugPattern = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,62}$")

func route(raw string, id *Identity) (slug, base, relative string, shared, ok bool) {
	if !strings.HasPrefix(raw, "/") || strings.Contains(strings.ToLower(raw), "%2f") {
		return
	}
	p, err := url.PathUnescape(raw)
	if err != nil || strings.ContainsAny(p, "\\%\x00\r\n") || strings.Contains(p, "//") || path.Clean(p) != strings.TrimSuffix(p, "/") && p != "/" {
		return
	}
	rest := strings.TrimPrefix(p, "/")
	if id != nil && id.Mount != "" {
		slug = id.Mount
		base = "/"
		relative = rest
	} else {
		shared = id == nil && strings.HasPrefix(rest, "s/")
		if shared {
			rest = strings.TrimPrefix(rest, "s/")
		}
		slug, relative, _ = strings.Cut(rest, "/")
		base = "/" + slug + "/"
		if shared {
			base = "/s" + base
		}
	}
	ok = slugPattern.MatchString(slug)
	return
}
func status(code int) Response { return Response{StatusCode: code, Headers: map[string]string{}} }
func harden(r *Response) {
	if r.Headers == nil {
		r.Headers = map[string]string{}
	}
	r.Headers["cache-control"] = "private, no-store"
	r.Headers["x-content-type-options"] = "nosniff"
	r.Headers["referrer-policy"] = "no-referrer"
	r.Headers["x-frame-options"] = "DENY"
}
func fail(err error) Response {
	if errors.Is(err, store.ErrNotFound) {
		return status(404)
	}
	log.Printf("backend failure (%T)", err)
	return status(502)
}
func (g *Gateway) Public(ctx context.Context, r Request) (Response, error) {
	if g.Secret == "" || subtle.ConstantTimeCompare([]byte(g.Secret), []byte(r.Headers["x-perchkit-origin"])) != 1 {
		return status(403), nil
	}
	return g.Serve(ctx, r, nil), nil
}

func (g *Gateway) Serve(ctx context.Context, r Request, id *Identity) (out Response) {
	return g.serve(ctx, r, id, false)
}

// ServeMixed is exclusively for a listener on the Funnel-enabled node hostname.
// Pass nil for public Funnel traffic. A direct tailnet peer must have a resolved
// node ID. Never fall back to this handler on other listeners.
func (g *Gateway) ServeMixed(ctx context.Context, r Request, id *Identity) Response {
	if id != nil && (id.Node == "" || id.Mount != "" || id.Host != "") {
		return status(404)
	}
	return g.serve(ctx, r, id, true)
}

func (g *Gateway) serve(ctx context.Context, r Request, id *Identity, mixed bool) (out Response) {
	defer harden(&out)
	start := time.Now()
	slug, base, rel, shared, ok := route(r.RawPath, id)
	if !ok {
		return status(404)
	}
	method := r.RequestContext.HTTP.Method
	api := rel == "api" || strings.HasPrefix(rel, "api/")
	if !mixed && id == nil && !shared && !api {
		return status(404)
	}
	a, err := g.Repo.App(ctx, slug)
	if err != nil {
		return fail(err)
	}
	if a.Slug != slug {
		return status(404)
	}
	// Reject a different node's routes before tracking visits or redeeming links.
	if mixed && (!a.Funnel || g.FunnelHost == "" || a.URL != "https://"+g.FunnelHost+"/"+slug+"/" ||
		a.Host != "" && !strings.HasPrefix(g.FunnelHost, a.Host+".")) {
		return status(404)
	}
	invites := a.Access == "link" || a.Access == "tailnet-link" || a.Access == "mixed"
	landingPage := invites && rel == "i"
	e := model.Event{Slug: slug, Version: a.Version, ReleaseNumber: a.ReleaseNumber, Kind: "asset", At: start.Unix(), Method: method, Route: "/asset"}
	if api {
		e.Kind = "api"
		e.Route = "/api/*"
	} else if landingPage {
		e.Kind = "invite"
		e.Route = "/" + rel
	} else if rel == "" || rel == "index.html" || strings.Contains(r.Headers["accept"], "text/html") {
		e.Kind = "navigation"
		e.Route = "/"
	}
	// Public and invitation-only apps never receive or record a direct
	// visitor's Tailscale identity. Only mixed apps opt into both identities.
	if mixed && a.Access != "mixed" {
		id = nil
	}
	if id != nil {
		e.Actor = id.Login
		e.Device = id.Name
		e.DeviceID = id.Node
		e.OS = id.OS
	}
	browser(&e, r.Headers["user-agent"])
	defer func() {
		if method == "HEAD" {
			out.Body = ""
		}
		if g.DisableAnalytics {
			return
		}
		e.Status = out.StatusCode
		e.DurationMS = time.Since(start).Milliseconds()
		e.Bytes = int64(len(out.Body))
		if out.IsBase64Encoded {
			e.Bytes = int64(base64.StdEncoding.DecodedLen(len(out.Body)) - len(out.Body) + len(strings.TrimRight(out.Body, "=")))
		}
		telemetry, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if err := g.Repo.Record(telemetry, e); err != nil {
			log.Printf("activity write failed (%T)", err)
		}
	}()
	if !g.allowed(a, id, shared, mixed) || a.ExpiresAt != 0 && a.ExpiresAt <= start.Unix() {
		e.Kind = "denied"
		return status(404)
	}
	if method != "GET" && method != "HEAD" {
		if site := r.Headers["sec-fetch-site"]; site != "" && site != "same-origin" {
			return status(403)
		}
		if origin := r.Headers["origin"]; origin != "" || mixed {
			u, err := url.Parse(a.URL)
			if err != nil || origin != "https://"+u.Host {
				return status(403)
			}
		}
	}
	if rel == "" && !strings.HasSuffix(r.RawPath, "/") {
		out = status(308)
		out.Headers["location"] = base
		return
	}
	var share model.Share
	if invites {
		if landingPage {
			return g.open(ctx, r, base, &e)
		}
		req := http.Request{Header: http.Header{"Cookie": r.Cookies}}
		cookie, err := req.Cookie(cookieName(slug))
		if err != nil && a.Access != "mixed" {
			e.Kind = "denied"
			return status(404)
		}
		if cookie != nil {
			share, err = g.Repo.Session(ctx, slug, cookie.Value)
			if err != nil {
				e.Kind = "denied"
				out = fail(err)
				if mixed && errors.Is(err, store.ErrNotFound) {
					// Never silently submit a guest's response as anonymous.
					// A fresh visit can proceed without the stale grant.
					out.Cookies = []string{sessionCookie(slug, base, "", -1)}
				}
				return out
			}
			e.ShareID = share.ID
		}
	}
	viewer := mixed && a.Access == "mixed" && rel == "_perchkit/viewer"
	if mixed && (viewer || api) && id != nil && id.UserID != "" && len(g.SubjectKey) < 32 {
		return status(503)
	}
	if viewer {
		e.Kind, e.Route = "viewer", "/_perchkit/viewer"
		if method != "GET" && method != "HEAD" {
			return status(405)
		}
		v, err := g.visitor(ctx, a, id, share, browserViewer)
		if err != nil {
			return fail(err)
		}
		return v.viewer()
	}
	if api {
		if a.Function == "" {
			return status(404)
		}
		return g.invoke(ctx, r, a, rel, share, id)
	}
	if method != "GET" && method != "HEAD" {
		return status(405)
	}
	if rel == "" || strings.HasSuffix(rel, "/") {
		rel += "index.html"
	}
	prefix := "releases/" + slug + "/" + a.Version + "/"
	data, err := g.Backend.Asset(ctx, prefix+rel)
	if errors.Is(err, store.ErrNotFound) && a.SPA && path.Ext(rel) == "" {
		rel = "index.html"
		data, err = g.Backend.Asset(ctx, prefix+rel)
	}
	if err != nil {
		return fail(err)
	}
	out = status(200)
	typ := mime.TypeByExtension(path.Ext(rel))
	if typ == "" {
		typ = "application/octet-stream"
	}
	out.Headers["content-type"] = typ
	if method != "HEAD" {
		out.IsBase64Encoded = true
		out.Body = base64.StdEncoding.EncodeToString(data)
	}
	return
}
func browser(e *model.Event, ua string) {
	for _, b := range []string{"Edg", "Firefox", "Chrome", "Safari", "curl"} {
		if strings.Contains(ua, b+"/") {
			e.Browser = b
			break
		}
	}
	if e.OS == "" {
		for _, os := range []string{"iPhone", "iPad", "Android", "Windows", "Macintosh", "Linux"} {
			if strings.Contains(ua, os) {
				e.OS = os
				break
			}
		}
	}
}
