package cli

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/YlanAllouche/perchkit/internal/model"
	"github.com/YlanAllouche/perchkit/internal/store"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	ddb "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

var errForbidden = errors.New("not permitted")
var errReserved = errors.New("app name is unavailable or reserved")

// Principal is a WhoIs account on this gateway's single tailnet. Only ID is
// authoritative. Admin comes from operator config and grants from DynamoDB.
type Principal struct {
	ID            string `json:"id"`
	Login         string `json:"login"`
	DisplayName   string `json:"displayName"`
	ProfilePicURL string `json:"profilePicUrl"`
	Admin         bool   `json:"admin"`
	CanCreate     bool   `json:"canCreate"`
	Disabled      bool   `json:"disabled"`
}

func validUserID(id string) bool {
	n, err := strconv.ParseUint(id, 10, 64)
	return err == nil && n > 0 && strconv.FormatUint(n, 10) == id
}

// A nil principal is reserved for the local AWS operator. Remote requests
// always execute on a request-specific copy with a verified principal.
func (c *client) admin() bool { return c.principal == nil || c.principal.Admin }
func (c *client) manages(a model.App) bool {
	return c.admin() || (a.OwnerID != "" && a.OwnerID == c.principal.ID && !c.principal.Disabled)
}
func (c *client) visibleApps(ctx context.Context) ([]model.App, error) {
	apps, err := c.Apps(ctx)
	if err != nil {
		return nil, err
	}
	visible := apps[:0]
	for _, a := range apps {
		if c.manages(a) {
			visible = append(visible, a)
		}
	}
	return visible, nil
}

type attributes = map[string]ddb.AttributeValue

func stringAttr(s string) ddb.AttributeValue { return &ddb.AttributeValueMemberS{Value: s} }
func managementKey(pk, id string) attributes {
	return attributes{"pk": stringAttr(pk), "sk": stringAttr(id)}
}

// Called under the same per-slug lease used by the local operator. A release
// survives remove, so a missing live app does not imply a free name. Reserve
// before any upload, retaining the claim for a retry by the same creator.
func (c *client) reserve(ctx context.Context, slug string) error {
	if !c.principal.CanCreate || c.principal.Disabled {
		return errForbidden
	}
	if _, reserved := c.AppRoles[slug]; reserved {
		return errReserved
	}
	releases, err := c.releases(ctx, slug)
	if err != nil {
		return err
	}
	if len(releases) > 0 {
		return errReserved
	}
	item := managementKey("CREATOR_CLAIMS", slug)
	item["ownerId"] = stringAttr(c.principal.ID)
	_, err = c.db.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: &c.Table, Item: item,
		ConditionExpression:       aws.String("attribute_not_exists(pk) OR ownerId = :owner"),
		ExpressionAttributeValues: attributes{":owner": item["ownerId"]},
	})
	var conditional *ddb.ConditionalCheckFailedException
	if errors.As(err, &conditional) {
		return errReserved
	}
	return err
}

const usersPK = "MANAGEMENT_USERS"

func (c *client) user(ctx context.Context, id string) (Principal, error) {
	r, err := c.db.GetItem(ctx, &dynamodb.GetItemInput{TableName: &c.Table, Key: managementKey(usersPK, id), ConsistentRead: aws.Bool(true)})
	if err != nil {
		return Principal{}, err
	}
	return decodeUser(r.Item)
}

func decodeUser(row attributes) (Principal, error) {
	var p Principal
	if len(row) == 0 {
		return p, store.ErrNotFound
	}
	err := attributevalue.UnmarshalMap(row, &p)
	key, _ := row["sk"].(*ddb.AttributeValueMemberS)
	if err == nil && (!validUserID(p.ID) || key == nil || p.ID != key.Value) {
		return Principal{}, errors.New("invalid stored user ID")
	}
	return p, err
}

// Register display data on first visit or when it changes. Never overwrite
// access flags from an earlier request or accept them from the caller.
func (c *client) discover(ctx context.Context, peer Principal) (Principal, error) {
	prev, err := c.user(ctx, peer.ID)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return Principal{}, err
	}
	if err == nil && peer.Login == prev.Login && peer.DisplayName == prev.DisplayName && peer.ProfilePicURL == prev.ProfilePicURL {
		return prev, nil
	}
	out, err := c.db.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: &c.Table, Key: managementKey(usersPK, peer.ID),
		UpdateExpression:          aws.String("SET #id=:id, #login=:login, DisplayName=:name, ProfilePicURL=:pic"),
		ExpressionAttributeNames:  map[string]string{"#id": "ID", "#login": "Login"},
		ExpressionAttributeValues: attributes{":id": stringAttr(peer.ID), ":login": stringAttr(peer.Login), ":name": stringAttr(peer.DisplayName), ":pic": stringAttr(peer.ProfilePicURL)},
		ReturnValues:              ddb.ReturnValueAllNew,
	})
	if err != nil {
		return Principal{}, err
	}
	return decodeUser(out.Attributes)
}

func (m *management) permissions(p Principal) Principal {
	p.Admin = m.admins[p.ID]
	if p.Admin {
		p.CanCreate = true
		p.Disabled = false
	}
	return p
}

func (m *management) users(ctx context.Context) ([]Principal, error) {
	users := []Principal{}
	pages := dynamodb.NewQueryPaginator(m.client.db, &dynamodb.QueryInput{
		TableName: &m.client.Table, ConsistentRead: aws.Bool(true),
		KeyConditionExpression:    aws.String("pk=:users"),
		ExpressionAttributeValues: attributes{":users": stringAttr(usersPK)},
	})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, item := range page.Items {
			p, err := decodeUser(item)
			if err != nil {
				return nil, err
			}
			users = append(users, m.permissions(p))
		}
	}
	return users, nil
}

// Only accept an ID. Look up the account again at submission time so a stale
// listing or a client-supplied name cannot register arbitrary user identities.
func (c *client) addUser(ctx context.Context, id string, people []Principal) (Principal, error) {
	for _, person := range people {
		if person.ID == id && validUserID(id) {
			p, err := c.discover(ctx, person)
			if err != nil {
				return Principal{}, err
			}
			return p, c.record(ctx, model.App{Slug: "_management"}, "add-user."+id, "")
		}
	}
	return Principal{}, store.ErrNotFound
}

func (c *client) updateUser(ctx context.Context, id, command string, o options) (Principal, error) {
	field := "Disabled"
	switch command {
	case "grant", "revoke-creator":
		if command == "grant" && o["trust-shared-origin"] != "true" {
			return Principal{}, errors.New("only grant a trusted publisher with --trust-shared-origin")
		}
		field = "CanCreate"
	case "enable-user", "disable-user":
	default:
		return Principal{}, errForbidden
	}
	value := command == "grant" || command == "disable-user"
	out, err := c.db.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: &c.Table, Key: managementKey(usersPK, id),
		ConditionExpression:       aws.String("attribute_exists(pk)"),
		UpdateExpression:          aws.String("SET #permission=:value"),
		ExpressionAttributeNames:  map[string]string{"#permission": field},
		ExpressionAttributeValues: attributes{":value": &ddb.AttributeValueMemberBOOL{Value: value}},
		ReturnValues:              ddb.ReturnValueAllNew,
	})
	var conditional *ddb.ConditionalCheckFailedException
	if errors.As(err, &conditional) {
		return Principal{}, store.ErrNotFound
	}
	if err != nil {
		return Principal{}, err
	}
	p, err := decodeUser(out.Attributes)
	if err != nil {
		return Principal{}, err
	}
	return p, c.record(ctx, model.App{Slug: "_management"}, command+"."+id, "")
}

func (c *client) transfer(ctx context.Context, a model.App, id string) (model.App, error) {
	if !c.admin() || !validUserID(id) {
		return a, errForbidden
	}
	p, err := c.user(ctx, id)
	if err != nil {
		return a, err
	}
	if !c.admins[id] && (!p.CanCreate || p.Disabled) {
		return a, errForbidden
	}
	a.OwnerID = id
	a.UpdatedAt = time.Now().Unix()
	if err := c.PutApp(ctx, a); err != nil {
		return a, err
	}
	return a, c.record(ctx, a, "transfer."+id, "")
}
