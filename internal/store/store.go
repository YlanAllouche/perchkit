// Package store owns the partition layout for Perchkit's shared DynamoDB table.
package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/YlanAllouche/perchkit/internal/model"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type Store struct {
	db    *dynamodb.Client
	table *string
}

func New(cfg aws.Config, table string) *Store {
	return &Store{dynamodb.NewFromConfig(cfg), aws.String(table)}
}

var ErrNotFound = errors.New("not found")

type item = map[string]types.AttributeValue

func str(v string) types.AttributeValue { return &types.AttributeValueMemberS{Value: v} }
func num(v int64) types.AttributeValue  { return &types.AttributeValueMemberN{Value: fmt.Sprint(v)} }
func key(pk, sk string) item            { return item{"pk": str(pk), "sk": str(sk)} }
func marshal(v any) (item, error) {
	return attributevalue.MarshalMapWithOptions(v, func(o *attributevalue.EncoderOptions) { o.TagKey = "json" })
}
func unmarshal(m item, out any) error {
	return attributevalue.UnmarshalMapWithOptions(m, out, func(o *attributevalue.DecoderOptions) { o.TagKey = "json" })
}

func (s *Store) put(ctx context.Context, pk, sk string, v any, ttl int64) error {
	m, err := marshal(v)
	if err != nil {
		return err
	}
	m["pk"] = str(pk)
	m["sk"] = str(sk)
	if ttl > 0 {
		m["ttl"] = num(ttl)
	}
	_, err = s.db.PutItem(ctx, &dynamodb.PutItemInput{TableName: s.table, Item: m})
	return err
}
func (s *Store) get(ctx context.Context, pk, sk string, out any) error {
	r, err := s.db.GetItem(ctx, &dynamodb.GetItemInput{TableName: s.table, Key: key(pk, sk), ConsistentRead: aws.Bool(true)})
	if err != nil {
		return err
	}
	if len(r.Item) == 0 {
		return ErrNotFound
	}
	return unmarshal(r.Item, out)
}
func query[T any](ctx context.Context, s *Store, pk, prefix string, limit int32) ([]T, error) {
	input := &dynamodb.QueryInput{TableName: s.table, KeyConditionExpression: aws.String("pk = :p"), ExpressionAttributeValues: item{":p": str(pk)}, ConsistentRead: aws.Bool(true), ScanIndexForward: aws.Bool(false)}
	if prefix != "" {
		input.KeyConditionExpression = aws.String("pk = :p AND begins_with(sk,:s)")
		input.ExpressionAttributeValues[":s"] = str(prefix)
	}
	list := []T{}
	for {
		if limit > 0 {
			input.Limit = aws.Int32(limit - int32(len(list)))
		}
		r, err := s.db.Query(ctx, input)
		if err != nil {
			return nil, err
		}
		for _, row := range r.Items {
			var v T
			if err := unmarshal(row, &v); err != nil {
				return nil, err
			}
			list = append(list, v)
		}
		if len(r.LastEvaluatedKey) == 0 || limit > 0 && len(list) >= int(limit) {
			return list, nil
		}
		input.ExclusiveStartKey = r.LastEvaluatedKey
	}
}

const UsersPK = "MANAGEMENT_USERS"

// IsCreator reads only the authorization fields for an explicitly granted
// personal account. Admin and app owner permissions are separate.
func (s *Store) IsCreator(ctx context.Context, id string) (bool, error) {
	result, err := s.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: s.table, Key: key(UsersPK, id), ConsistentRead: aws.Bool(true),
		ProjectionExpression:     aws.String("#id, CanCreate, #disabled"),
		ExpressionAttributeNames: map[string]string{"#id": "ID", "#disabled": "Disabled"},
	})
	if err != nil || len(result.Item) == 0 {
		return false, err
	}
	var grant struct {
		ID                  string
		CanCreate, Disabled bool
	}
	if err := attributevalue.UnmarshalMap(result.Item, &grant); err != nil {
		return false, err
	}
	if id == "" || grant.ID != id {
		return false, errors.New("invalid creator record")
	}
	return grant.CanCreate && !grant.Disabled, nil
}

func (s *Store) App(ctx context.Context, slug string) (a model.App, err error) {
	err = s.get(ctx, "APPS", slug, &a)
	return
}
func (s *Store) Apps(ctx context.Context) ([]model.App, error) {
	return query[model.App](ctx, s, "APPS", "", 0)
}
func (s *Store) PutApp(ctx context.Context, a model.App) error {
	return s.put(ctx, "APPS", a.Slug, a, 0)
}
func (s *Store) DeleteApp(ctx context.Context, slug string) error {
	_, err := s.db.DeleteItem(ctx, &dynamodb.DeleteItemInput{TableName: s.table, Key: key("APPS", slug)})
	return err
}

func (s *Store) Record(ctx context.Context, e model.Event) error {
	if e.ID == "" {
		e.ID = rand.Text()
	}
	if e.At == 0 {
		e.At = time.Now().Unix()
	}
	retention := int64(30 * 86400)
	if e.Method == "" {
		retention = 365 * 86400
	}
	return s.put(ctx, "APP#"+e.Slug, fmt.Sprintf("EVENT#%012d#%s", e.At, e.ID), e, e.At+retention)
}
func (s *Store) Events(ctx context.Context, slug string, limit int32) ([]model.Event, error) {
	return query[model.Event](ctx, s, "APP#"+slug, "EVENT#", limit)
}

func digest(token string) string {
	d := sha256.Sum256([]byte(token))
	return base64.RawURLEncoding.EncodeToString(d[:])
}

func (s *Store) NewShare(ctx context.Context, sh model.Share) (model.Share, string, error) {
	if sh.Slug == "" || sh.MaxUses < 0 || sh.ExpiresAt != 0 && sh.ExpiresAt <= time.Now().Unix() {
		return model.Share{}, "", errors.New("invalid share")
	}
	// The link carries a single bearer secret. The public ID locates the grant
	// without disclosing that secret or requiring a secondary index.
	var secret [16]byte
	rand.Read(secret[:])
	token := base64.RawURLEncoding.EncodeToString(secret[:])
	sh.ID = "g_" + digest(token)
	sh.CreatedAt = time.Now().Unix()
	sh.Uses = 0
	sh.Revoked = false
	row, err := marshal(sh)
	if err != nil {
		return model.Share{}, "", err
	}
	row["pk"] = str("SHARES#" + sh.Slug)
	row["sk"] = str("SHARE#" + sh.ID)
	row["digest"] = str(digest(token))
	if sh.ExpiresAt != 0 {
		row["ttl"] = num(sh.ExpiresAt + 30*86400)
	}
	_, err = s.db.PutItem(ctx, &dynamodb.PutItemInput{TableName: s.table, Item: row, ConditionExpression: aws.String("attribute_not_exists(pk)")})
	if err != nil {
		return model.Share{}, "", err
	}
	return sh, token, nil
}

func (s *Store) Shares(ctx context.Context, slug string) ([]model.Share, error) {
	return query[model.Share](ctx, s, "SHARES#"+slug, "SHARE#", 0)
}
func (s *Store) Revoke(ctx context.Context, slug, id string) error {
	_, err := s.db.UpdateItem(ctx, &dynamodb.UpdateItemInput{TableName: s.table, Key: key("SHARES#"+slug, "SHARE#"+id),
		ConditionExpression: aws.String("attribute_exists(pk)"), UpdateExpression: aws.String("SET revoked = :yes, #ttl = :ttl"), ExpressionAttributeNames: map[string]string{"#ttl": "ttl"},
		ExpressionAttributeValues: item{":yes": &types.AttributeValueMemberBOOL{Value: true}, ":ttl": num(time.Now().Unix() + 30*86400)}})
	return err
}

const SessionSeconds = 12 * 60 * 60

func invitationID(token string) string {
	if len(token) != 22 {
		return ""
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(raw) != 16 {
		return ""
	}
	return "g_" + digest(token)
}

var ErrConfirmationRequired = errors.New("invitation requires confirmation")

// Redeem only opens unlimited invitations automatically.
// Uses and the session are committed atomically, even for competing clients.
func (s *Store) Redeem(ctx context.Context, slug, token string, confirmed bool) (session, shareID string, err error) {
	id := invitationID(token)
	if id == "" {
		return "", "", ErrNotFound
	}
	now := time.Now().Unix()
	// Enforce the limit in the write itself. A failed automatic exchange can
	// request confirmation without a separate lookup on the common path.
	limit := "maxUses = :zero"
	if confirmed {
		limit = "(maxUses = :zero OR #uses < maxUses)"
	}
	session = rand.Text()
	row := key("SESSIONS#"+slug, digest(session))
	row["ttl"] = num(now + SessionSeconds)
	row["shareId"] = str(id)
	_, err = s.db.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: []types.TransactWriteItem{
		{Update: &types.Update{TableName: s.table, Key: key("SHARES#"+slug, "SHARE#"+id),
			UpdateExpression:                    aws.String("SET #uses = #uses + :one"),
			ConditionExpression:                 aws.String("#digest = :digest AND revoked = :no AND (expiresAt = :zero OR expiresAt > :now) AND " + limit),
			ReturnValuesOnConditionCheckFailure: types.ReturnValuesOnConditionCheckFailureAllOld,
			ExpressionAttributeNames:            map[string]string{"#uses": "uses", "#digest": "digest"},
			ExpressionAttributeValues:           item{":digest": str(digest(token)), ":zero": num(0), ":one": num(1), ":now": num(now), ":no": &types.AttributeValueMemberBOOL{Value: false}}}},
		{Put: &types.Put{TableName: s.table, Item: row}},
	}})
	if err != nil {
		var cancel *types.TransactionCanceledException
		if errors.As(err, &cancel) {
			for _, r := range cancel.CancellationReasons {
				if aws.ToString(r.Code) == "ConditionalCheckFailed" {
					var sh model.Share
					if !confirmed && unmarshal(r.Item, &sh) == nil && sh.MaxUses > sh.Uses &&
						!sh.Revoked && (sh.ExpiresAt == 0 || sh.ExpiresAt > now) {
						return "", "", ErrConfirmationRequired
					}
					return "", "", ErrNotFound
				}
			}
		}
		return "", "", err
	}
	return session, id, nil
}

// Session re-checks revocation and grant expiry on each protected request.
func (s *Store) Session(ctx context.Context, slug, secret string) (model.Share, error) {
	var sh model.Share
	var session struct {
		ID  string `json:"shareId"`
		TTL int64  `json:"ttl"`
	}
	if secret == "" {
		return sh, ErrNotFound
	}
	if err := s.get(ctx, "SESSIONS#"+slug, digest(secret), &session); err != nil {
		return sh, err
	}
	now := time.Now().Unix()
	if session.TTL <= now {
		return sh, ErrNotFound
	}
	if err := s.get(ctx, "SHARES#"+slug, "SHARE#"+session.ID, &sh); err != nil {
		return sh, err
	}
	if sh.Revoked || sh.ExpiresAt != 0 && sh.ExpiresAt <= now || sh.Slug != slug || sh.ID != session.ID {
		return model.Share{}, ErrNotFound
	}
	return sh, nil
}
