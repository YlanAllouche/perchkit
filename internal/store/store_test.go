package store

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/YlanAllouche/perchkit/internal/model"
	"github.com/aws/aws-sdk-go-v2/aws"
)

// Exercise the AWS SDK serialization and partition layout entirely in memory.
type transport func(string, string) string

func (f transport) Do(req *http.Request) (*http.Response, error) {
	b, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	body := f(req.Header.Get("X-Amz-Target"), string(b))
	status := http.StatusOK
	if strings.HasPrefix(body, `{"__type":`) {
		status = http.StatusBadRequest
	}
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{"Content-Type": []string{"application/x-amz-json-1.0"}}}, nil
}
func testStore(f transport) *Store {
	return New(aws.Config{Region: "ca-central-1", Credentials: aws.AnonymousCredentials{}, HTTPClient: f}, "test-table")
}

func TestShareDigestAndAtomicSession(t *testing.T) {
	var put, txn string
	s := testStore(func(op, body string) string {
		switch {
		case strings.HasSuffix(op, ".PutItem"):
			put = body
		case strings.HasSuffix(op, ".TransactWriteItems"):
			txn = body
		default:
			t.Fatalf("unexpected operation %s", op)
		}
		return "{}"
	})
	ctx := context.Background()
	sh, token, err := s.NewShare(ctx, model.Share{Slug: "party", MaxUses: 1, Recipient: "guest", Uses: 98})
	if err != nil || sh.ID != "g_"+digest(token) || sh.Uses != 0 || len(token) != 22 {
		t.Fatalf("mint: %v", err)
	}
	if raw, err := base64.RawURLEncoding.Strict().DecodeString(token); err != nil || len(raw) != 16 {
		t.Fatal("expected an unpadded 128-bit URL-safe fragment")
	}
	session, shareID, err := s.Redeem(ctx, sh.Slug, token, true)
	if err != nil || shareID != sh.ID || len(session) < 20 || strings.Contains(put+txn, token) || strings.Contains(txn, session) {
		t.Fatalf("bearer token in storage or invalid redemption: %v", err)
	}
	for _, v := range []string{digest(token), "SHARES#party", "SHARE#" + sh.ID} {
		if !strings.Contains(put, v) || !strings.Contains(txn, v) {
			t.Errorf("missing field %q", v)
		}
	}
	for _, v := range []string{digest(session), "SESSIONS#party", "OR #uses", "expiresAt", "revoked", "ConditionExpression"} {
		if !strings.Contains(txn, v) {
			t.Errorf("missing exchange check %q", v)
		}
	}
	var transaction struct{ TransactItems []map[string]json.RawMessage }
	if err := json.Unmarshal([]byte(txn), &transaction); err != nil || len(transaction.TransactItems) != 2 ||
		transaction.TransactItems[0]["Update"] == nil || transaction.TransactItems[1]["Put"] == nil {
		t.Fatal("use count and session must be committed together")
	}
}

func TestRejectInvalidInvitation(t *testing.T) {
	s := testStore(func(op, body string) string {
		t.Fatal("malformed fragments reached the database")
		return "{}"
	})
	for _, token := range []string{"", "short", "id.secret-at-least-twenty", "g_" + digest("secret"), strings.Repeat("!", 22), strings.Repeat("A", 21) + "B"} {
		if _, id, err := s.Redeem(t.Context(), "party", token, false); !errors.Is(err, ErrNotFound) || id != "" {
			t.Fatal("accepted malformed fragment or public grant ID")
		}
	}
}

func TestSessionExpiryAndRevocation(t *testing.T) {
	now := time.Now().Unix()
	for _, c := range []struct {
		name        string
		revoked     bool
		expiry, ttl int64
		slug        string
		valid       bool
	}{
		{"no expiry", false, 0, now + 120, "demo", true},
		{"active", false, now + 120, now + 120, "demo", true},
		{"revoked", true, now + 120, now + 120, "demo", false},
		{"expired share", false, now, now + 120, "demo", false},
		{"expired session", false, now + 120, now, "demo", false},
		{"different app", false, now + 120, now + 120, "other", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := testStore(func(op, body string) string {
				if !strings.HasSuffix(op, ".GetItem") || !strings.Contains(body, `"ConsistentRead":true`) {
					t.Fatal("expected consistent read")
				}
				if strings.Contains(body, "SESSIONS#demo") {
					return fmt.Sprintf(`{"Item":{"shareId":{"S":"id"},"ttl":{"N":"%d"}}}`, c.ttl)
				}
				if !strings.Contains(body, "SHARES#demo") || !strings.Contains(body, "SHARE#id") {
					t.Fatal("incorrect grant lookup")
				}
				return fmt.Sprintf(`{"Item":{"id":{"S":"id"},"slug":{"S":"%s"},"revoked":{"BOOL":%t},"expiresAt":{"N":"%d"},"recipient":{"S":"guest"}}}`, c.slug, c.revoked, c.expiry)
			})
			grant, err := s.Session(t.Context(), "demo", "session")
			if c.valid && (err != nil || grant.Recipient != "guest") || !c.valid && !errors.Is(err, ErrNotFound) {
				t.Fatalf("session: %v, %v", grant, err)
			}
		})
	}
}

func TestCreatorGrant(t *testing.T) {
	for _, tc := range []struct {
		row              string
		allowed, invalid bool
	}{
		{`{}`, false, false},
		{`{"ID":{"S":"123"}}`, false, false},
		{`{"ID":{"S":"123"},"CanCreate":{"BOOL":true}}`, true, false},
		{`{"ID":{"S":"123"},"CanCreate":{"BOOL":false}}`, false, false},
		{`{"ID":{"S":"123"},"CanCreate":{"BOOL":true},"Disabled":{"BOOL":true}}`, false, false},
		{`{"ID":{"S":"999"},"CanCreate":{"BOOL":true}}`, false, true},
	} {
		s := testStore(func(op, body string) string {
			if !strings.HasSuffix(op, ".GetItem") || !strings.Contains(body, `"ConsistentRead":true`) ||
				!strings.Contains(body, "MANAGEMENT_USERS") || !strings.Contains(body, `"sk":{"S":"123"}`) || !strings.Contains(body, "ProjectionExpression") {
				t.Fatal(body)
			}
			return `{"Item":` + tc.row + `}`
		})
		ok, err := s.IsCreator(t.Context(), "123")
		if ok != tc.allowed || (err != nil) != tc.invalid {
			t.Fatal(tc.row, ok, err)
		}
	}
}

func TestAutomaticRedemptionRequiresUnlimitedUses(t *testing.T) {
	const token = "AAECAwQFBgcICQoLDA0ODw"
	for _, tc := range []struct {
		name string
		item string
		want error
	}{
		{"unlimited", "", nil},
		{"limited", `{"maxUses":{"N":"2"},"uses":{"N":"1"}}`, ErrConfirmationRequired},
		{"exhausted", `{"maxUses":{"N":"1"},"uses":{"N":"1"}}`, ErrNotFound},
		{"expired", `{"maxUses":{"N":"1"},"expiresAt":{"N":"1"}}`, ErrNotFound},
		{"revoked", `{"maxUses":{"N":"1"},"revoked":{"BOOL":true}}`, ErrNotFound},
		{"missing", `null`, ErrNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := testStore(func(op, body string) string {
				if !strings.HasSuffix(op, ".TransactWriteItems") || !strings.Contains(body, "AND maxUses = :zero") ||
					strings.Contains(body, "OR #uses") || !strings.Contains(body, `"ReturnValuesOnConditionCheckFailure":"ALL_OLD"`) {
					t.Fatal("automatic exchange must atomically require an unlimited grant")
				}
				if tc.item == "" {
					return "{}"
				}
				return `{"__type":"TransactionCanceledException","CancellationReasons":[{"Code":"ConditionalCheckFailed","Item":` + tc.item + `},{"Code":"None"}]}`
			})
			session, id, err := s.Redeem(t.Context(), "party", token, false)
			if !errors.Is(err, tc.want) || (err != nil && (session != "" || id != "")) {
				t.Fatalf("unexpected redemption result: %v", err)
			}
		})
	}
}
