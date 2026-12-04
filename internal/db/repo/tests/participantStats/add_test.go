package participant_stats_test

import (
	"testing"

	"github.com/dreamervulpi/tourney-helper/internal/db/repo/tests/testutil"
)

func TestParticipantStats_Add(t *testing.T) {
	repository, db, ctx := testutil.NewParticipantStatsRepo(t)

	participantID := testutil.InsertParticipant(
		t,
		db,
		testutil.ParticipantFixture{
			Nickname: "Kazuya",
			Region:   "JP",
			Locale:   "ja",
		},
	)

	id, err := repository.Add(
		ctx,
		participantID,
		"Tekken 8",
		"kazuya123",
		1500,
		nil,
	)

	testutil.RequireNoError(t, err)
	testutil.RequireTrue(t, id > 0)

	stats, err := repository.GetByGame(
		ctx,
		participantID,
		"Tekken 8",
	)

	testutil.RequireNoError(t, err)

	testutil.RequireEqual(
		t,
		"kazuya123",
		stats.GameId,
	)

	testutil.RequireEqual(
		t,
		1500,
		stats.Rating,
	)
}

func TestParticipantStats_Add_UpdateExisting(t *testing.T) {
	repository, db, ctx := testutil.NewParticipantStatsRepo(t)

	participantID := testutil.InsertParticipant(
		t,
		db,
		testutil.ParticipantFixture{
			Nickname: "Jin",
		},
	)

	_, err := repository.Add(
		ctx,
		participantID,
		"Tekken 8",
		"old_id",
		1000,
		nil,
	)

	testutil.RequireNoError(t, err)

	_, err = repository.Add(
		ctx,
		participantID,
		"Tekken 8",
		"new_id",
		2000,
		nil,
	)

	testutil.RequireNoError(t, err)

	stat, err := repository.GetByGame(
		ctx,
		participantID,
		"Tekken 8",
	)

	testutil.RequireNoError(t, err)

	testutil.RequireEqual(
		t,
		"new_id",
		stat.GameId,
	)

	testutil.RequireEqual(
		t,
		2000,
		stat.Rating,
	)
}

func TestParticipantStats_Add_NilTeam(t *testing.T) {
	repository, db, ctx := testutil.NewParticipantStatsRepo(t)

	participantID := testutil.InsertParticipant(t, db, testutil.ParticipantFixture{
		Nickname: "Kazuya",
	})

	_, err := repository.Add(
		ctx,
		participantID,
		"Tekken 8",
		"kaz123",
		1500,
		nil,
	)
	testutil.RequireNoError(t, err)

	stat, err := repository.GetByGame(ctx, participantID, "Tekken 8")
	testutil.RequireNoError(t, err)
	testutil.RequireTrue(t, stat.TeamId == nil)
}

func TestParticipantStats_Add_ZeroTeamIsNil(t *testing.T) {
	repository, db, ctx := testutil.NewParticipantStatsRepo(t)

	participantID := testutil.InsertParticipant(t, db, testutil.ParticipantFixture{
		Nickname: "Kazuya",
	})
	zero := 0

	_, err := repository.Add(
		ctx,
		participantID,
		"Tekken 8",
		"kaz123",
		1500,
		&zero,
	)
	testutil.RequireNoError(t, err)

	stat, err := repository.GetByGame(ctx, participantID, "Tekken 8")
	testutil.RequireNoError(t, err)
	testutil.RequireTrue(t, stat.TeamId == nil)
}

func TestParticipantStats_Add_SetsTeam(t *testing.T) {
	repository, db, ctx := testutil.NewParticipantStatsRepo(t)

	participantID := testutil.InsertParticipant(t, db, testutil.ParticipantFixture{
		Nickname: "Kazuya",
	})
	teamID := testutil.InsertTeam(t, db, testutil.TeamFixture{
		Name: "Team Liquid",
	})

	_, err := repository.Add(
		ctx,
		participantID,
		"Tekken 8",
		"kaz123",
		1500,
		&teamID,
	)
	testutil.RequireNoError(t, err)

	stat, err := repository.GetByGame(ctx, participantID, "Tekken 8")
	testutil.RequireNoError(t, err)
	testutil.RequireTrue(t, stat.TeamId != nil)
	testutil.RequireEqual(t, teamID, *stat.TeamId)
}

func TestParticipantStats_Add_PreservesExistingTeam(t *testing.T) {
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
		GameID:        "old-id",
		Rating:        1000,
		TeamID:        &teamID,
	})

	_, err := repository.Add(
		ctx,
		participantID,
		"Tekken 8",
		"new-id",
		2000,
		nil,
	)
	testutil.RequireNoError(t, err)

	stat, err := repository.GetByGame(ctx, participantID, "Tekken 8")
	testutil.RequireNoError(t, err)
	testutil.RequireTrue(t, stat.TeamId != nil)
	testutil.RequireEqual(t, teamID, *stat.TeamId)
	testutil.RequireEqual(t, "new-id", stat.GameId)
	testutil.RequireEqual(t, 2000, stat.Rating)
}
