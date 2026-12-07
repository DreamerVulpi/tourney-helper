package dbManager_test

import (
	"testing"

	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
)

func TestParticipantPhoneContact(t *testing.T) {
	database, ctx := newTestDatabase(t)

	response, err := database.AddParticipant(ctx, entitySender.Participant{
		GameNickname:            "PhonePlayer",
		GameID:                  "PHONE-1",
		GameName:                "Tekken8",
		Region:                  "Europe",
		Locale:                  "EN",
		MessengerName:           "Discord",
		MessengerLogin:          "phoneplayer",
		Phone:                   "+7 999 123-45-67",
		TournamentPlatformName:  "Startgg",
		TournamentPlatformLogin: "phoneplayer",
	})
	if err != nil {
		t.Fatalf("add participant: %v", err)
	}
	id := response.Id

	account, err := database.Accounts.GetParticipantAccountByParticipantAndPlatform(ctx, id, "phone")
	if err != nil {
		t.Fatalf("get phone account: %v", err)
	}
	if account.ContactData == nil || *account.ContactData != "+7 999 123-45-67" {
		t.Fatalf("unexpected phone contact: %#v", account.ContactData)
	}
	if !account.IsFound {
		t.Fatalf("expected phone account to be found")
	}

	if err := database.EditParticipant(ctx, entitySender.Participant{
		Id:                      id,
		GameNickname:            "PhonePlayer",
		GameID:                  "PHONE-1",
		GameName:                "Tekken8",
		Region:                  "Europe",
		Locale:                  "EN",
		MessengerName:           "Discord",
		MessengerLogin:          "phoneplayer",
		Phone:                   "+7 999 765-43-21",
		TournamentPlatformName:  "Startgg",
		TournamentPlatformLogin: "phoneplayer",
	}, nil); err != nil {
		t.Fatalf("edit participant: %v", err)
	}

	account, err = database.Accounts.GetParticipantAccountByParticipantAndPlatform(ctx, id, "phone")
	if err != nil {
		t.Fatalf("get phone account after edit: %v", err)
	}
	if account.ContactData == nil || *account.ContactData != "+7 999 765-43-21" {
		t.Fatalf("unexpected phone contact after edit: %#v", account.ContactData)
	}

	result, err := database.GetParticipants(ctx, "Discord", "Startgg", "Tekken8", 10, 0, "")
	if err != nil {
		t.Fatalf("get participants: %v", err)
	}
	if len(result.Items) != 1 || result.Items[0].Phone != "+7 999 765-43-21" {
		t.Fatalf("unexpected participants: %#v", result.Items)
	}

	found, err := database.GetParticipants(ctx, "Discord", "Startgg", "Tekken8", 10, 0, "765-43-21")
	if err != nil {
		t.Fatalf("search participants by phone: %v", err)
	}
	if len(found.Items) != 1 || found.Items[0].Id != id {
		t.Fatalf("expected participant found by phone, got %#v", found.Items)
	}
}
