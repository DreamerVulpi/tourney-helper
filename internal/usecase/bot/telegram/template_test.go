package telegram

import (
	"strings"
	"testing"

	"github.com/dreamervulpi/tourney-helper/config"
	entityLocale "github.com/dreamervulpi/tourney-helper/internal/entity/locale/bot"
	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
	usecaseSender "github.com/dreamervulpi/tourney-helper/internal/usecase/sender"
)

func testSender() *TelegramSender {
	cfg := config.NotificationSystem{
		Rules: config.RulesMatches{
			StandardFormat: "FT2",
			FinalsFormat:   "FT3",
			Stage:          "Random",
			Rounds:         3,
			Duration:       60,
		},
		Stream: config.StreamLobby{
			Area:          "Europe",
			Language:      "any",
			Conn:          "LAN",
			Crossplatform: true,
			Passcode:      "1234",
			LinkToLobby:   "https://lobby.example",
		},
	}
	return &TelegramSender{Runtime: usecaseSender.NewRuntimeConfig(cfg)}
}

func TestBuildInvite_UsesOpponentData(t *testing.T) {
	sender := testSender()
	local := entityLocale.En

	recipient := entitySender.Participant{GameNickname: "Recipient", GameID: "RECIPIENT-ID"}
	opponent := entitySender.Participant{
		GameNickname:   "Opponent",
		GameID:         "OPPONENT-ID",
		MessengerLogin: "opponent_tg",
		MessengerID:    "777",
	}
	set := entitySender.SetData{
		TournamentName: "Test Cup",
		FullInviteLink: "https://example.com/checkin",
	}

	text, keyboard := sender.buildInvite(recipient, opponent, set, local, "[P1] ")

	if !strings.Contains(text, "<code>Opponent</code>") {
		t.Fatalf("expected opponent nickname in message:\n%s", text)
	}
	if !strings.Contains(text, "<code>OPPONENT-ID</code>") {
		t.Fatalf("expected opponent game id in message:\n%s", text)
	}
	if !strings.Contains(text, "@opponent_tg") {
		t.Fatalf("expected opponent telegram contact in message:\n%s", text)
	}
	if strings.Contains(text, "RECIPIENT-ID") {
		t.Fatalf("recipient game id must not be used:\n%s", text)
	}
	if !strings.Contains(text, "[P1]") {
		t.Fatalf("expected test prefix:\n%s", text)
	}
	if !strings.Contains(text, "https://example.com/checkin") {
		t.Fatalf("expected check-in link:\n%s", text)
	}

	if keyboard == nil || len(keyboard.InlineKeyboard) == 0 {
		t.Fatal("expected inline keyboard")
	}
	buttons := keyboard.InlineKeyboard[0]
	if len(buttons) != 2 {
		t.Fatalf("expected 2 buttons, got %d", len(buttons))
	}
	if buttons[0].URL != "https://github.com/DreamerVulpi/tourney-helper" {
		t.Fatalf("unexpected github button: %+v", buttons[0])
	}
}

func TestBuildInvite_StreamBranch(t *testing.T) {
	sender := testSender()
	local := entityLocale.En

	opponent := entitySender.Participant{GameNickname: "StreamOpponent", GameID: "ID"}
	set := entitySender.SetData{
		TournamentName: "Stream Cup",
		StreamName:     "channel",
		StreamSourse:   "TWITCH",
		FullInviteLink: "https://example.com/checkin",
	}

	text, _ := sender.buildInvite(entitySender.Participant{}, opponent, set, local, "")

	if !strings.Contains(text, "https://www.twitch.tv/channel") {
		t.Fatalf("expected stream link:\n%s", text)
	}
	if !strings.Contains(text, "1234") {
		t.Fatalf("expected passcode:\n%s", text)
	}
	if !strings.Contains(text, "https://lobby.example") {
		t.Fatalf("expected lobby link:\n%s", text)
	}
}
