package challonge

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	"github.com/dreamervulpi/tourney-helper/internal/entity/challonge"
)

const matchesPerPage = 25

func (c *Client) GetMatches(ctx context.Context, tourneySlug string, states []challonge.State) ([]challonge.MatchOutput, error) {
	slug := ExtractSlug(tourneySlug)
	if slug == "" {
		return nil, fmt.Errorf("getMatches | empty tournament slug")
	}

	stateValues := states
	if len(stateValues) == 0 {
		stateValues = []challonge.State{""}
	}

	matches := make([]challonge.MatchOutput, 0)
	seen := make(map[string]struct{})
	for _, state := range stateValues {
		for page := 1; page <= 1000; page++ {
			query := url.Values{
				"page":     {strconv.Itoa(page)},
				"per_page": {strconv.Itoa(matchesPerPage)},
			}
			if state != "" {
				query.Set("state", string(state))
			}

			results, err := GetDataWithQuery[challonge.ApidogMatchesResponse](
				c, ctx, challonge.GetMatches, query, slug,
			)
			if err != nil {
				return nil, fmt.Errorf("getMatches | error getting data: %w", err)
			}

			for _, m := range results.Data {
				if _, ok := seen[m.ID]; ok {
					continue
				}
				seen[m.ID] = struct{}{}

				attr := m.Attributes
				attr.ID = m.ID
				attr.Relationships = m.Relationships
				matches = append(matches, attr)
			}

			if len(results.Data) == 0 {
				break
			}
		}
	}

	return matches, nil
}
