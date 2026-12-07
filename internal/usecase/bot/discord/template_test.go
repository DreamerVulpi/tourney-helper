package discord

import (
	"testing"

	"github.com/dreamervulpi/tourney-helper/config"
	entityLocale "github.com/dreamervulpi/tourney-helper/internal/entity/locale/bot"
	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
	usecaseSender "github.com/dreamervulpi/tourney-helper/internal/usecase/sender"
)

func TestPrepareMsgSetData_RespectsInvitationStructure(t *testing.T) {
	structure := config.DefaultInvitationStructure()
	// Hide settings and put check-in first in the contact section.
	structure.Sections[1].Visible = false
	structure.Sections[0].Normal = []config.InvitationField{
		{ID: "checkin", Visible: true},
		{ID: "nickname", Visible: true},
	}

	cfg := config.NotificationSystem{
		Rules:               config.RulesMatches{StandardFormat: "FT2", FinalsFormat: "FT3", Stage: "Random", Rounds: 3, Duration: 60},
		InvitationStructure: structure,
	}

	sender := &DiscordSender{Runtime: usecaseSender.NewRuntimeConfig(cfg)}
	set := entitySender.SetData{
		TournamentName: "Cup",
		FullInviteLink: "https://example.com",
		ContactPlayer1: entitySender.Participant{},
		ContactPlayer2: entitySender.Participant{GameNickname: "Opponent", GameID: "ID"},
	}

	message, err := sender.prepareMsgSetData(set.ContactPlayer2, set, entityLocale.En)
	if err != nil {
		t.Fatalf("prepareMsgSetData: %v", err)
	}
	if message.Title == "" {
		t.Fatal("expected title to be rendered")
	}
	if len(message.Fields) < 2 {
		t.Fatalf("expected fields, got %d", len(message.Fields))
	}
	if message.Fields[0].Name != entityLocale.En.InviteMessage.MessageHeader {
		t.Fatalf("expected contact section header first, got %q", message.Fields[0].Name)
	}
	if message.Fields[1].Name != entityLocale.En.InviteMessage.CheckIn {
		t.Fatalf("expected check-in first, got %q", message.Fields[1].Name)
	}
}
