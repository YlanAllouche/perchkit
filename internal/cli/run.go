// Package cli implements the user-facing command contract.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/YlanAllouche/perchkit/internal/deploy"
	"github.com/YlanAllouche/perchkit/internal/model"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
)

const usage = `perchkit — publish small apps on AWS

  init --config-file profile.json    Install an operator profile
  doctor                             Verify AWS session, table and S3 listing
  deploy [path] [--name slug] [--access public|link|tailnet|tailnet-link|team|me]
        [--output dir] [--api file] [--expires 7d] [--dry-run] [--no-build]
        [--allow identity,identity] [--host service] [--spa]
  list | status slug | open slug | releases slug
  rollback slug [--version version]  Restore a previous release, keeping current access
  access slug --access mode          Change visibility; previously public copies may persist
  expire slug --expires 7d           Expire a protected app
  remove slug                        Retire routes and shares, retain release and app data
  share slug [--label label] [--recipient ref] [--expires 7d] [--max-uses 1]
  shares slug | revoke slug --id id
  activity [slug] | audit [slug] | stats [slug] [--since 7d] [--limit 200] [--denied]
  logs slug [--since 1h]             Read app Lambda logs
  costs                              Read your configured AWS budget
  dashboard                          Start a private operator dashboard on loopback
  --version                          Print the CLI version

Add --json for a machine-readable result. The default audience for a new app
is public unless your profile overrides it. Existing apps keep their audience.
Use --dry-run to inspect files locally. Only run builds in trusted projects.
`

func Run(ctx context.Context, args []string, w io.Writer) error {
	o, pos, err := parse(args)
	if err != nil {
		return err
	}
	if len(pos) == 0 || pos[0] == "help" || pos[0] == "-h" || o["help"] != "" {
		_, err = io.WriteString(w, usage)
		return err
	}
	cmd := pos[0]
	arg := ""
	if len(pos) > 1 {
		arg = pos[1]
	}
	if len(pos) > 2 {
		return errors.New("unexpected extra arguments")
	}
	var b *deploy.Bundle
	if err := validateOptions(cmd, o); err != nil {
		return err
	}
	if cmd == "deploy" {
		if arg == "" {
			arg = "."
		}
		b, err = deploy.Build(arg, deploy.Manifest{Name: o["name"], Output: o["output"], API: o["api"], Access: o["access"]}, o["no-build"] == "")
		if err != nil {
			return err
		}
		if o["dry-run"] != "" {
			b.Build = nil // Never echo build command arguments into machine-readable output.
			return printResult(w, b, o)
		}
		arg = b.Name
	} else {
		switch cmd {
		case "init", "list", "doctor", "costs":
			if arg != "" {
				return fmt.Errorf("%s takes no positional arguments", cmd)
			}
		case "activity", "stats", "audit":
		case "open", "status", "releases", "shares", "access", "expire", "rollback", "remove", "share", "revoke", "logs":
			if arg == "" {
				return fmt.Errorf("%s requires an app slug", cmd)
			}
		default:
			return fmt.Errorf("unknown command %q; see perchkit help", cmd)
		}
		if arg != "" && !deploy.ValidSlug(arg) {
			return errors.New("invalid app slug")
		}
	}
	file, err := configPath()
	if err != nil {
		return err
	}
	if cmd == "init" {
		if err := initProfile(o["config-file"], file); err != nil {
			return err
		}
		return printResult(w, map[string]string{"profile": file}, o)
	}
	p, err := loadProfile(file)
	if err != nil {
		return err
	}
	c, err := connect(ctx, p)
	if err != nil {
		return err
	}
	value, err := c.execute(ctx, cmd, arg, b, o)
	if err != nil {
		return err
	}
	return printResult(w, value, o)
}

func printResult(w io.Writer, v any, o options) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if o["json"] == "" {
		enc.SetIndent("", "  ")
	}
	return enc.Encode(v)
}

func (c *client) execute(ctx context.Context, cmd, slug string, b *deploy.Bundle, o options) (result any, err error) {
	switch cmd {
	case "costs":
		return c.costs(ctx)
	case "doctor":
		if _, err := c.Apps(ctx); err != nil {
			return nil, err
		}
		if _, err := c.keys(ctx, "public/__doctor__/"); err != nil {
			return nil, err
		}
		return map[string]any{"ok": true, "caller": c.actor, "region": c.Region, "url": c.URL, "defaultAccess": c.DefaultAccess}, nil
	case "list":
		return c.Apps(ctx)
	case "releases":
		return c.releases(ctx, slug)
	case "shares":
		return c.Shares(ctx, slug)
	case "activity", "audit", "stats":
		return c.activity(ctx, slug, cmd, o)
	case "deploy", "access", "rollback", "remove", "expire", "share", "revoke":
		unlock, lockErr := c.lock(ctx, slug)
		if lockErr != nil {
			return nil, lockErr
		}
		defer func() { err = errors.Join(err, unlock()) }()
	}
	if cmd == "deploy" {
		return c.publish(ctx, b, o)
	}
	a, err := c.App(ctx, slug)
	if err != nil {
		return nil, err
	}
	switch cmd {
	case "status":
		return a, nil
	case "open":
		program := "xdg-open"
		args := []string{a.URL}
		switch runtime.GOOS {
		case "darwin":
			program = "open"
		case "windows":
			program = "rundll32"
			args = []string{"url.dll,FileProtocolHandler", a.URL}
		}
		return a, exec.CommandContext(ctx, program, args...).Run()
	case "share":
		return c.share(ctx, a, o)
	case "revoke":
		id := o["id"]
		if id == "" {
			return nil, errors.New("revoke requires --id")
		}
		if err := c.Revoke(ctx, slug, id); err != nil {
			return nil, err
		}
		return map[string]string{"revoked": id}, c.record(ctx, a, "revoke", id)
	case "rollback":
		return c.rollback(ctx, a, o["version"])
	case "expire", "access":
		if cmd == "expire" && o["expires"] == "" {
			return nil, errors.New("expire requires --expires")
		}
		if cmd == "access" && o["access"] == "" {
			return nil, errors.New("access requires --access")
		}
		next := a
		if err := c.configure(&next, o["access"], o); err != nil {
			return nil, err
		}
		next.UpdatedAt = time.Now().Unix()
		if err := c.activate(ctx, a, next); err != nil {
			return nil, err
		}
		return next, c.record(ctx, next, cmd, "")
	case "remove":
		return map[string]string{"removed": slug}, c.remove(ctx, a)
	case "logs":
		if a.Function == "" {
			return nil, errors.New("app has no Lambda")
		}
		since := o["since"]
		if since == "" {
			since = "1h"
		}
		start, err := relativeTime(since, false)
		if err != nil {
			return nil, err
		}
		logs, err := cloudwatchlogs.NewFromConfig(c.cfg).FilterLogEvents(ctx, &cloudwatchlogs.FilterLogEventsInput{LogGroupName: aws.String("/aws/lambda/perchkit-app-" + slug), StartTime: aws.Int64(start * 1000), Limit: aws.Int32(200)})
		if err != nil {
			return nil, err
		}
		return logs.Events, nil
	}
	return nil, errors.New("unsupported command")
}

func (c *client) activity(ctx context.Context, slug, cmd string, o options) (any, error) {
	since, err := relativeTime(o["since"], false)
	if err != nil {
		return nil, err
	}
	limit := 200
	if o["limit"] != "" {
		limit, err = strconv.Atoi(o["limit"])
		if err != nil || limit < 1 || limit > 5000 {
			return nil, errors.New("limit must be between 1 and 5000")
		}
	}
	apps := []model.App{{Slug: slug}}
	if slug == "" {
		apps, err = c.Apps(ctx)
		if err != nil {
			return nil, err
		}
	}
	events := []model.Event{}
	if cmd != "audit" && o["denied"] == "" {
		nav, err := c.navigation(ctx, slug, since, limit)
		if err != nil {
			return nil, fmt.Errorf("static activity: %w", err)
		}
		events = append(events, nav...)
	}
	for _, a := range apps {
		rows, err := c.Events(ctx, a.Slug, int32(limit))
		if err != nil {
			return nil, err
		}
		for _, e := range rows {
			if strings.HasPrefix(e.Kind, "audit.") != (cmd == "audit") || e.At < since || o["denied"] != "" && e.Kind != "denied" && e.Status != 403 && e.Status != 401 {
				continue
			}
			events = append(events, e)
		}
	}
	sort.Slice(events, func(i, j int) bool { return events[i].At > events[j].At })
	if len(events) > limit {
		events = events[:limit]
	}
	if cmd == "stats" {
		counts := map[string]int{}
		byApp := map[string]int{}
		for _, e := range events {
			counts[e.Kind]++
			byApp[e.Slug]++
		}
		return map[string]any{"sampleSize": len(events), "byApp": byApp, "byKind": counts}, nil
	}
	return events, nil
}
