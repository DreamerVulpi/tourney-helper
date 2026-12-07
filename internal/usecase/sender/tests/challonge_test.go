package sender_test

import (
	"context"
	"testing"

	entityChallonge "github.com/dreamervulpi/tourney-helper/internal/entity/challonge"
	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
	usecaseSender "github.com/dreamervulpi/tourney-helper/internal/usecase/sender"
)

type fakeChallongeClient struct {
	tournament   entityChallonge.Tournament
	matches      []entityChallonge.MatchOutput
	participants []entityChallonge.ParticipantOutput
	err          error
}

func (f fakeChallongeClient) GetTournament(context.Context, string) (entityChallonge.Tournament, error) {
	return f.tournament, f.err
}

func (f fakeChallongeClient) GetMatches(context.Context, string, []entityChallonge.State) ([]entityChallonge.MatchOutput, error) {
	return f.matches, f.err
}

func (f fakeChallongeClient) ListParticipants(context.Context, string) ([]entityChallonge.ParticipantOutput, error) {
	return f.participants, f.err
}

func TestChallongeGetSetsData(t *testing.T) {
	client := fakeChallongeClient{
		tournament: entityChallonge.Tournament{Name: "Test Cup"},
		participants: []entityChallonge.ParticipantOutput{
			{ID: "1", Name: "Player One", Username: "player_one"},
			{ID: "2", Name: "Player Two", Username: "player_two"},
		},
		matches: []entityChallonge.MatchOutput{
			{
				ID:         "100",
				State:      entityChallonge.Open,
				Round:      1,
				Identifier: "A",
				Relationships: entityChallonge.MatchRelationships{
					Player1: &entityChallonge.PlayerRelation{Data: &entityChallonge.PlayerData{ID: "1"}},
					Player2: &entityChallonge.PlayerRelation{Data: &entityChallonge.PlayerData{ID: "2"}},
				},
			},
			{
				ID:    "101",
				State: entityChallonge.Pending,
				Relationships: entityChallonge.MatchRelationships{
					Player1: &entityChallonge.PlayerRelation{Data: &entityChallonge.PlayerData{ID: "1"}},
				},
			},
			{
				ID:    "102",
				State: entityChallonge.Complete,
				Relationships: entityChallonge.MatchRelationships{
					Player1: &entityChallonge.PlayerRelation{Data: &entityChallonge.PlayerData{ID: "1"}},
					Player2: &entityChallonge.PlayerRelation{Data: &entityChallonge.PlayerData{ID: "missing"}},
				},
			},
		},
	}

	adapter := usecaseSender.NewChallongeAdapter(
		client,
		"Discord",
		"test-cup",
		false,
		"Tekken8",
		map[string]entitySender.Participant{
			"Player One": {MessengerID: "discord-1", MessengerLogin: "player_one", MessengerName: "Discord", GameID: "game-1"},
		},
		func() string { return "Tekken8" },
	)

	sets, err := adapter.GetSetsData(context.Background(), "test-cup")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(sets) != 1 {
		t.Fatalf("expected 1 set, got %d", len(sets))
	}

	set := sets[0]
	if set.SetID != 100 || set.TournamentName != "Test Cup" || set.State != 1 {
		t.Fatalf("unexpected set: %+v", set)
	}
	if set.FullInviteLink != "https://challonge.com/test-cup" {
		t.Fatalf("unexpected invite link: %s", set.FullInviteLink)
	}
	if set.ContactPlayer1.MessengerID != "discord-1" || set.ContactPlayer1.MessengerLogin != "player_one" {
		t.Fatalf("unexpected contact: %+v", set.ContactPlayer1)
	}
	if set.ContactPlayer1.TournamentPlatformName != "Challonge" || set.ContactPlayer1.TournamentPlatformID != "1" {
		t.Fatalf("unexpected tournament contact: %+v", set.ContactPlayer1)
	}
	if set.ContactPlayer1.GameName != "Tekken8" || set.ContactPlayer1.GameNickname != "Player One" {
		t.Fatalf("unexpected player data: %+v", set.ContactPlayer1)
	}
	if set.ContactPlayer2.MessengerLogin != "N/D" || set.ContactPlayer2.GameNickname != "Player Two" {
		t.Fatalf("unexpected second player: %+v", set.ContactPlayer2)
	}
}

func TestChallongeMatchState(t *testing.T) {
	cases := map[entityChallonge.State]int{
		entityChallonge.Pending:  1,
		entityChallonge.Open:     1,
		entityChallonge.Complete: 3,
	}
	for state, want := range cases {
		client := fakeChallongeClient{
			tournament: entityChallonge.Tournament{Name: "Cup"},
			participants: []entityChallonge.ParticipantOutput{
				{ID: "1", Name: "P1"},
				{ID: "2", Name: "P2"},
			},
			matches: []entityChallonge.MatchOutput{{
				ID:    "1",
				State: state,
				Relationships: entityChallonge.MatchRelationships{
					Player1: &entityChallonge.PlayerRelation{Data: &entityChallonge.PlayerData{ID: "1"}},
					Player2: &entityChallonge.PlayerRelation{Data: &entityChallonge.PlayerData{ID: "2"}},
				},
			}},
		}
		adapter := usecaseSender.NewChallongeAdapter(client, "Discord", "cup", false, "Tekken8", nil, nil)
		sets, err := adapter.GetSetsData(context.Background(), "cup")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(sets) != 1 || sets[0].State != want {
			t.Fatalf("state %s: got %+v, want %d", state, sets, want)
		}
	}
}
