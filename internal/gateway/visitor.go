package gateway

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"slices"

	"github.com/YlanAllouche/perchkit/internal/model"
)

// visitorContext is built on the gateway for the app Lambda. An invitation
// identifies a grant, independently of any Tailscale account on the connection.
type visitorContext struct {
	Version int             `json:"version"`
	Access  string          `json:"access"`
	Subject *visitorSubject `json:"subject"`
	Grant   *visitorGrant   `json:"grant"`
	Roles   []string        `json:"roles"`
	Owner   bool            `json:"owner"`
	Creator bool            `json:"creator"`
}

type visitorSubject struct {
	Provider string `json:"provider"`
	ID       string `json:"id"`
}

type visitorGrant struct {
	ShareID     string `json:"shareId"`
	Recipient   string `json:"recipient"`
	DisplayName string `json:"displayName,omitempty"`
}

type visitorTarget int

const (
	appBackend visitorTarget = iota
	browserViewer
)

func (g *Gateway) visitor(ctx context.Context, a model.App, id *Identity, sh model.Share, target visitorTarget) (visitorContext, error) {
	v := visitorContext{Version: 1, Access: a.Access, Roles: []string{}}
	if sh.ID != "" {
		v.Grant = &visitorGrant{ShareID: sh.ID, Recipient: sh.Recipient, DisplayName: sh.DisplayName}
	}
	if id == nil || id.Node == "" || id.UserID == "" || len(g.SubjectKey) < 32 {
		return v, nil
	}
	mac := hmac.New(sha256.New, g.SubjectKey)
	mac.Write([]byte("perchkit/visitor/v1\x00" + a.Slug + "\x00" + id.UserID))
	v.Subject = &visitorSubject{Provider: "tailscale", ID: base64.RawURLEncoding.EncodeToString(mac.Sum(nil))}
	v.Owner = id.UserID == a.OwnerID
	entries := g.Organizers[a.Slug]
	organizer := v.Owner || slices.Contains(entries, id.UserID)
	creatorOrganizers := slices.Contains(entries, "creators")
	// The backend can authorize any action independently. The browser only
	// needs a grant read when it can affect the organizer hint.
	if target == appBackend || (!organizer && creatorOrganizers) {
		enabled, err := g.Repo.IsCreator(ctx, id.UserID)
		if err != nil {
			return visitorContext{}, err
		}
		v.Creator = enabled
	}
	if a.Access == "mixed" && (organizer || creatorOrganizers && v.Creator) {
		v.Roles = append(v.Roles, "organizer")
	}
	return v, nil
}

// Only return what the browser needs to choose its UI. App backends must use
// the trusted Lambda context when authorizing a request, never this response.
func (v visitorContext) viewer() Response {
	identity := "anonymous"
	if v.Subject != nil {
		identity = v.Subject.Provider
	} else if v.Grant != nil {
		identity = "share"
	}
	data, _ := json.Marshal(struct {
		Identity      string   `json:"identity"`
		HasInvitation bool     `json:"hasInvitation"`
		Roles         []string `json:"roles"`
	}{identity, v.Grant != nil, v.Roles})
	out := status(200)
	out.Headers["content-type"] = "application/json"
	out.Body = string(data)
	return out
}
