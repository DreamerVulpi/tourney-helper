package participant_stats_test

import (
	"testing"

	"github.com/dreamervulpi/tourney-helper/internal/db/repo/tests/testutil"
)

func TestParticipantStats_ClearTeam(t *testing.T) {
	repository, db, ctx := testutil.NewParticipantStatsRepo(t)

	participantID := testutil.InsertParticipant(t, db, testutil.ParticipantFixture{
		Nickname: "Kazuya",
	})
	teamID := testutil.InsertTeam(t, db, testutil.TeamFixture{
		Name: "Team Liquid",
	})

	testutil.InsertParticipantStats(t, db, testutil.ParticipantStatsFixture{
		ParticipantID: participantID,
		GameName:      "Tekken 8",
		GameID:        "kaz123",
		Rating:        1000,
		TeamID:        &teamID,
	})

	err := repository.ClearTeam(ctx, participantID, "tekken 8")
	testutil.RequireNoError(t, err)

	stat, err := repository.GetByGame(ctx, participantID, "Tekken 8")
	testutil.RequireNoError(t, err)
	testutil.RequireTrue(t, stat.TeamId == nil)
	testutil.RequireEqual(t, "kaz123", stat.GameId)
	testutil.RequireEqual(t, 1000, stat.Rating)
}

func TestParticipantStats_ClearTeam_NotFound(t *testing.T) {
	repository, db, ctx := testutil.NewParticipantStatsRepo(t)

	participantID := testutil.InsertParticipant(t, db, testutil.ParticipantFixture{
		Nickname: "Jin",
	})

	err := repository.ClearTeam(ctx, participantID, "Tekken 8")
	testutil.RequireError(t, err)
}

func TestParticipantStats_ClearTeamForParticipant(t *testing.T) {
	repository, db, ctx := testutil.NewParticipantStatsRepo(t)

	participantID := testutil.InsertParticipant(t, db, testutil.ParticipantFixture{
		Nickname: "Kazuya",
	})
	otherParticipantID := testutil.InsertParticipant(t, db, testutil.ParticipantFixture{
		Nickname: "Jin",
	})
	teamID := testutil.InsertTeam(t, db, testutil.TeamFixture{
		Name: "Team Liquid",
	})
	otherTeamID := testutil.InsertTeam(t, db, testutil.TeamFixture{
		Name: "Team Spirit",
	})

	testutil.InsertParticipantStats(t, db, testutil.ParticipantStatsFixture{
		ParticipantID: participantID,
		GameName:      "Tekken 8",
		GameID:        "kaz123",
		Rating:        1000,
		TeamID:        &teamID,
	})
	testutil.InsertParticipantStats(t, db, testutil.ParticipantStatsFixture{
		ParticipantID: participantID,
		GameName:      "Street Fighter 6",
		GameID:        "kaz456",
		Rating:        1200,
		TeamID:        &teamID,
	})
	testutil.InsertParticipantStats(t, db, testutil.ParticipantStatsFixture{
		ParticipantID: otherParticipantID,
		GameName:      "Tekken 8",
		GameID:        "jin123",
		Rating:        1100,
		TeamID:        &otherTeamID,
	})

	err := repository.ClearTeamForParticipant(ctx, participantID)
	testutil.RequireNoError(t, err)

	stats, err := repository.GetById(ctx, participantID)
	testutil.RequireNoError(t, err)
	testutil.RequireEqual(t, 2, len(stats))
	for _, stat := range stats {
		testutil.RequireTrue(t, stat.TeamId == nil)
	}

	otherStats, err := repository.GetById(ctx, otherParticipantID)
	testutil.RequireNoError(t, err)
	testutil.RequireEqual(t, 1, len(otherStats))
	testutil.RequireTrue(t, otherStats[0].TeamId != nil)
	testutil.RequireEqual(t, otherTeamID, *otherStats[0].TeamId)

	err = repository.ClearTeamForParticipant(ctx, participantID)
	testutil.RequireNoError(t, err)
}
