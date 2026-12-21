package application

import "testing"

func TestParseTournamentURLChallonge(t *testing.T) {
	app := &App{}

	valid := map[string]string{
		"https://challonge.com/test-cup":         "test-cup",
		"https://www.challonge.com/en/test-cup/": "test-cup",
		"https://challonge.com/ru/test_cup":      "test_cup",
	}
	for rawURL, want := range valid {
		got, err := app.ParseTournamentURL("challonge", rawURL, ModeSlug)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", rawURL, err)
		}
		if got != want {
			t.Fatalf("%s: got %q, want %q", rawURL, got, want)
		}
	}

	invalid := []string{
		"https://community.challonge.com/test-cup",
		"https://challonge.com/en/test-cup/extra",
		"https://challonge.com/",
	}
	for _, rawURL := range invalid {
		if _, err := app.ParseTournamentURL("challonge", rawURL, ModeSlug); err == nil {
			t.Fatalf("%s: expected error", rawURL)
		}
	}
}
