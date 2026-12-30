// Command tailnet serves Perchkit apps over private Tailscale HTTPS Services.
// Run on an existing trusted host with an AWS profile or instance role.
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/YlanAllouche/perchkit/internal/gateway"
	"github.com/aws/aws-sdk-go-v2/config"
	"tailscale.com/tsnet"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}
func run(ctx context.Context) error {
	table, bucket, services := os.Getenv("TABLE_NAME"), os.Getenv("BUCKET_NAME"), os.Getenv("PERCHKIT_SERVICES")
	if table == "" || bucket == "" || services == "" {
		return errors.New("set TABLE_NAME, BUCKET_NAME and PERCHKIT_SERVICES (shared-name,dedicated-name=app-slug)")
	}
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return err
	}
	g := gateway.New(cfg, table, bucket)
	g.Owners = strings.FieldsFunc(os.Getenv("PERCHKIT_OWNERS"), func(r rune) bool { return r == ',' || r == ' ' })
	g.DisableAnalytics = os.Getenv("PERCHKIT_ANALYTICS") == "off"
	srv := &tsnet.Server{Hostname: "perchkit-gateway", Dir: os.Getenv("TS_STATE_DIR")}
	defer srv.Close()
	lc, err := srv.LocalClient()
	if err != nil {
		return err
	}
	done := make(chan error, 1)
	for _, mapping := range strings.Split(services, ",") {
		service, mount, dedicated := strings.Cut(strings.TrimSpace(mapping), "=")
		if service == "" || dedicated && mount == "" {
			return errors.New("invalid service mapping")
		}
		// TCP forwarding preserves a WhoIs mapping for the real peer. Never take
		// an identity from a client-controlled Host or X-Forwarded-* header.
		ln, err := srv.ListenService("svc:"+service, tsnet.ServiceModeTCP{Port: 443, TerminateTLS: true})
		if err != nil {
			return err
		}
		defer ln.Close()
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !strings.EqualFold(strings.TrimSuffix(r.Host, ":443"), ln.FQDN) {
				http.NotFound(w, r)
				return
			}
			who, err := lc.WhoIs(r.Context(), r.RemoteAddr)
			if err != nil || who.Node == nil || who.Node.StableID == "" {
				http.NotFound(w, r)
				return
			}
			id := gateway.Identity{Node: string(who.Node.StableID), Name: strings.TrimSuffix(who.Node.Name, "."), Service: service, Mount: mount}
			if who.Node.Hostinfo.Valid() {
				id.OS = who.Node.Hostinfo.OS()
			}
			if !who.Node.IsTagged() && who.UserProfile != nil {
				id.Login = who.UserProfile.LoginName
			}
			respond(w, r, g, &id)
		})
		hs := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 60 * time.Second}
		log.Printf("Serving https://%s/", ln.FQDN)
		go func() {
			err := hs.Serve(ln)
			select {
			case done <- err:
			case <-ctx.Done():
			}
		}()
	}
	select {
	case <-ctx.Done():
		return nil
	case err := <-done:
		return err
	}
}

func respond(w http.ResponseWriter, r *http.Request, g *gateway.Gateway, id *gateway.Identity) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<20))
	if err != nil {
		w.WriteHeader(413)
		return
	}
	in := gateway.Request{Version: "2.0", RawPath: r.URL.EscapedPath(), RawQueryString: r.URL.RawQuery, Headers: map[string]string{}, QueryStringParameters: map[string]string{}, Cookies: r.Header.Values("Cookie")}
	in.RequestContext.HTTP.Method = r.Method
	in.RequestContext.RequestID = rand.Text()
	for k := range r.Header {
		in.Headers[strings.ToLower(k)] = r.Header.Get(k)
	}
	for k, v := range r.URL.Query() {
		in.QueryStringParameters[k] = strings.Join(v, ",")
	}
	if !utf8.Valid(body) {
		in.IsBase64Encoded = true
		in.Body = base64.StdEncoding.EncodeToString(body)
	} else {
		in.Body = string(body)
	}
	out := g.Serve(r.Context(), in, id)
	data := []byte(out.Body)
	if out.IsBase64Encoded {
		data, err = base64.StdEncoding.DecodeString(out.Body)
		if err != nil {
			w.WriteHeader(502)
			return
		}
	}
	for k, v := range out.Headers {
		w.Header().Set(k, v)
	}
	for _, c := range out.Cookies {
		w.Header().Add("Set-Cookie", c)
	}
	w.WriteHeader(out.StatusCode)
	_, _ = w.Write(data)
}
