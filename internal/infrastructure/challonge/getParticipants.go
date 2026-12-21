package challonge

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	"github.com/dreamervulpi/tourney-helper/internal/entity/challonge"
)

const participantsPerPage = 25

func (c *Client) ListParticipants(ctx context.Context, tourneySlug string) ([]challonge.ParticipantOutput, error) {
	slug := ExtractSlug(tourneySlug)
	if slug == "" {
		return nil, fmt.Errorf("listParticipants | empty tournament slug")
	}

	participants := make([]challonge.ParticipantOutput, 0)
	for page := 1; page <= 1000; page++ {
		query := url.Values{
			"page":     {strconv.Itoa(page)},
			"per_page": {strconv.Itoa(participantsPerPage)},
		}

		results, err := GetDataWithQuery[challonge.ApidogParticipantsResponse](
			c, ctx, challonge.GetParticipants, query, slug,
		)
		if err != nil {
			return nil, fmt.Errorf("listParticipants | error getting data: %w", err)
		}

		for _, participant := range results.Data {
			output := participant.Attributes
			output.ID = participant.ID
			participants = append(participants, output)
		}

		if len(results.Data) == 0 {
			break
		}
	}

	return participants, nil
}
