package challonge_test

import (
	"strings"
	"testing"

	entity "github.com/dreamervulpi/tourney-helper/internal/entity/widgets"
	renderer "github.com/dreamervulpi/tourney-helper/internal/widgets/renderer/challonge"
)

func TestRenderEmbeddedBracket(t *testing.T) {
	r := renderer.NewRenderer()
	html, err := r.RenderWithTheme(&entity.Bracket{
		EmbedURL: "https://challonge.com/test-cup/module",
		Rounds:   []int{-2, -1, 1, 2},
	}, "challonge")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, expected := range []string{
		`src="https://challonge.com/test-cup/module"`,
		`const allRounds = [-2,-1,1,2]`,
		`const winnersRounds = [1,2]`,
		`const losersRounds = [-2,-1]`,
		`ChallongeJSAPIAction`,
		`if (!Array.isArray(rounds) || rounds.length === 0) {`,
	} {
		if !strings.Contains(html, expected) {
			t.Fatalf("expected %q in html", expected)
		}
	}
}
