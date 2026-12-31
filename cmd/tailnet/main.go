// Command tailnet serves Perchkit apps on a Tailscale node.
// Run on an existing trusted host with an AWS profile or instance role.
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"regexp"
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

// Use one process and persistent state directory per hostname.
type listenerConfig struct {
	mode, node, state, mount, profile, funnel string
}

var nodeLabel = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")

func (c listenerConfig) validate() error {
	if !nodeLabel.MatchString(c.node) || c.state == "" {
		return errors.New("set PERCHKIT_NODE and a unique TS_STATE_DIR")
	}
	switch c.mode {
	case "management":
		if c.profile == "" || c.mount != "" || c.funnel != "" && c.funnel != "off" {
			return errors.New("management requires a private profile and forbids app mounts and Funnel")
		}
	case "private":
		if c.profile != "" || c.funnel != "" && c.funnel != "off" || c.mount != "" && !nodeLabel.MatchString(c.mount) {
			return errors.New("private nodes allow only private apps and an optional PERCHKIT_MOUNT slug")
		}
	case "funnel":
		if c.profile != "" || c.mount != "" || c.funnel != "on" {
			return errors.New("Funnel requires PERCHKIT_FUNNEL=on and forbids private profiles and mounts")
		}
	default:
		return errors.New("set PERCHKIT_MODE to private, management or funnel")
	}
	return nil
}

func (c listenerConfig) matches(host string) bool {
	label, suffix, ok := strings.Cut(host, ".")
	return ok && suffix != "" && label == c.node
}

func run(ctx context.Context) error {
	table, bucket := os.Getenv("TABLE_NAME"), os.Getenv("BUCKET_NAME")
	c := listenerConfig{
		mode: os.Getenv("PERCHKIT_MODE"), node: os.Getenv("PERCHKIT_NODE"), state: os.Getenv("TS_STATE_DIR"),
		mount: os.Getenv("PERCHKIT_MOUNT"), profile: os.Getenv("PERCHKIT_MANAGEMENT_PROFILE"),
		funnel: os.Getenv("PERCHKIT_FUNNEL"),
	}
	if err := c.validate(); err != nil {
		return err
	}
	if c.mode != "management" && (table == "" || bucket == "") {
		return errors.New("set TABLE_NAME and BUCKET_NAME for app nodes")
	}
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return err
	}
	g := gateway.New(cfg, table, bucket)
	g.Owners = strings.FieldsFunc(os.Getenv("PERCHKIT_OWNERS"), func(r rune) bool { return r == ',' || r == ' ' })
	g.DisableAnalytics = os.Getenv("PERCHKIT_ANALYTICS") == "off"
	if c.mode == "funnel" || c.mode == "private" && os.Getenv("PERCHKIT_SUBJECT_KEY_FILE") != "" {
		if err := configureMixed(g); err != nil {
			return err
		}
	}
	srv := &tsnet.Server{Hostname: c.node, Dir: c.state}
	defer srv.Close()
	lc, err := srv.LocalClient()
	if err != nil {
		return err
	}
	done := make(chan error, 1)
	serve := func(ln net.Listener, host string, handler http.Handler, management bool) {
		hs := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 64 << 10}
		if management {
			hs.ReadTimeout = 5 * time.Minute
			hs.WriteTimeout = 15 * time.Minute
		}
		log.Printf("Serving https://%s/", host)
		go func() {
			err := hs.Serve(ln)
			select {
			case done <- err:
			case <-ctx.Done():
			}
		}()
	}
	// tsnet keys direct and relayed connections separately. Only the direct
	// listener can call WhoIs, regardless of any forwarded headers.
	direct, err := srv.ListenTLS("tcp", ":443")
	if err != nil {
		return err
	}
	defer direct.Close()
	name, err := nodeName(srv)
	if err != nil {
		return err
	}
	if !c.matches(name) {
		return errors.New("Tailscale hostname differs from PERCHKIT_NODE, check node state and DNS conflicts")
	}
	switch c.mode {
	case "management":
		h, err := management(ctx, name, c.profile, lc.WhoIs, lc.Status)
		if err != nil {
			return err
		}
		serve(direct, name, h, true)
	case "private":
		serve(direct, name, appHandler(g, name, lc.WhoIs, c.node, c.mount, false), false)
	case "funnel":
		g.FunnelHost = name
		funnel, err := srv.ListenFunnel("tcp", ":443", tsnet.FunnelOnly())
		if err != nil {
			return err
		}
		defer funnel.Close()
		serve(direct, name, appHandler(g, name, lc.WhoIs, "", "", true), false)
		serve(funnel, name, appHandler(g, name, nil, "", "", true), false)
	}
	select {
	case <-ctx.Done():
		return nil
	case err := <-done:
		return err
	}
}

func respond(w http.ResponseWriter, r *http.Request, g *gateway.Gateway, id *gateway.Identity) {
	dispatch(w, r, g.Serve, id)
}
func dispatch(w http.ResponseWriter, r *http.Request, handle func(context.Context, gateway.Request, *gateway.Identity) gateway.Response, id *gateway.Identity) {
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
	out := handle(r.Context(), in, id)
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
