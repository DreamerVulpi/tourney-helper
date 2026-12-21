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

	text, keyboard, _ := sender.buildInvite(recipient, opponent, set, local, "[P1] ")

	if !strings.Contains(text, "`Opponent`") {
		t.Fatalf("expected opponent nickname in message:\n%s", text)
	}
	if !strings.Contains(text, "`OPPONENT-ID`") {
		t.Fatalf("expected opponent game id in message:\n%s", text)
	}
	if !strings.Contains(text, `@opponent\_tg`) {
		t.Fatalf("expected opponent telegram contact in message:\n%s", text)
	}
	if strings.Contains(text, "RECIPIENT-ID") {
		t.Fatalf("recipient game id must not be used:\n%s", text)
	}
	if !strings.Contains(text, `\[P1\]`) {
		t.Fatalf("expected test prefix:\n%s", text)
	}
	if !strings.Contains(text, "https://example.com/checkin") {
		t.Fatalf("expected check-in link:\n%s", text)
	}
	if strings.Contains(text, "<b>") || strings.Contains(text, "<i>") || strings.Contains(text, "<code>") || strings.Contains(text, "<a ") {
		t.Fatalf("expected MarkdownV2, got HTML:\n%s", text)
	}
	if !strings.Contains(text, "*Tournament Test Cup*") {
		t.Fatalf("expected markdown title:\n%s", text)
	}
	if !strings.Contains(text, `_by DreamerVulpi \| [Twitch](https://www.twitch.tv/dreamervulpi) \| [TourneyHelper](https://github.com/DreamerVulpi/tourney-helper)_`) {
		t.Fatalf("expected markdown footer:\n%s", text)
	}

	if keyboard == nil || len(keyboard.InlineKeyboard) == 0 {
		t.Fatal("expected inline keyboard")
	}
	buttons := keyboard.InlineKeyboard[0]
	if len(buttons) != 1 {
		t.Fatalf("expected 1 button, got %d", len(buttons))
	}
	if buttons[0].URL != entityLocale.En.DonateField.URL {
		t.Fatalf("unexpected donate button: %+v", buttons[0])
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

	text, _, _ := sender.buildInvite(entitySender.Participant{}, opponent, set, local, "")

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

func TestBuildInvite_RespectsInvitationStructure(t *testing.T) {
	structure := config.DefaultInvitationStructure()
	// Hide contact section and put format first in settings.
	structure.Sections[0].Visible = false
	structure.Sections[1].Normal = []config.InvitationField{
		{ID: "format", Visible: true},
		{ID: "rounds", Visible: true},
	}

	cfg := config.NotificationSystem{
		Rules:               config.RulesMatches{StandardFormat: "FT2", FinalsFormat: "FT3", Stage: "Random", Rounds: 3, Duration: 60},
		InvitationStructure: structure,
	}
	sender := &TelegramSender{Runtime: usecaseSender.NewRuntimeConfig(cfg)}
	set := entitySender.SetData{
		TournamentName: "Cup",
		FullInviteLink: "https://example.com",
		ContactPlayer1: entitySender.Participant{},
		ContactPlayer2: entitySender.Participant{GameNickname: "Opponent", GameID: "ID"},
	}

	text, _, photo := sender.buildInvite(entitySender.Participant{}, set.ContactPlayer2, set, entityLocale.En, "")
	if photo == "" {
		t.Fatal("expected standard logo to be present")
	}
	if strings.Contains(text, entityLocale.En.InviteMessage.MessageHeader) {
		t.Fatal("expected contact section to be hidden")
	}
	if !strings.Contains(text, "Format") {
		t.Fatalf("expected settings fields:\n%s", text)
	}
}

func TestBuildInvite_EscapesUserMarkdown(t *testing.T) {
	sender := testSender()
	opponent := entitySender.Participant{
		GameNickname:   "Opponent_*name*",
		GameID:         "ID.123!",
		MessengerLogin: "user_name",
	}
	set := entitySender.SetData{
		TournamentName: "Cup_2024.!",
		FullInviteLink: "https://example.com/checkin_(1)",
	}

	text, _, _ := sender.buildInvite(entitySender.Participant{}, opponent, set, entityLocale.En, "")

	if !strings.Contains(text, `*Tournament Cup\_2024\.\!*`) {
		t.Fatalf("expected escaped title:\n%s", text)
	}
	if !strings.Contains(text, "`Opponent_*name*`") {
		t.Fatalf("expected code nickname:\n%s", text)
	}
	if !strings.Contains(text, `user\_name`) {
		t.Fatalf("expected escaped contact:\n%s", text)
	}
	if !strings.Contains(text, `[https://example\.com/checkin\_\(1\)](https://example.com/checkin_(1\))`) {
		t.Fatalf("expected escaped link:\n%s", text)
	}
}

func TestEscapeMarkdownV2(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"_", `\_`},
		{"*", `\*`},
		{"[", `\[`},
		{"]", `\]`},
		{"(", `\(`},
		{")", `\)`},
		{"~", `\~`},
		{"`", "\\`"},
		{">", `\>`},
		{"#", `\#`},
		{"+", `\+`},
		{"-", `\-`},
		{"=", `\=`},
		{"|", `\|`},
		{"{", `\{`},
		{"}", `\}`},
		{".", `\.`},
		{"!", `\!`},
		{"\\", `\\`},
	}
	for _, tc := range cases {
		if got := escapeMarkdownV2(tc.in); got != tc.want {
			t.Fatalf("escape %q: got %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestEscapeMarkdownV2CodeAndURL(t *testing.T) {
	if got, want := escapeMarkdownV2Code("a`b\\c"), "a\\`b\\\\c"; got != want {
		t.Fatalf("code escape: got %q, want %q", got, want)
	}
	if got, want := escapeMarkdownV2URL("https://example.com/a)b\\c"), `https://example.com/a\)b\\c`; got != want {
		t.Fatalf("url escape: got %q, want %q", got, want)
	}
	if got, want := linkText("Twitch", "https://example.com/a)b"), `[Twitch](https://example.com/a\)b)`; got != want {
		t.Fatalf("link: got %q, want %q", got, want)
	}
}

func TestBuildInvite_IncludesDeclineButton(t *testing.T) {
	sender := testSender()
	set := entitySender.SetData{
		TournamentName: "Test Cup",
		FullInviteLink: "https://example.com/checkin",
		DeclineToken:   "decline-token",
	}

	_, keyboard, _ := sender.buildInvite(entitySender.Participant{}, entitySender.Participant{}, set, entityLocale.En, "")

	if keyboard == nil || len(keyboard.InlineKeyboard) == 0 {
		t.Fatal("expected inline keyboard")
	}
	buttons := keyboard.InlineKeyboard[0]
	if len(buttons) != 2 {
		t.Fatalf("expected donate and decline buttons, got %d", len(buttons))
	}
	if buttons[1].CallbackData != "decline:decline-token" {
		t.Fatalf("unexpected decline callback: %+v", buttons[1])
	}
}
