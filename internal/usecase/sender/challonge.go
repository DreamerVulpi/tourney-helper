package sender

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"

	entityChallonge "github.com/dreamervulpi/tourney-helper/internal/entity/challonge"
	"github.com/dreamervulpi/tourney-helper/internal/entity/sender"
	"github.com/dreamervulpi/tourney-helper/internal/infrastructure/challonge"
)

type ChallongeMatchAdapter struct {
	sender.ChallongeMatchAdapter
}

func NewChallongeAdapter(
	client sender.ChallongeClient,
	messengerName string,
	url string,
	debug bool,
	game string,
	contacts map[string]sender.Participant,
	gameProvider func() string,
) ChallongeMatchAdapter {
	return ChallongeMatchAdapter{
		ChallongeMatchAdapter: sender.ChallongeMatchAdapter{
			Client:          client,
			UrlToTournament: url,
			MessengerName:   messengerName,
			DebugMode:       debug,
			Game:            game,
			GameProvider:    gameProvider,
			Contacts:        contacts,
		},
	}
}

func (c ChallongeMatchAdapter) GetPlatformTournamentName() string {
	return "Challonge"
}

func (c ChallongeMatchAdapter) GetTournamentSlug() (string, error) {
	slug := challonge.ExtractSlug(c.UrlToTournament)
	if slug == "" {
		return "", fmt.Errorf("GetTournamentSlug | Challonge | empty tournament slug")
	}
	return slug, nil
}

func (c ChallongeMatchAdapter) GetTournamentName(ctx context.Context, slug string) (string, error) {
	slug = c.slugOrURL(slug)
	tournament, err := c.Client.GetTournament(ctx, slug)
	if err != nil {
		return "", fmt.Errorf("GetTournamentName | Challonge | %w", err)
	}
	return tournament.Name, nil
}

func (c ChallongeMatchAdapter) GetSetsData(ctx context.Context, slug string) ([]sender.SetData, error) {
	slug = c.slugOrURL(slug)

	states := []entityChallonge.State{entityChallonge.Open}
	if c.DebugMode {
		states = []entityChallonge.State{
			entityChallonge.Open,
			entityChallonge.Pending,
			entityChallonge.Complete,
		}
	}

	matches, err := c.Client.GetMatches(ctx, slug, states)
	if err != nil {
		return nil, fmt.Errorf("GetSetsData | Challonge | get matches: %w", err)
	}
	if len(matches) == 0 {
		return nil, nil
	}

	tournament, err := c.Client.GetTournament(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("GetSetsData | Challonge | get tournament error: %w", err)
	}

	participants, err := c.Client.ListParticipants(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("GetSetsData | Challonge | get participants: %w", err)
	}

	participantsByID := make(map[string]entityChallonge.ParticipantOutput, len(participants))
	for _, participant := range participants {
		participantsByID[participant.ID] = participant
	}

	sets := make([]sender.SetData, 0, len(matches))
	for _, match := range matches {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		participantIDs := matchParticipantIDs(match)
		if len(participantIDs) < 2 {
			log.Printf("GetSetsData | Challonge | skip match %s: not enough participants", match.ID)
			continue
		}

		rawP1, ok := participantsByID[participantIDs[0]]
		if !ok {
			log.Printf("GetSetsData | Challonge | skip match %s: participant %s not found", match.ID, participantIDs[0])
			continue
		}
		rawP2, ok := participantsByID[participantIDs[1]]
		if !ok {
			log.Printf("GetSetsData | Challonge | skip match %s: participant %s not found", match.ID, participantIDs[1])
			continue
		}

		matchID, err := strconv.ParseInt(match.ID, 10, 64)
		if err != nil || matchID <= 0 {
			log.Printf("GetSetsData | Challonge | skip match %s: invalid id: %v", match.ID, err)
			continue
		}

		sets = append(sets, sender.SetData{
			TournamentName: tournament.Name,
			SetID:          matchID,
			RoundNum:       match.Round,
			PhaseGroupId:   0,
			IsFinals:       false,
			ContactPlayer1: c.ConvertContacts(rawP1),
			ContactPlayer2: c.ConvertContacts(rawP2),
			FullInviteLink: fmt.Sprintf("https://challonge.com/%s", slug),
			State:          challongeMatchState(match.State),
		})
	}

	return sets, nil
}

func (c ChallongeMatchAdapter) ConvertContacts(data entityChallonge.ParticipantOutput) sender.Participant {
	name := strings.TrimSpace(data.Name)
	if name == "" {
		name = strings.TrimSpace(data.Username)
	}
	if name == "" {
		name = "N/D"
	}

	login := strings.TrimSpace(data.Username)
	if login == "" {
		login = name
	}

	participant := sender.Participant{
		MessengerLogin:          "N/D",
		MessengerName:           c.MessengerName,
		TournamentPlatformName:  "Challonge",
		TournamentPlatformID:    data.ID,
		TournamentPlatformLogin: login,
		GameName:                c.gameName(),
		GameNickname:            name,
		GameID:                  "N/D",
	}

	if contact, ok := c.contact(data); ok {
		participant.MessengerID = contact.MessengerID
		participant.MessengerLogin = contact.MessengerLogin
		participant.MessengerName = contact.MessengerName
		if contact.GameID != "" {
			participant.GameID = contact.GameID
		}
	}

	return participant
}

func (c ChallongeMatchAdapter) contact(data entityChallonge.ParticipantOutput) (sender.Participant, bool) {
	if len(c.Contacts) == 0 {
		return sender.Participant{}, false
	}
	for _, key := range []string{data.Name, data.Username} {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		if contact, ok := c.Contacts[key]; ok {
			return contact, true
		}
	}
	return sender.Participant{}, false
}

func (c ChallongeMatchAdapter) gameName() string {
	value := strings.TrimSpace(c.Game)
	if c.GameProvider != nil {
		if current := strings.TrimSpace(c.GameProvider()); current != "" {
			value = current
		}
	}
	if sender.IsNoGame(value) {
		return "N/D"
	}
	return value
}

func (c ChallongeMatchAdapter) slugOrURL(slug string) string {
	slug = strings.TrimSpace(slug)
	if slug != "" {
		return challonge.ExtractSlug(slug)
	}
	return challonge.ExtractSlug(c.UrlToTournament)
}

func matchParticipantIDs(match entityChallonge.MatchOutput) []string {
	if match.Relationships.Player1 != nil && match.Relationships.Player1.Data != nil &&
		match.Relationships.Player2 != nil && match.Relationships.Player2.Data != nil {
		return []string{
			match.Relationships.Player1.Data.ID,
			match.Relationships.Player2.Data.ID,
		}
	}

	ids := make([]string, 0, len(match.PointsByParticipant))
	for _, point := range match.PointsByParticipant {
		ids = append(ids, strconv.FormatInt(point.ParticipantID, 10))
	}
	return ids
}

func challongeMatchState(state entityChallonge.State) int {
	switch state {
	case entityChallonge.Pending, entityChallonge.Open:
		return 1
	case entityChallonge.Complete:
		return 3
	default:
		return 0
	}
}
