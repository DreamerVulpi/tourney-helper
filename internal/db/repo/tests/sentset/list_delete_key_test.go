package sentset_test

import (
	"testing"

	"github.com/dreamervulpi/tourney-helper/internal/db/repo/tests/testutil"
)

func TestSentSet_GetList(t *testing.T) {
	repository, db, ctx := testutil.NewSentSetRepo(t)

	testutil.InsertSentSet(t, db, testutil.SentSetFixture{
		SetID:              100,
		TournamentPlatform: "startgg",
		DeliveryMethod:     "discord",
		DeliveryRef:        "discord:0",
		TournamentSlug:     "first",
		State:              2,
	})
	testutil.InsertSentSet(t, db, testutil.SentSetFixture{
		SetID:              200,
		TournamentPlatform: "challonge",
		DeliveryMethod:     "discord",
		DeliveryRef:        "discord:0",
		TournamentSlug:     "second",
		State:              3,
	})

	list, err := repository.GetList(ctx)
	testutil.RequireNoError(t, err)
	testutil.RequireEqual(t, 2, len(list))
	testutil.RequireEqual(t, int64(200), list[0].SetId)
	testutil.RequireEqual(t, int64(100), list[1].SetId)
	testutil.RequireTrue(t, list[0].State != nil)
	testutil.RequireEqual(t, 3, int(*list[0].State))
}

func TestSentSet_DeleteByKey(t *testing.T) {
	repository, db, ctx := testutil.NewSentSetRepo(t)

	testutil.InsertSentSet(t, db, testutil.SentSetFixture{
		SetID:              100,
		TournamentPlatform: "startgg",
		DeliveryMethod:     "discord",
		DeliveryRef:        "discord:0",
		TournamentSlug:     "first",
		State:              1,
	})
	testutil.InsertSentSet(t, db, testutil.SentSetFixture{
		SetID:              100,
		TournamentPlatform: "challonge",
		DeliveryMethod:     "discord",
		DeliveryRef:        "discord:0",
		TournamentSlug:     "second",
		State:              1,
	})

	err := repository.DeleteByKey(ctx, 100, "startgg", "discord:0")
	testutil.RequireNoError(t, err)

	list, err := repository.GetList(ctx)
	testutil.RequireNoError(t, err)
	testutil.RequireEqual(t, 1, len(list))
	testutil.RequireEqual(t, "challonge", list[0].TournamentPlatform)
}

func TestSentSet_DeleteByKey_NotFound(t *testing.T) {
	repository, _, ctx := testutil.NewSentSetRepo(t)

	err := repository.DeleteByKey(ctx, 999, "startgg", "discord:0")
	testutil.RequireError(t, err)
}
