package gateway

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"mime"
	"net/http"

	"github.com/YlanAllouche/perchkit/internal/model"
	"github.com/YlanAllouche/perchkit/internal/store"
)

func cookieName(slug string) string { return "__Secure-perchkit-" + slug }

func sessionCookie(slug, base, session string, maxAge int) string {
	cookie := http.Cookie{Name: cookieName(slug), Value: session, Path: base, MaxAge: maxAge, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode}
	return cookie.String()
}

// The fragment stays out of the initial request. Only show a prompt when
// starting a session would spend a limited use, or when opening fails.
//
//go:embed invite.html
var landing string

func (g *Gateway) open(ctx context.Context, r Request, base string, e *model.Event) Response {
	switch r.RequestContext.HTTP.Method {
	case "GET", "HEAD":
		out := status(200)
		out.Headers["content-type"] = "text/html; charset=utf-8"
		out.Headers["content-security-policy"] = "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'"
		out.Body = landing
		return out
	case "POST":
		ct, _, err := mime.ParseMediaType(r.Headers["content-type"])
		if err != nil || ct != "application/json" || len(r.Body) > 1024 {
			return status(400)
		}
		data := []byte(r.Body)
		if r.IsBase64Encoded {
			data, err = base64.StdEncoding.DecodeString(r.Body)
			if err != nil {
				return status(400)
			}
		}
		var body struct {
			Token     string `json:"token"`
			Confirmed bool   `json:"confirmed"`
		}
		if err := json.Unmarshal(data, &body); err != nil || body.Token == "" {
			return status(400)
		}
		session, shareID, err := g.Repo.Redeem(ctx, e.Slug, body.Token, body.Confirmed)
		if errors.Is(err, store.ErrConfirmationRequired) {
			return status(http.StatusPreconditionRequired)
		}
		if err != nil {
			e.Kind = "denied"
			return fail(err)
		}
		e.ShareID = shareID
		e.Kind = "redeemed"
		out := status(204)
		out.Cookies = []string{sessionCookie(e.Slug, base, session, store.SessionSeconds)}
		return out
	default:
		return status(405)
	}
}
