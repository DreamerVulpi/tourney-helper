package dbManager_test

import (
	"testing"

	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
)

func TestEditParticipantMovesStatsToNewGame(t *testing.T) {
	database, ctx := newTestDatabase(t)

	response, err := database.AddParticipant(ctx, entitySender.Participant{
		GameNickname: "GameSwap",
		GameID:       "GAME-1",
		GameName:     "Tekken8",
		Region:       "Europe",
		Locale:       "EN",
		Rating:       100,
	})
	if err != nil {
		t.Fatalf("add participant: %v", err)
	}

	if err := database.EditParticipant(ctx, entitySender.Participant{
		Id:               response.Id,
		GameNickname:     "GameSwap",
		GameID:           "GAME-1",
		GameName:         "SF6",
		PreviousGameName: "Tekken8",
		Region:           "Europe",
		Locale:           "EN",
		Rating:           250,
	}, nil); err != nil {
		t.Fatalf("edit participant: %v", err)
	}

	stats, err := database.Stats.GetParticipantStatsByParticipantId(ctx, entityDB.ParticipantStatsGetRequestById{
		ParticipantId: response.Id,
	})
	if err != nil {
		t.Fatalf("get stats: %v", err)
	}
	if len(stats) != 1 {
		t.Fatalf("expected 1 stats row, got %d: %#v", len(stats), stats)
	}
	if stats[0].GameName != "SF6" {
		t.Fatalf("game name = %s, want SF6", stats[0].GameName)
	}
	if stats[0].Rating != 250 {
		t.Fatalf("rating = %d, want 250", stats[0].Rating)
	}
}
