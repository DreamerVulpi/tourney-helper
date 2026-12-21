package telegram

import (
	"strings"
	"testing"

	entityLocale "github.com/dreamervulpi/tourney-helper/internal/entity/locale/bot"
	entityTelegram "github.com/dreamervulpi/tourney-helper/internal/entity/telegram"
)

func TestAnnouncementTarget(t *testing.T) {
	if got := announcementTarget("group", "debug", false); got != "group" {
		t.Fatalf("expected group target, got %q", got)
	}
	if got := announcementTarget("group", "debug", true); got != "debug" {
		t.Fatalf("expected debug target, got %q", got)
	}
	if got := announcementTarget("group", "", true); got != "" {
		t.Fatalf("expected empty debug target, got %q", got)
	}
}

func TestBuildAnnouncementKeepsButtonAndAddsDebugMarker(t *testing.T) {
	text, keyboard := buildAnnouncement(entityLocale.Ru, "Cup", "tourney_bot", "code123", false)
	if strings.Contains(text, entityLocale.Ru.Telegram.AnnouncementDebugLabel) {
		t.Fatalf("unexpected debug marker in normal announcement: %q", text)
	}
	assertAnnouncementButton(t, keyboard, entityLocale.Ru.Telegram.OpenChatButton, "https://t.me/tourney_bot?start=code123")

	debugText, debugKeyboard := buildAnnouncement(entityLocale.Ru, "Cup", "tourney_bot", "code123", true)
	if !strings.HasPrefix(debugText, entityLocale.Ru.Telegram.AnnouncementDebugLabel+"\n\n") {
		t.Fatalf("expected debug marker, got %q", debugText)
	}
	assertAnnouncementButton(t, debugKeyboard, entityLocale.Ru.Telegram.OpenChatButton, "https://t.me/tourney_bot?start=code123")
}

func assertAnnouncementButton(t *testing.T, keyboard *entityTelegram.InlineKeyboardMarkup, label, url string) {
	t.Helper()
	if keyboard == nil || len(keyboard.InlineKeyboard) != 1 || len(keyboard.InlineKeyboard[0]) != 1 {
		t.Fatalf("unexpected announcement keyboard: %#v", keyboard)
	}
	button := keyboard.InlineKeyboard[0][0]
	if button.Text != label {
		t.Fatalf("unexpected button label: %q", button.Text)
	}
	if button.URL != url {
		t.Fatalf("unexpected button url: %q", button.URL)
	}
}
