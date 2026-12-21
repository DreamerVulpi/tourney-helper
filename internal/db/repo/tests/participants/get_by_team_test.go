package participants_test

import (
	"testing"

	"github.com/dreamervulpi/tourney-helper/internal/db/repo/tests/testutil"
)

func TestParticipants_GetByTeamID(t *testing.T) {
	repo, db, ctx := testutil.NewParticipantsRepo(t)

	teamID := testutil.InsertTeam(t, db, testutil.TeamFixture{
		Name:   "Team Alpha",
		Tag:    "TA",
		Rating: 1000,
	})

	participantID := testutil.InsertParticipant(t, db, testutil.ParticipantFixture{
		Nickname: "TeamPlayer",
		Region:   "EU",
		Locale:   "en",
	})

	testutil.InsertParticipantStats(t, db, testutil.ParticipantStatsFixture{
		ParticipantID: participantID,
		GameName:      "Tekken 8",
		GameID:        "TeamPlayer#1",
		Rating:        2100,
		TeamID:        &teamID,
	})

	list, err := repo.GetByTeamID(ctx, teamID)
	testutil.RequireNoError(t, err)
	testutil.RequireEqual(t, 1, len(list))
	testutil.RequireEqual(t, participantID, list[0].Id)
	testutil.RequireEqual(t, "TeamPlayer", list[0].GameNickname)
	testutil.RequireEqual(t, "Tekken 8", list[0].GameName)
	testutil.RequireEqual(t, 2100, list[0].Rating)
	if list[0].TeamID == nil || *list[0].TeamID != teamID {
		t.Fatalf("team id = %v, want %d", list[0].TeamID, teamID)
	}
}
