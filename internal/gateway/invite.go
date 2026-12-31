package gateway

import (
	"context"
	"encoding/base64"
	"encoding/json"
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

// The link's fragment stays off the wire until a human chooses to open it.
const landing = `<!doctype html><html lang="en"><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Open invitation · Perchkit</title>
<style>
body{margin:0;min-height:100svh;display:grid;place-content:center;font:17px/1.6 system-ui;color:#142e29;background:#f3f6ef}
main{margin:1rem;max-width:24rem}small{letter-spacing:.15em;font-weight:bold;color:#397464}h1{line-height:1.12;font-size:2.5rem}
button{background:#175743;color:white;font:600 1rem system-ui;padding:1rem 2rem;border:none;border-radius:.6rem;cursor:pointer}
button:disabled{opacity:.6}
</style>
<main><small>PERCHKIT</small><h1>You’ve been invited.</h1>
<p id="message" role="status">Open this link to start your private session.</p>
<button type="button" id="redeem">Open invitation →</button></main>
<script>
const fragment = location.hash.slice(1);
const token = /^[A-Za-z0-9_-]{22}$/.test(fragment) ? fragment : new URLSearchParams(fragment).get('invite');
history.replaceState(null, '', location.pathname);
const button = document.getElementById('redeem');
function denied(){
 button.disabled = true;
 document.getElementById('message').textContent = 'This invitation is unavailable. Request a new link from the sender.';
}
if (!token) denied();
button.onclick = async () => {
 button.disabled = true;
 try {
   const r = await fetch(location.pathname,{method:'POST',headers:{'Content-Type':'application/json'},body: JSON.stringify({token})});
   if(r.ok) location.replace('./'); else denied();
 } catch { button.disabled = false; }
};
</script></html>`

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
			Token string `json:"token"`
		}
		if err := json.Unmarshal(data, &body); err != nil || body.Token == "" {
			return status(400)
		}
		session, shareID, err := g.Repo.Redeem(ctx, e.Slug, body.Token)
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
