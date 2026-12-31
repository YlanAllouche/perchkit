package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/YlanAllouche/perchkit/internal/cli"
	"github.com/YlanAllouche/perchkit/internal/dashboard"
	"github.com/YlanAllouche/perchkit/internal/gateway"
	"tailscale.com/client/tailscale/apitype"
	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tsnet"
)

type lookup func(context.Context, string) (*apitype.WhoIsResponse, error)

func identity(r *http.Request, resolve lookup) (*gateway.Identity, cli.Principal, error) {
	who, err := resolve(r.Context(), r.RemoteAddr)
	if err != nil || who == nil || who.Node == nil || who.Node.StableID == "" {
		return nil, cli.Principal{}, errors.New("unknown tailnet peer")
	}
	id := &gateway.Identity{Node: string(who.Node.StableID), Name: strings.TrimSuffix(who.Node.Name, ".")}
	if who.Node.Hostinfo.Valid() {
		id.OS = who.Node.Hostinfo.OS()
	}
	var user cli.Principal
	if p := who.UserProfile; !who.Node.IsTagged() && p != nil && p.ID > 0 {
		id.Login, id.UserID = p.LoginName, strconv.FormatInt(int64(p.ID), 10)
		user = cli.Principal{ID: id.UserID, Login: id.Login, DisplayName: p.DisplayName, ProfilePicURL: p.ProfilePicURL}
	}
	return id, user, nil
}

// The gateway sees the peers in its own network map, which can be a subset
// of the tailnet. Never treat a tagged node's profile as a personal account.
func personalAccounts(status *ipnstate.Status) []cli.Principal {
	people := []cli.Principal{}
	seen := map[string]bool{}
	for _, peer := range status.Peer {
		if peer == nil || !peer.InNetworkMap || peer.IsTagged() || peer.ShareeNode || peer.AltSharerUserID != 0 {
			continue
		}
		u := status.User[peer.UserID]
		if u.ID <= 0 || u.ID != peer.UserID || u.LoginName == "" {
			continue
		}
		id := strconv.FormatInt(int64(u.ID), 10)
		if !seen[id] {
			seen[id] = true
			people = append(people, cli.Principal{ID: id, Login: u.LoginName, DisplayName: u.DisplayName, ProfilePicURL: u.ProfilePicURL})
		}
	}
	sort.Slice(people, func(i, j int) bool { return people[i].Login < people[j].Login })
	return people
}

func management(ctx context.Context, host, path string, resolve lookup, status func(context.Context) (*ipnstate.Status, error)) (http.Handler, error) {
	admins := strings.FieldsFunc(os.Getenv("PERCHKIT_ADMINS"), func(r rune) bool { return r == ',' || r == ' ' })
	api, err := cli.NewManagement(ctx, path, admins, func(r *http.Request) (cli.Principal, error) {
		_, user, err := identity(r, resolve)
		if err != nil || user.ID == "" {
			return cli.Principal{}, errors.New("management requires a user-owned Tailscale device")
		}
		return user, nil
	}, func(ctx context.Context) ([]cli.Principal, error) {
		s, err := status(ctx)
		if err != nil {
			return nil, err
		}
		return personalAccounts(s), nil
	})
	if err != nil {
		return nil, err
	}
	return dashboard.Hosted(host, api)
}

func configureMixed(g *gateway.Gateway) error {
	key, err := os.ReadFile(os.Getenv("PERCHKIT_SUBJECT_KEY_FILE"))
	if err != nil || len(key) < 32 {
		return errors.New("mixed access requires PERCHKIT_SUBJECT_KEY_FILE with at least 32 random bytes")
	}
	g.SubjectKey = key
	if roles := os.Getenv("PERCHKIT_ORGANIZERS"); roles != "" {
		if err := json.Unmarshal([]byte(roles), &g.Organizers); err != nil {
			return errors.New("expected PERCHKIT_ORGANIZERS as a JSON map of slug to user ID strings")
		}
	}
	return nil
}

func nodeName(srv *tsnet.Server) (string, error) {
	names := srv.CertDomains()
	if len(names) == 0 {
		return "", errors.New("enable Tailscale HTTPS for the gateway")
	}
	return names[0], nil
}

func appHandler(g *gateway.Gateway, host string, resolve lookup, service, mount string, mixed bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.EqualFold(strings.TrimSuffix(r.Host, ":443"), host) || resolve == nil && !mixed {
			http.NotFound(w, r)
			return
		}
		var id *gateway.Identity
		if resolve != nil {
			peer, _, err := identity(r, resolve)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			id = peer
			id.Service, id.Mount = service, mount
		}
		if mixed {
			dispatch(w, r, g.ServeMixed, id)
		} else {
			respond(w, r, g, id)
		}
	})
}
