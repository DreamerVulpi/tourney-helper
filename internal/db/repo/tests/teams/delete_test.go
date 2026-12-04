package teams_test

import (
	"testing"

	"github.com/dreamervulpi/tourney-helper/internal/db/repo/tests/testutil"
)

func TestTeams_Delete(t *testing.T) {
	repository, db, ctx := testutil.NewTeamsRepo(t)

	id := testutil.InsertTeam(t, db, testutil.TeamFixture{
		Name: "Team to delete",
	})

	err := repository.Delete(ctx, id)
	testutil.RequireNoError(t, err)

	_, err = repository.GetById(ctx, id)
	testutil.RequireError(t, err)
}

func TestTeams_Delete_NotFound(t *testing.T) {
	repository, _, ctx := testutil.NewTeamsRepo(t)

	err := repository.Delete(ctx, 999)
	testutil.RequireError(t, err)
}
