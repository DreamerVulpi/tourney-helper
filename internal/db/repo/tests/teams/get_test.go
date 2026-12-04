package teams_test

import (
	"testing"

	"github.com/dreamervulpi/tourney-helper/internal/db/repo/tests/testutil"
)

func TestTeams_GetById(t *testing.T) {
	repository, db, ctx := testutil.NewTeamsRepo(t)

	id := testutil.InsertTeam(t, db, testutil.TeamFixture{
		Name:     "Team Spirit",
		PathLogo: "spirit.png",
		Rating:   1200,
		Temp:     false,
	})

	team, err := repository.GetById(ctx, id)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, id, team.Id)
	testutil.RequireEqual(t, "Team Spirit", team.Name)
	testutil.RequireEqual(t, "spirit.png", team.PathLogo)
	testutil.RequireEqual(t, 1200, team.Rating)
	testutil.RequireEqual(t, false, team.Temp)
}

func TestTeams_GetById_NotFound(t *testing.T) {
	repository, _, ctx := testutil.NewTeamsRepo(t)

	_, err := repository.GetById(ctx, 999)
	testutil.RequireError(t, err)
}

func TestTeams_GetByName_NotFound(t *testing.T) {
	repository, _, ctx := testutil.NewTeamsRepo(t)

	_, err := repository.GetByName(ctx, "Missing Team")
	testutil.RequireError(t, err)
}

func TestTeams_GetList(t *testing.T) {
	repository, db, ctx := testutil.NewTeamsRepo(t)

	testutil.InsertTeam(t, db, testutil.TeamFixture{
		Name:   "Low",
		Rating: 100,
	})
	testutil.InsertTeam(t, db, testutil.TeamFixture{
		Name:   "High",
		Rating: 900,
	})
	testutil.InsertTeam(t, db, testutil.TeamFixture{
		Name:   "Middle",
		Rating: 500,
	})

	list, err := repository.GetList(ctx)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, 3, len(list))
	testutil.RequireEqual(t, "High", list[0].Name)
	testutil.RequireEqual(t, "Middle", list[1].Name)
	testutil.RequireEqual(t, "Low", list[2].Name)
}
