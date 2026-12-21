package dbManager_test

import (
	"testing"

	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
)

func TestSyncParticipantNoGameDoesNotOverwriteExistingGameStats(t *testing.T) {
	database, ctx := newTestDatabase(t)

	api := entitySender.Participant{
		GameNickname:            "Player",
		GameID:                  "TK8-ID",
		GameName:                "Tekken8",
		Region:                  "Europe",
		Locale:                  "EN",
		MessengerName:           "Discord",
		MessengerLogin:          "player",
		TournamentPlatformName:  "Startgg",
		TournamentPlatformLogin: "player",
		Rating:                  1500,
	}

	if _, err := database.AddParticipant(ctx, api); err != nil {
		t.Fatalf("add participant: %v", err)
	}

	dbData, err := database.GetParticipant(ctx, api)
	if err != nil {
		t.Fatalf("get participant: %v", err)
	}

	noGame := api
	noGame.GameName = "N/D"
	noGame.GameID = "N/D"

	if _, err := database.SyncParticipant(ctx, noGame, dbData); err != nil {
		t.Fatalf("sync participant with no game: %v", err)
	}

	stat, err := database.Stats.GetParticipantStatsByGame(ctx, entityDB.ParticipantStatGetRequestByGame{
		ParticipantId: dbData.Id,
		GameName:      "Tekken8",
	})
	if err != nil {
		t.Fatalf("get Tekken8 stats: %v", err)
	}
	if stat.GameId != "TK8-ID" || stat.Rating != 1500 {
		t.Fatalf("existing game stats changed: %#v", stat)
	}

	if _, err := database.Stats.GetParticipantStatsByGame(ctx, entityDB.ParticipantStatGetRequestByGame{
		ParticipantId: dbData.Id,
		GameName:      "N/D",
	}); err == nil {
		t.Fatal("unexpected N/D stats row")
	}
}
