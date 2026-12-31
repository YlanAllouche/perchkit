package cli

import (
	"context"
	"sort"

	"github.com/YlanAllouche/perchkit/internal/model"
)

// Release rows are immutable. Older clients only stored the version, so
// assign them the unused numbers in publication order. Break ties within
// the same second by version. Always respect numbers recorded at deploy.
func numberReleases(rows []model.App) {
	used := make(map[int]bool, len(rows))
	for _, r := range rows {
		used[r.ReleaseNumber] = true
	}
	if used[0] {
		sort.Slice(rows, func(i, j int) bool {
			if rows[i].UpdatedAt == rows[j].UpdatedAt {
				return rows[i].Version < rows[j].Version
			}
			return rows[i].UpdatedAt < rows[j].UpdatedAt
		})
		next := 1
		for i := range rows {
			if rows[i].ReleaseNumber == 0 {
				for used[next] {
					next++
				}
				rows[i].ReleaseNumber = next
				next++
			}
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ReleaseNumber > rows[j].ReleaseNumber })
}

// Resolve legacy versions only after filtering for access and limiting the
// result. One lookup per app covers every event in the response.
type releaseIndex map[string]map[string]int

func (index releaseIndex) resolve(ctx context.Context, c *client, slug, version string, number *int) error {
	if *number != 0 || version == "" {
		return nil
	}
	if index[slug] == nil {
		rows, err := c.releases(ctx, slug)
		if err != nil {
			return err
		}
		index[slug] = make(map[string]int, len(rows))
		for _, row := range rows {
			index[slug][row.Version] = row.ReleaseNumber
		}
	}
	*number = index[slug][version]
	return nil
}
