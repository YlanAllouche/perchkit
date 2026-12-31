package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/YlanAllouche/perchkit/internal/deploy"
	"github.com/YlanAllouche/perchkit/internal/model"
)

func managementOrigin(host string) (string, error) {
	if !strings.Contains(host, "://") {
		host = "https://" + host
	}
	u, err := url.Parse(host)
	if err != nil || u.Scheme != "https" || u.User != nil || !strings.HasSuffix(u.Hostname(), ".ts.net") || u.Path != "" && u.Path != "/" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || (u.Port() != "" && u.Port() != "443" && u.Port() != "9443") {
		return "", errors.New("use a private .ts.net HTTPS hostname (port 443 or 9443)")
	}
	return "https://" + u.Host, nil
}

// A management connection should always reach the selected service directly.
// In particular, do not replay a deployment body at a redirect target.
var remoteHTTP = &http.Client{
	Transport:     &http.Transport{ForceAttemptHTTP2: true},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func connectRemote(ctx context.Context, file, host string, w io.Writer, o options) error {
	endpoint, err := managementOrigin(host)
	if err != nil {
		return err
	}
	if _, err := os.Stat(file); err == nil {
		prev, err := loadProfile(file)
		if err != nil || prev.ManagementURL == "" {
			return errors.New("keeping existing operator profile, set PERCHKIT_CONFIG to a new path for management")
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	raw, err := callRemote(ctx, endpoint, "whoami", "", nil, nil)
	if err != nil {
		return err
	}
	var account Principal
	if json.Unmarshal(raw, &account) != nil || !validUserID(account.ID) {
		return errors.New("invalid management response")
	}
	if err := saveProfile(file, profile{ManagementURL: endpoint}); err != nil {
		return err
	}
	return printResult(w, account, o)
}

func runRemote(ctx context.Context, endpoint, cmd, arg string, b *deploy.Bundle, o options, w io.Writer) error {
	method := cmd
	if cmd == "open" {
		method = "status"
	}
	raw, err := callRemote(ctx, endpoint, method, arg, b, o)
	if err != nil {
		return err
	}
	if cmd == "open" {
		var a model.App
		if json.Unmarshal(raw, &a) != nil || !strings.HasPrefix(a.URL, "https://") {
			return errors.New("invalid application URL")
		}
		if err := openApp(ctx, a); err != nil {
			return err
		}
	}
	return printResult(w, raw, o)
}

func callRemote(ctx context.Context, endpoint, cmd, arg string, b *deploy.Bundle, o options) (json.RawMessage, error) {
	path := endpoint + "/api/v1/" + cmd
	if arg != "" {
		path += "/" + arg
	}
	query := url.Values{}
	for k, v := range o {
		switch k {
		case "name", "json", "no-build", "output", "api":
			continue
		}
		query.Set(k, v)
	}
	var body io.Reader
	if b != nil {
		if b.Access != "" && o["access"] == "" {
			query.Set("manifest-access", b.Access)
		}
		data, err := b.Upload()
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(data)
	}
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	method := "GET"
	if mutation(cmd) {
		method = "POST"
	}
	req, err := http.NewRequestWithContext(ctx, method, path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Perchkit", "1")
	if body != nil {
		req.Header.Set("Content-Type", "application/x-tar")
	}
	resp, err := remoteHTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot reach management gateway %s, check Tailscale and connect again", endpoint)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		var result struct{ Error string }
		if json.Unmarshal(raw, &result) == nil && result.Error != "" {
			return nil, fmt.Errorf("gateway HTTP %d: %s", resp.StatusCode, result.Error)
		}
		return nil, fmt.Errorf("gateway HTTP %d", resp.StatusCode)
	}
	if !json.Valid(raw) {
		return nil, errors.New("invalid management response")
	}
	return json.RawMessage(raw), nil
}
