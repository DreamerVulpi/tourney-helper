package telegram

import (
	"strings"
	"testing"

	entityLocale "github.com/dreamervulpi/tourney-helper/internal/entity/locale/bot"
)

func TestTeamTagKeyboardUsesNoButton(t *testing.T) {
	keyboard := teamTagKeyboard(entityLocale.Ru)
	if keyboard == nil || len(keyboard.InlineKeyboard) != 1 || len(keyboard.InlineKeyboard[0]) != 1 {
		t.Fatalf("unexpected team tag keyboard: %#v", keyboard)
	}
	button := keyboard.InlineKeyboard[0][0]
	if button.Text != entityLocale.Ru.Telegram.ConfirmNo {
		t.Fatalf("unexpected button text: %q", button.Text)
	}
	if button.CallbackData != "tg_team:none" {
		t.Fatalf("unexpected callback data: %q", button.CallbackData)
	}
}

func TestRegistrationDoneMentionsWaiting(t *testing.T) {
	if !strings.Contains(entityLocale.Ru.Telegram.RegistrationDone, "Ожидайте новых сообщений.") {
		t.Fatalf("ru registration text is missing wait message: %q", entityLocale.Ru.Telegram.RegistrationDone)
	}
	if !strings.Contains(entityLocale.En.Telegram.RegistrationDone, "Wait for new messages.") {
		t.Fatalf("en registration text is missing wait message: %q", entityLocale.En.Telegram.RegistrationDone)
	}
}

func TestBuildMailingStoppedAnnouncement(t *testing.T) {
	text := buildMailingStoppedAnnouncement(entityLocale.Ru, "Cup", false)
	if !strings.Contains(text, "Cup") || !strings.Contains(text, "Всем спасибо за участие!") {
		t.Fatalf("unexpected stop announcement: %q", text)
	}
	if strings.Contains(text, entityLocale.Ru.Telegram.AnnouncementDebugLabel) {
		t.Fatalf("unexpected debug marker: %q", text)
	}

	debugText := buildMailingStoppedAnnouncement(entityLocale.Ru, "Cup", true)
	if !strings.HasPrefix(debugText, entityLocale.Ru.Telegram.AnnouncementDebugLabel+"\n\n") {
		t.Fatalf("expected debug marker: %q", debugText)
	}
}
