package startgg

import (
	"testing"

	entityStartgg "github.com/dreamervulpi/tourney-helper/internal/entity/startgg"
)

func originSeed(groupID int64, phaseName, identifier string, groupCount int) *entityStartgg.WidgetSeed {
	return &entityStartgg.WidgetSeed{
		ProgressionSource: &entityStartgg.WidgetSeedProgressionSource{
			OriginPhaseGroup: &entityStartgg.WidgetPhaseGroupRef{
				Id:                groupID,
				DisplayIdentifier: identifier,
				Phase: &entityStartgg.WidgetPhaseRef{
					Name:       phaseName,
					GroupCount: groupCount,
				},
			},
		},
	}
}

func TestBuildPreviousBrackets(t *testing.T) {
	nodes := []entityStartgg.WidgetSetNode{
		{
			Slots: []entityStartgg.WidgetSlot{
				{Seed: originSeed(2, "Top 8", "", 1)},
				{Seed: originSeed(3, "Pools", "A", 4)},
			},
		},
		{
			Slots: []entityStartgg.WidgetSlot{
				{Seed: originSeed(2, "Top 8", "", 1)},
				{Seed: originSeed(1, "Current", "", 1)},
			},
		},
		{
			Slots: []entityStartgg.WidgetSlot{
				{Seed: nil},
				{Seed: &entityStartgg.WidgetSeed{}},
			},
		},
	}

	got := buildPreviousBrackets(nodes, 1)

	if len(got) != 2 {
		t.Fatalf("len = %d, want 2: %+v", len(got), got)
	}

	if got[0].PhaseGroupID != 2 || got[0].Label != "Top 8" {
		t.Fatalf("first = %+v, want group 2 / Top 8", got[0])
	}

	if got[1].PhaseGroupID != 3 || got[1].Label != "Pools (A)" {
		t.Fatalf("second = %+v, want group 3 / Pools (A)", got[1])
	}
}

func TestBuildPreviousBracketsDisambiguatesPoolGroups(t *testing.T) {
	nodes := []entityStartgg.WidgetSetNode{
		{
			Slots: []entityStartgg.WidgetSlot{
				{Seed: originSeed(102, "Bracket", "10", 16)},
				{Seed: originSeed(101, "Bracket", "2", 16)},
			},
		},
		{
			Slots: []entityStartgg.WidgetSlot{
				{Seed: originSeed(103, "Bracket", "3", 16)},
				{Seed: originSeed(102, "Bracket", "10", 16)},
				{Seed: originSeed(199, "Bracket", "99", 16)},
			},
		},
	}

	got := buildPreviousBrackets(nodes, 199)

	want := []string{"Bracket 2", "Bracket 3", "Bracket 10"}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d: %+v", len(got), len(want), got)
	}

	for i, label := range want {
		if got[i].Label != label {
			t.Fatalf("got[%d].Label = %q, want %q (%+v)", i, got[i].Label, label, got)
		}
	}
}

func TestFormatPhaseLabel(t *testing.T) {
	tests := []struct {
		name              string
		phaseName         string
		displayIdentifier string
		groupCount        int
		phaseGroupID      int64
		want              string
	}{
		{
			name:              "multi group numeric identifier",
			phaseName:         "Bracket",
			displayIdentifier: "1",
			groupCount:        16,
			phaseGroupID:      100,
			want:              "Bracket 1",
		},
		{
			name:              "single group hides numeric identifier",
			phaseName:         "Top 8",
			displayIdentifier: "1",
			groupCount:        1,
			phaseGroupID:      100,
			want:              "Top 8",
		},
		{
			name:              "non numeric identifier",
			phaseName:         "Pools",
			displayIdentifier: "A",
			groupCount:        4,
			phaseGroupID:      100,
			want:              "Pools (A)",
		},
		{
			name:              "identifier only",
			displayIdentifier: "1",
			groupCount:        1,
			phaseGroupID:      100,
			want:              "1",
		},
		{
			name:         "fallback",
			phaseGroupID: 100,
			want:         "Phase group 100",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatPhaseLabel(tt.phaseName, tt.displayIdentifier, tt.groupCount, tt.phaseGroupID); got != tt.want {
				t.Fatalf("formatPhaseLabel() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildPreviousBracketsFallbackIdentifiers(t *testing.T) {
	nodes := []entityStartgg.WidgetSetNode{
		{
			Slots: []entityStartgg.WidgetSlot{
				{Seed: originSeed(201, "Bracket", "2", 0)},
				{Seed: originSeed(202, "Bracket", "1", 0)},
			},
		},
	}

	got := buildPreviousBrackets(nodes, 999)

	want := []string{"Bracket 1", "Bracket 2"}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d: %+v", len(got), len(want), got)
	}

	for i, label := range want {
		if got[i].Label != label {
			t.Fatalf("got[%d].Label = %q, want %q (%+v)", i, got[i].Label, label, got)
		}
	}
}

func TestGenerateSlotSetsPreviousBracket(t *testing.T) {
	slot := entityStartgg.WidgetSlot{
		Entrant: &entityStartgg.WidgetEntrant{
			Id: 77,
			Participants: []entityStartgg.WidgetParticipant{
				{GamerTag: "Player"},
			},
		},
		Seed: originSeed(5, "Bracket", "5", 16),
	}

	got := generateSlot([]entityStartgg.WidgetSlot{slot}, 0, 999)
	if got.PreviousBracket == nil {
		t.Fatal("PreviousBracket is nil")
	}
	if got.PreviousBracket.PhaseGroupID != 5 {
		t.Fatalf("PreviousBracket.PhaseGroupID = %d, want 5", got.PreviousBracket.PhaseGroupID)
	}
	if got.PreviousBracket.Label != "Bracket 5" {
		t.Fatalf("PreviousBracket.Label = %q, want %q", got.PreviousBracket.Label, "Bracket 5")
	}

	got = generateSlot([]entityStartgg.WidgetSlot{slot}, 0, 5)
	if got.PreviousBracket != nil {
		t.Fatalf("PreviousBracket = %+v, want nil for current phase group", got.PreviousBracket)
	}
}
