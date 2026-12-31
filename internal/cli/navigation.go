package cli

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/YlanAllouche/perchkit/internal/deploy"
	"github.com/YlanAllouche/perchkit/internal/model"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
)

// CloudFront Functions send logs to us-east-1 regardless of origin region.
func (c *client) navigation(ctx context.Context, slug string, since int64, limit int) ([]model.Event, error) {
	if c.NavigationLogs == "" {
		return nil, nil
	}
	cfg := c.cfg
	cfg.Region = "us-east-1"
	logs := cloudwatchlogs.NewFromConfig(cfg)
	out := []model.Event{}
	// Read the most recent windows first. FilterLogEvents orders results oldest first.
	end := time.Now().Unix() + 1
	if oldest := end - 30*86400; since < oldest {
		since = oldest
	}
	for width := int64(86400); end > since && len(out) < limit; width *= 2 {
		start := max(since, end-width)
		in := &cloudwatchlogs.FilterLogEventsInput{LogGroupName: &c.NavigationLogs, StartTime: aws.Int64(start * 1000), EndTime: aws.Int64(end*1000 - 1), FilterPattern: aws.String(`"PK_NAV"`)}
		pages := cloudwatchlogs.NewFilterLogEventsPaginator(logs, in)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				return nil, err
			}
			for _, line := range page.Events {
				event, ok := parseNav(aws.ToString(line.Message), aws.ToString(line.EventId), aws.ToInt64(line.Timestamp))
				if ok && (slug == "" || event.Slug == slug) {
					out = append(out, event)
				}
			}
		}
		end = start
	}
	return out, nil
}

func parseNav(message, id string, ms int64) (model.Event, bool) {
	_, data, ok := strings.Cut(message, "PK_NAV ")
	if !ok {
		return model.Event{}, false
	}
	var nav struct {
		Slug, Version, Browser, OS string
		Status, ReleaseNumber      int
	}
	if json.Unmarshal([]byte(data), &nav) != nil || !deploy.ValidSlug(nav.Slug) {
		return model.Event{}, false
	}
	return model.Event{Slug: nav.Slug, Version: nav.Version, ReleaseNumber: nav.ReleaseNumber, Status: nav.Status, OS: nav.OS, Browser: nav.Browser, ID: id, At: ms / 1000, Kind: "navigation", Method: "GET", Route: "/"}, true
}
