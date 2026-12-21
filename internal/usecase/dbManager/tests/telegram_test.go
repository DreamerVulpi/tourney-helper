package dbManager_test

import (
	"context"
	"strings"
	"testing"

	dbRepo "github.com/dreamervulpi/tourney-helper/internal/db/repo"
	testutil "github.com/dreamervulpi/tourney-helper/internal/db/repo/tests/testutil"
	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
	usecaseDB "github.com/dreamervulpi/tourney-helper/internal/usecase/db"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/dbManager"
)

func newTestDatabase(t *testing.T) (*dbManager.Database, context.Context) {
	t.Helper()

	conn := testutil.NewTestDB(t)

	return &dbManager.Database{
		Conn:          conn,
		Participant:   usecaseDB.Participant{Repo: &dbRepo.Participants{Conn: conn}},
		Accounts:      usecaseDB.ParticipantAccounts{Repo: &dbRepo.ParticipantAccounts{Conn: conn}},
		Stats:         usecaseDB.ParticipantStats{Repo: &dbRepo.ParticipantStats{Conn: conn}},
		Bans:          usecaseDB.ParticipantBans{Repo: &dbRepo.ParticipantBans{Conn: conn}},
		SentSets:      usecaseDB.SentSet{Repo: &dbRepo.SentSet{Conn: conn}},
		Teams:         usecaseDB.Teams{Repo: &dbRepo.Teams{Conn: conn}},
		Declines:      usecaseDB.ParticipationDeclines{Repo: &dbRepo.ParticipationDeclines{Conn: conn}},
		DebugDeclines: usecaseDB.DebugParticipationDeclines{Repo: &dbRepo.DebugParticipationDeclines{Conn: conn}},
	}, context.Background()
}

func TestRegisterTelegramPlayer_CreatesParticipantStatsAndAccount(t *testing.T) {
	database, ctx := newTestDatabase(t)

	team, err := database.Teams.AddTeam(ctx, entityDB.TeamAddRequest{
		Name: "Team SoloMid",
		Tag:  "TSM",
		Temp: entityDB.TeamTypeStandard,
	})
	if err != nil {
		t.Fatalf("add team: %v", err)
	}

	card, err := database.RegisterTelegramPlayer(ctx, dbManager.TelegramRegistrationInput{
		TelegramUserID: 777,
		TelegramLogin:  "tgplayer",
		LanguageCode:   "ru",
		Nickname:       "PlayerOne",
		GameName:       "tekken",
		GameID:         "K1",
		TeamID:         &team.Id,
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	if card.Nickname != "PlayerOne" {
		t.Fatalf("unexpected nickname: %s", card.Nickname)
	}
	if card.GameName != "Tekken8" {
		t.Fatalf("unexpected game name: %s", card.GameName)
	}
	if card.TeamTag != "TSM" {
		t.Fatalf("unexpected team tag: %s", card.TeamTag)
	}

	linked, err := database.FindTelegramLinkedPlayer(ctx, 777, "tekken")
	if err != nil {
		t.Fatalf("find linked: %v", err)
	}
	if linked.Nickname != "PlayerOne" {
		t.Fatalf("unexpected linked nickname: %s", linked.Nickname)
	}

	byName, err := database.FindPlayerByNickname(ctx, "playerone", "tekken")
	if err != nil {
		t.Fatalf("find by nickname: %v", err)
	}
	if byName.ParticipantID != linked.ParticipantID {
		t.Fatalf("expected same participant")
	}
}

func TestRegisterTelegramPlayer_PreservesRatingOnUpdate(t *testing.T) {
	database, ctx := newTestDatabase(t)

	first, err := database.RegisterTelegramPlayer(ctx, dbManager.TelegramRegistrationInput{
		TelegramUserID: 100,
		TelegramLogin:  "tgplayer",
		Nickname:       "PlayerTwo",
		GameName:       "tekken",
		GameID:         "OLD",
	})
	if err != nil {
		t.Fatalf("first register: %v", err)
	}

	if _, err := database.Stats.EditParticipantStats(ctx, entityDB.ParticipantStatEditRequest{
		ParticipantId: first.ParticipantID,
		GameName:      "Tekken8",
		GameId:        "OLD",
		Rating:        50,
	}); err != nil {
		t.Fatalf("set rating: %v", err)
	}

	second, err := database.RegisterTelegramPlayer(ctx, dbManager.TelegramRegistrationInput{
		TelegramUserID: 100,
		TelegramLogin:  "tgplayer",
		Nickname:       "PlayerTwo",
		GameName:       "tekken",
		GameID:         "NEW",
	})
	if err != nil {
		t.Fatalf("second register: %v", err)
	}

	if second.Rating != 50 {
		t.Fatalf("expected rating to be preserved, got %d", second.Rating)
	}
	if second.GameID != "NEW" {
		t.Fatalf("expected game id to be updated, got %s", second.GameID)
	}
}

func TestRegisterTelegramPlayer_RejectsAccountLinkedToAnotherParticipant(t *testing.T) {
	database, ctx := newTestDatabase(t)

	if _, err := database.RegisterTelegramPlayer(ctx, dbManager.TelegramRegistrationInput{
		TelegramUserID: 555,
		TelegramLogin:  "tgplayer",
		Nickname:       "FirstPlayer",
		GameName:       "tekken",
		GameID:         "A",
	}); err != nil {
		t.Fatalf("first register: %v", err)
	}

	_, err := database.RegisterTelegramPlayer(ctx, dbManager.TelegramRegistrationInput{
		TelegramUserID: 555,
		TelegramLogin:  "tgplayer",
		Nickname:       "SecondPlayer",
		GameName:       "tekken",
		GameID:         "B",
	})
	if err == nil {
		t.Fatal("expected conflict error")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "already linked") {
		t.Fatalf("unexpected error: %v", err)
	}
}
