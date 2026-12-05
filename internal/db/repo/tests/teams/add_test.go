package teams_test

import (
	"testing"

	"github.com/dreamervulpi/tourney-helper/internal/db/repo/tests/testutil"
)

func TestTeams_Add(t *testing.T) {
	repository, _, ctx := testutil.NewTeamsRepo(t)

	id, err := repository.Add(
		ctx,
		"Team Liquid",
		"TL",
		"logos/team-liquid.png",
		1500,
		0,
	)

	testutil.RequireNoError(t, err)
	testutil.RequireTrue(t, id > 0)

	team, err := repository.GetByName(ctx, "Team Liquid")
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, "Team Liquid", team.Name)
	testutil.RequireEqual(t, "TL", team.Tag)
	testutil.RequireEqual(t, "logos/team-liquid.png", team.PathLogo)
	testutil.RequireEqual(t, 1500, team.Rating)
	testutil.RequireEqual(t, 0, int(team.Temp))
}

func TestTeams_Add_Temp(t *testing.T) {
	repository, _, ctx := testutil.NewTeamsRepo(t)

	id, err := repository.Add(
		ctx,
		"Temporary Team",
		"TMP",
		"",
		0,
		1,
	)

	testutil.RequireNoError(t, err)
	testutil.RequireTrue(t, id > 0)

	team, err := repository.GetById(ctx, id)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, 1, int(team.Temp))
}

func TestTeams_Add_UpdateExisting(t *testing.T) {
	repository, _, ctx := testutil.NewTeamsRepo(t)

	_, err := repository.Add(
		ctx,
		"Team Liquid",
		"OLD",
		"old-logo.png",
		1000,
		0,
	)
	testutil.RequireNoError(t, err)

	_, err = repository.Add(
		ctx,
		"Team Liquid",
		"NEW",
		"new-logo.png",
		2000,
		1,
	)
	testutil.RequireNoError(t, err)

	team, err := repository.GetByName(ctx, "Team Liquid")
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, "new-logo.png", team.PathLogo)
	testutil.RequireEqual(t, "NEW", team.Tag)
	testutil.RequireEqual(t, 2000, team.Rating)
	testutil.RequireEqual(t, 1, int(team.Temp))

	list, err := repository.GetList(ctx)
	testutil.RequireNoError(t, err)
	testutil.RequireEqual(t, 1, len(list))
}

func TestTeams_Add_Sponsor(t *testing.T) {
	repository, _, ctx := testutil.NewTeamsRepo(t)

	id, err := repository.Add(
		ctx,
		"Sponsor Team",
		"SP",
		"sponsor.png",
		0,
		2,
	)

	testutil.RequireNoError(t, err)
	testutil.RequireTrue(t, id > 0)

	team, err := repository.GetById(ctx, id)
	testutil.RequireNoError(t, err)
	testutil.RequireEqual(t, 2, int(team.Temp))
}
