package config

import "testing"

func TestDefaultInvitationStructure(t *testing.T) {
	structure := DefaultInvitationStructure()

	if len(structure.Sections) != 2 {
		t.Fatalf("expected 2 sections, got %d", len(structure.Sections))
	}
	if structure.Sections[0].ID != "contact" || structure.Sections[1].ID != "settings" {
		t.Fatalf("unexpected section order: %s, %s", structure.Sections[0].ID, structure.Sections[1].ID)
	}
}

func TestEnsureInvitationStructure_FillsMissingParts(t *testing.T) {
	structure := InvitationStructure{}
	structure.EnsureInvitationStructure()

	if len(structure.Sections) != 2 {
		t.Fatalf("expected sections to be filled, got %d", len(structure.Sections))
	}
}

func TestToolsCfg_EnsureSlots(t *testing.T) {
	cfg := ToolsCfg{
		NotificationSystem: NotificationSystem{
			UrlToTournament: "tournament/test/event/test",
		},
	}
	cfg.EnsureSlots()

	if len(cfg.NotificationSystemSlots) != NotificationSystemSlotCount {
		t.Fatalf("expected %d slots, got %d", NotificationSystemSlotCount, len(cfg.NotificationSystemSlots))
	}
	if cfg.NotificationSystemSlots[cfg.ActiveNotificationSystemSlot].UrlToTournament != "tournament/test/event/test" {
		t.Fatal("existing notification configuration must migrate into the active slot")
	}
	if len(cfg.NotificationSystemSlotNames) != NotificationSystemSlotCount {
		t.Fatalf("expected %d slot names, got %d", NotificationSystemSlotCount, len(cfg.NotificationSystemSlotNames))
	}
	if len(cfg.NotificationSystem.InvitationStructure.Sections) == 0 {
		t.Fatal("expected invitation structure to be initialized")
	}
}

func TestToolsCfg_EnsureNotificationDefaultLocale(t *testing.T) {
	cfg := ToolsCfg{
		NotificationSystemSlots: []NotificationSystem{
			{DefaultLocale: "en"},
			{},
		},
	}

	if !cfg.EnsureNotificationDefaultLocale("ru") {
		t.Fatal("expected migration to report changes")
	}
	if cfg.NotificationSystem.DefaultLocale != "ru" {
		t.Fatalf("expected active locale ru, got %q", cfg.NotificationSystem.DefaultLocale)
	}
	if cfg.NotificationSystemSlots[0].DefaultLocale != "en" {
		t.Fatalf("existing slot locale must be preserved, got %q", cfg.NotificationSystemSlots[0].DefaultLocale)
	}
	if cfg.NotificationSystemSlots[1].DefaultLocale != "ru" {
		t.Fatalf("expected empty slot locale to be filled, got %q", cfg.NotificationSystemSlots[1].DefaultLocale)
	}

	if cfg.EnsureNotificationDefaultLocale("en") {
		t.Fatal("expected no changes when all locales are set")
	}
}

func TestNewDefaultTools_HasDefaultLocale(t *testing.T) {
	cfg := NewDefaultTools()
	if cfg.NotificationSystem.DefaultLocale != "en" {
		t.Fatalf("expected default locale en, got %q", cfg.NotificationSystem.DefaultLocale)
	}
	for i, slot := range cfg.NotificationSystemSlots {
		if slot.DefaultLocale != "en" {
			t.Fatalf("slot %d: expected default locale en, got %q", i, slot.DefaultLocale)
		}
	}
}
