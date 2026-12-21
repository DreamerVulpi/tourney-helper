package challonge

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	"github.com/dreamervulpi/tourney-helper/internal/entity/challonge"
)

const stationsPerPage = 25

func (c *Client) ListStations(ctx context.Context, tourneySlug string) ([]challonge.StationOutput, error) {
	slug := ExtractSlug(tourneySlug)
	if slug == "" {
		return nil, fmt.Errorf("listStations | empty tournament slug")
	}

	stations := make([]challonge.StationOutput, 0)
	for page := 1; page <= 1000; page++ {
		query := url.Values{
			"page":     {strconv.Itoa(page)},
			"per_page": {strconv.Itoa(stationsPerPage)},
		}

		results, err := GetDataWithQuery[challonge.ApidogStationsResponse](
			c, ctx, challonge.GetStations, query, slug,
		)
		if err != nil {
			return nil, fmt.Errorf("listStations | error getting data: %w", err)
		}

		for _, station := range results.Data {
			output := station.Attributes
			output.ID = station.ID
			stations = append(stations, output)
		}

		if len(results.Data) == 0 {
			break
		}
	}

	return stations, nil
}
