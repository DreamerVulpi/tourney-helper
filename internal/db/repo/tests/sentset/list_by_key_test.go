package sentset_test

import (
	"testing"

	"github.com/dreamervulpi/tourney-helper/internal/db/repo/tests/testutil"
)

func TestSentSet_GetListByKey(t *testing.T) {
	repository, db, ctx := testutil.NewSentSetRepo(t)

	fixtures := []testutil.SentSetFixture{
		{SetID: 1, TournamentPlatform: "startgg", DeliveryMethod: "discord", DeliveryRef: "discord:0", TournamentSlug: "cup", State: 1},
		{SetID: 2, TournamentPlatform: "startgg", DeliveryMethod: "discord", DeliveryRef: "discord:0", TournamentSlug: "cup", State: 1},
		{SetID: 3, TournamentPlatform: "startgg", DeliveryMethod: "discord", DeliveryRef: "discord:1", TournamentSlug: "cup", State: 1},
		{SetID: 4, TournamentPlatform: "challonge", DeliveryMethod: "discord", DeliveryRef: "discord:0", TournamentSlug: "cup", State: 1},
	}
	for _, fixture := range fixtures {
		testutil.InsertSentSet(t, db, fixture)
	}

	list, err := repository.GetListByKey(ctx, "startgg", "discord:0", []int64{1, 2, 3, 4})
	testutil.RequireNoError(t, err)
	testutil.RequireEqual(t, 2, len(list))

	ids := map[int64]bool{}
	for _, set := range list {
		ids[set.SetId] = true
	}
	testutil.RequireTrue(t, ids[1])
	testutil.RequireTrue(t, ids[2])
}

func TestSentSet_GetListByKey_Empty(t *testing.T) {
	repository, _, ctx := testutil.NewSentSetRepo(t)

	list, err := repository.GetListByKey(ctx, "startgg", "discord:0", nil)
	testutil.RequireNoError(t, err)
	testutil.RequireEqual(t, 0, len(list))
}
