package teams_test

import (
	"testing"

	"github.com/dreamervulpi/tourney-helper/internal/db/repo/tests/testutil"
)

func TestTeams_ResetRating(t *testing.T) {
	repository, db, ctx := testutil.NewTeamsRepo(t)

	testutil.InsertTeam(t, db, testutil.TeamFixture{
		Name:   "First",
		Rating: 100,
	})
	testutil.InsertTeam(t, db, testutil.TeamFixture{
		Name:   "Second",
		Rating: 500,
	})

	err := repository.ResetRating(ctx)
	testutil.RequireNoError(t, err)

	list, err := repository.GetList(ctx)
	testutil.RequireNoError(t, err)
	testutil.RequireEqual(t, 2, len(list))
	for _, team := range list {
		testutil.RequireEqual(t, 0, team.Rating)
	}
}
