package sender

import (
	"context"

	entityChallonge "github.com/dreamervulpi/tourney-helper/internal/entity/challonge"
)

type ChallongeClient interface {
	GetTournament(ctx context.Context, slug string) (entityChallonge.Tournament, error)
	GetMatches(ctx context.Context, tourneySlug string, states []entityChallonge.State) ([]entityChallonge.MatchOutput, error)
	ListParticipants(ctx context.Context, tourneySlug string) ([]entityChallonge.ParticipantOutput, error)
}

type ChallongeMatchAdapter struct {
	Client ChallongeClient

	UrlToTournament string
	MessengerName   string
	DebugMode       bool
	Game            string
	GameProvider    func() string
	Contacts        map[string]Participant
	TestUser        Participant
}
