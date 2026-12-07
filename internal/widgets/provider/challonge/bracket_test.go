package challonge_test

import (
	"context"
	"testing"

	provider "github.com/dreamervulpi/tourney-helper/internal/widgets/provider/challonge"
)

func TestGetBracket(t *testing.T) {
	p := provider.NewBracketProvider()

	bracket, err := p.GetBracket(context.Background(), "https://challonge.com/ru/8ixktdvp")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bracket.Label != "8ixktdvp" {
		t.Fatalf("unexpected label: %q", bracket.Label)
	}
	if bracket.EmbedURL != "https://challonge.com/8ixktdvp/module" {
		t.Fatalf("unexpected embed URL: %q", bracket.EmbedURL)
	}
	if len(bracket.Rounds) != 0 {
		t.Fatalf("expected no rounds, got %v", bracket.Rounds)
	}
}
