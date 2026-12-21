package sentset_test

import (
	"testing"

	"github.com/dreamervulpi/tourney-helper/internal/db/repo/tests/testutil"
	entity "github.com/dreamervulpi/tourney-helper/internal/entity/db"
)

func TestSentSet_Edit(t *testing.T) {
	repository, db, ctx := testutil.NewSentSetRepo(t)

	testutil.InsertSentSet(
		t,
		db,
		testutil.SentSetFixture{
			SetID:              300,
			TournamentPlatform: "startgg",
			DeliveryMethod:     "discord",
			DeliveryRef:        "discord:0",
			TournamentSlug:     "old",
			State:              1,
		},
	)

	state := entity.SetState(3)

	err := repository.Edit(
		ctx,
		300,
		"challonge",
		"telegram",
		"discord:0",
		"new",
		&state,
		nil,
		nil,
	)

	testutil.RequireNoError(t, err)

	set, err := repository.Get(ctx, 300, "challonge", "discord:0")

	testutil.RequireNoError(t, err)

	testutil.RequireEqual(
		t,
		"challonge",
		set.TournamentPlatform,
	)

	testutil.RequireEqual(
		t,
		"telegram",
		set.DeliveryMethod,
	)

	testutil.RequireNotNil(
		t,
		set.State,
	)

	testutil.RequireEqual(
		t,
		entity.SetState(3),
		*set.State,
	)
}
