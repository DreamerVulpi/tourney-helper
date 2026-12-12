package dbManager_test

import (
	"testing"
	"time"

	"github.com/dreamervulpi/tourney-helper/internal/db/repo/tests/testutil"
	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
	usecaseSender "github.com/dreamervulpi/tourney-helper/internal/usecase/sender"
)

func TestParticipationDeclineUpsertUpdatesOnlyReceivedAt(t *testing.T) {
	database, ctx := newTestDatabase(t)
	participantID := testutil.InsertParticipant(t, database.Conn, testutil.ParticipantFixture{
		Nickname: "Decliner",
		Region:   "Europe",
		Locale:   "EN",
	})

	first, err := database.UpsertDecline(ctx, entityDB.ParticipationDeclineAddRequest{
		ParticipantId:       participantID,
		ParticipantNickname: "Decliner",
		TournamentPlatform:  "Startgg",
		TournamentSlug:      "tournament/test/event/test",
		SetId:               100,
		Side:                1,
		DeliveryMethod:      "Discord",
		DeliveryRef:         "discord:0",
		SetState:            intPtr(1),
		DeclinerPlatform:    "Discord",
		DeclinerPlatformID:  "111",
		DeclinerNickname:    "FirstClicker",
	})
	if err != nil {
		t.Fatalf("first decline: %v", err)
	}

	time.Sleep(1100 * time.Millisecond)

	second, err := database.UpsertDecline(ctx, entityDB.ParticipationDeclineAddRequest{
		ParticipantId:       participantID,
		ParticipantNickname: "Decliner",
		TournamentPlatform:  "Startgg",
		TournamentSlug:      "tournament/test/event/test",
		SetId:               200,
		Side:                2,
		DeliveryMethod:      "Telegram",
		DeliveryRef:         "telegram:1",
		SetState:            intPtr(2),
		DeclinerPlatform:    "Telegram",
		DeclinerPlatformID:  "222",
		DeclinerNickname:    "SecondClicker",
	})
	if err != nil {
		t.Fatalf("second decline: %v", err)
	}

	if second.Id != first.Id {
		t.Fatalf("expected same record, first=%d second=%d", first.Id, second.Id)
	}
	if second.SetId != 100 || second.Side != 1 || second.DeliveryRef != "discord:0" {
		t.Fatalf("unexpected mutated decline: %#v", second)
	}
	if second.DeclinerPlatform != "Telegram" || second.DeclinerPlatformID != "222" || second.DeclinerNickname != "SecondClicker" {
		t.Fatalf("expected actor to update, got %#v", second)
	}
	if second.ReceivedAt.Before(first.ReceivedAt) {
		t.Fatalf("expected received_at not to go backwards")
	}
}

func TestMaterializeDeclinePreservesSentTime(t *testing.T) {
	database, ctx := newTestDatabase(t)
	participantID := testutil.InsertParticipant(t, database.Conn, testutil.ParticipantFixture{
		Nickname: "Decliner",
		Region:   "Europe",
		Locale:   "EN",
	})

	now := time.Now().Add(-time.Hour)
	if _, err := database.SentSets.AddSentSet(ctx, entityDB.SentSetAddRequest{
		SetId:              100,
		TournamentPlatform: "Startgg",
		DeliveryMethod:     "Discord",
		DeliveryRef:        "discord:0",
		TournamentSlug:     "tournament/test/event/test",
		State:              statePtr(1),
		SentAtP1:           &now,
	}); err != nil {
		t.Fatalf("add sent set: %v", err)
	}

	decline, err := database.UpsertDecline(ctx, entityDB.ParticipationDeclineAddRequest{
		ParticipantId:       participantID,
		ParticipantNickname: "Decliner",
		TournamentPlatform:  "Startgg",
		TournamentSlug:      "tournament/test/event/test",
		SetId:               100,
		Side:                1,
		DeliveryMethod:      "Discord",
		DeliveryRef:         "discord:0",
		SetState:            intPtr(1),
	})
	if err != nil {
		t.Fatalf("upsert decline: %v", err)
	}

	if err := database.MaterializeDeclines(ctx, "Startgg", "tournament/test/event/test"); err != nil {
		t.Fatalf("materialize: %v", err)
	}

	sent, err := database.SentSets.GetSentSet(ctx, 100, "Startgg", "discord:0")
	if err != nil {
		t.Fatalf("get sent set: %v", err)
	}
	if sent.SentAtP1 == nil || !sent.SentAtP1.Equal(now) {
		t.Fatalf("sent time was not preserved: %#v", sent.SentAtP1)
	}
	if sent.DeclinedAtP1 == nil {
		t.Fatalf("expected declined_at_p1")
	}
	if sent.DeclinedAtP1.Sub(decline.ReceivedAt).Abs() > time.Second {
		t.Fatalf("unexpected declined time: %v vs %v", sent.DeclinedAtP1, decline.ReceivedAt)
	}
}

func TestMaterializeDeclineCreatesMissingSentSet(t *testing.T) {
	database, ctx := newTestDatabase(t)
	participantID := testutil.InsertParticipant(t, database.Conn, testutil.ParticipantFixture{
		Nickname: "Decliner",
		Region:   "Europe",
		Locale:   "EN",
	})

	if _, err := database.UpsertDecline(ctx, entityDB.ParticipationDeclineAddRequest{
		ParticipantId:       participantID,
		ParticipantNickname: "Decliner",
		TournamentPlatform:  "Startgg",
		TournamentSlug:      "tournament/test/event/test",
		SetId:               300,
		Side:                2,
		DeliveryMethod:      "Telegram",
		DeliveryRef:         "telegram:1",
		SetState:            intPtr(2),
	}); err != nil {
		t.Fatalf("upsert decline: %v", err)
	}

	if err := database.MaterializeDeclines(ctx, "Startgg", "tournament/test/event/test"); err != nil {
		t.Fatalf("materialize: %v", err)
	}

	sent, err := database.SentSets.GetSentSet(ctx, 300, "Startgg", "telegram:1")
	if err != nil {
		t.Fatalf("get created sent set: %v", err)
	}
	if sent.DeclinedAtP2 == nil {
		t.Fatalf("expected declined_at_p2")
	}
	if sent.SentAtP1 != nil || sent.SentAtP2 != nil {
		t.Fatalf("expected missing sent times, got %#v/%#v", sent.SentAtP1, sent.SentAtP2)
	}
}

func intPtr(value int) *int {
	return &value
}

func statePtr(value int) *entityDB.SetState {
	state := entityDB.ConvertToSetState(value)
	return &state
}

func TestDebugDeclinePersistsWithActor(t *testing.T) {
	database, ctx := newTestDatabase(t)
	service := usecaseSender.NewDeclineService(database)

	if err := service.StartSession(ctx, "Startgg", "tournament/test/event/test", true); err != nil {
		t.Fatalf("start debug session: %v", err)
	}

	token := service.IssueToken(usecaseSender.DeclineTokenMeta{
		ParticipantNickname: "DebugPlayer",
		SetID:               500,
		Side:                1,
		DeliveryMethod:      "Discord",
		DeliveryRef:         "discord:0",
		Debug:               true,
	})
	decline, isDebug, err := service.RecordToken(ctx, token, entityDB.DeclineActor{
		Platform:   "Discord",
		PlatformID: "123",
		Nickname:   "Clicker",
	})
	if err != nil {
		t.Fatalf("record debug decline: %v", err)
	}
	if !isDebug {
		t.Fatal("expected debug decline")
	}
	if decline.DeclinerNickname != "Clicker" {
		t.Fatalf("unexpected actor: %#v", decline)
	}

	list, err := database.GetDebugDeclinesAll(ctx)
	if err != nil {
		t.Fatalf("get debug declines: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected one persisted debug decline, got %#v", list)
	}
	if list[0].DeclinerPlatformID != "123" || list[0].DeclinerNickname != "Clicker" {
		t.Fatalf("unexpected persisted actor: %#v", list[0])
	}

	service.StopSession()
	list, err = database.GetDebugDeclinesAll(ctx)
	if err != nil {
		t.Fatalf("get debug declines after stop: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("debug decline must survive stop, got %#v", list)
	}

	deleted, err := database.DeleteDebugDeclinesBySetKey(ctx, 500, "Startgg", "discord:0")
	if err != nil {
		t.Fatalf("delete debug decline: %v", err)
	}
	if deleted != 1 {
		t.Fatalf("expected one deleted debug decline, got %d", deleted)
	}
}
