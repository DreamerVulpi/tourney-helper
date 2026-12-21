package challonge

import (
	"context"
	"fmt"

	"github.com/dreamervulpi/tourney-helper/internal/entity/challonge"
)

func (c *Client) GetParticipant(ctx context.Context, tourneySlug string, participantId string) (challonge.ParticipantOutput, error) {
	slug := ExtractSlug(tourneySlug)

	result, err := GetData[challonge.ApidogParticipantResponse](c, ctx, challonge.GetParticipant, slug, participantId)
	if err != nil {
		return challonge.ParticipantOutput{}, fmt.Errorf("getParticipant | error getting data: %w", err)
	}
	if result == nil {
		return challonge.ParticipantOutput{}, fmt.Errorf("getParticipant | empty response")
	}

	output := result.Data.Attributes
	output.ID = result.Data.ID
	return output, nil
}
