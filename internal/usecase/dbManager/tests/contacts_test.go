package dbManager_test

import (
	"testing"

	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
)

func TestParticipantMultipleContactsSync(t *testing.T) {
	database, ctx := newTestDatabase(t)

	response, err := database.AddParticipant(ctx, entitySender.Participant{
		GameNickname: "MultiContact",
		GameID:       "MULTI-1",
		GameName:     "Tekken8",
		Region:       "Europe",
		Locale:       "EN",
		Email:        "multi@example.com",
		Phone:        "+7 999 000-00-00",
		Contacts: []entitySender.ParticipantContact{
			{Platform: "Discord", Login: "multi-discord"},
			{Platform: "Telegram", Login: "multi-telegram"},
			{Platform: "Startgg", Login: "multi-startgg"},
		},
	})
	if err != nil {
		t.Fatalf("add participant: %v", err)
	}

	accounts, err := database.Accounts.GetParticipantAccountsByParticipantId(ctx, struct {
		ParticipantId int `json:"id"`
	}{ParticipantId: response.Id})
	if err != nil {
		t.Fatalf("get accounts: %v", err)
	}
	if len(accounts) != 5 {
		t.Fatalf("expected 5 accounts, got %d: %#v", len(accounts), accounts)
	}

	if err := database.EditParticipant(ctx, entitySender.Participant{
		Id:           response.Id,
		GameNickname: "MultiContact",
		GameID:       "MULTI-1",
		GameName:     "Tekken8",
		Region:       "Europe",
		Locale:       "EN",
		SyncContacts: true,
		Contacts: []entitySender.ParticipantContact{
			{Platform: "Telegram", Login: "multi-telegram"},
			{Platform: "Startgg", Login: "multi-startgg"},
		},
	}, nil); err != nil {
		t.Fatalf("edit participant: %v", err)
	}

	accounts, err = database.Accounts.GetParticipantAccountsByParticipantId(ctx, struct {
		ParticipantId int `json:"id"`
	}{ParticipantId: response.Id})
	if err != nil {
		t.Fatalf("get accounts after edit: %v", err)
	}
	if len(accounts) != 2 {
		t.Fatalf("expected 2 accounts after edit, got %d: %#v", len(accounts), accounts)
	}
	for _, account := range accounts {
		if account.PlatformName == "Discord" || account.PlatformName == "Email" || account.PlatformName == "phone" {
			t.Fatalf("unexpected removed account: %#v", account)
		}
	}
}
