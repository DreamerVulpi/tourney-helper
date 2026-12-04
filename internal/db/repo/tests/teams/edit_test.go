package teams_test

import (
	"testing"

	"github.com/dreamervulpi/tourney-helper/internal/db/repo/tests/testutil"
)

func TestTeams_Edit(t *testing.T) {
	repository, db, ctx := testutil.NewTeamsRepo(t)

	id := testutil.InsertTeam(t, db, testutil.TeamFixture{
		Name:     "Old Team",
		Tag:      "OLD",
		PathLogo: "old.png",
		Rating:   100,
		Temp:     false,
	})

	err := repository.Edit(
		ctx,
		id,
		"New Team",
		"NEW",
		"new.png",
		900,
		true,
	)

	testutil.RequireNoError(t, err)

	team, err := repository.GetById(ctx, id)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, "New Team", team.Name)
	testutil.RequireEqual(t, "NEW", team.Tag)
	testutil.RequireEqual(t, "new.png", team.PathLogo)
	testutil.RequireEqual(t, 900, team.Rating)
	testutil.RequireEqual(t, true, team.Temp)
}

func TestTeams_Edit_NotFound(t *testing.T) {
	repository, _, ctx := testutil.NewTeamsRepo(t)

	err := repository.Edit(
		ctx,
		999,
		"Missing Team",
		"MISSING",
		"",
		0,
		false,
	)

	testutil.RequireError(t, err)
}
