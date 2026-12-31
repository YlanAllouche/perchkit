// Package model defines the public JSON contract used by the CLI and gateway.
package model

// Times are Unix seconds. A zero expiry means no user-specified deadline.
type App struct {
	Funnel        bool     `json:"funnel,omitempty"`
	Slug          string   `json:"slug"`
	OwnerID       string   `json:"ownerId,omitempty"`
	Paused        bool     `json:"paused,omitempty"`
	Suspended     bool     `json:"suspended,omitempty"`
	Access        string   `json:"access"`
	Version       string   `json:"version"`
	ReleaseNumber int      `json:"releaseNumber,omitempty"`
	Function      string   `json:"function"`
	URL           string   `json:"url"`
	Host          string   `json:"host"`
	Allowed       []string `json:"allowed"`
	SPA           bool     `json:"spa"`
	ExpiresAt     int64    `json:"expiresAt"`
	UpdatedAt     int64    `json:"updatedAt"`
}

// Share intentionally excludes its bearer secret as well as its digest.
type Share struct {
	DisplayName string `json:"displayName,omitempty"`
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Label       string `json:"label"`
	Recipient   string `json:"recipient"`
	MaxUses     int64  `json:"maxUses"`
	Uses        int64  `json:"uses"`
	ExpiresAt   int64  `json:"expiresAt"`
	CreatedAt   int64  `json:"createdAt"`
	Revoked     bool   `json:"revoked"`
}

type Event struct {
	ShareLabel    string `json:"shareLabel,omitempty" dynamodbav:"-"`
	ID            string `json:"id"`
	Slug          string `json:"slug"`
	Version       string `json:"version"`
	ReleaseNumber int    `json:"releaseNumber,omitempty"`
	Kind          string `json:"kind"`
	Actor         string `json:"actor"`
	Device        string `json:"device"`
	DeviceID      string `json:"deviceId"`
	OS            string `json:"os"`
	Browser       string `json:"browser"`
	ShareID       string `json:"shareId"`
	Method        string `json:"method"`
	Route         string `json:"route"`
	Status        int    `json:"status"`
	At            int64  `json:"at"`
	DurationMS    int64  `json:"durationMs"`
	Bytes         int64  `json:"bytes"`
}
