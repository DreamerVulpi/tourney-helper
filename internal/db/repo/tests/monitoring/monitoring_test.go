package monitoring_test

import (
	"testing"
	"time"

	"github.com/dreamervulpi/tourney-helper/internal/db/repo/tests/testutil"
	entity "github.com/dreamervulpi/tourney-helper/internal/entity/db"
)

func TestMonitoring_AddBatchAndGetList(t *testing.T) {
	repository, _, ctx := testutil.NewMonitoringRepo(t)

	started := time.Now().Add(-time.Minute)
	stopped := time.Now()

	err := repository.AddBatch(ctx, []entity.Monitoring{
		{
			SessionStartedAt: started,
			SessionStoppedAt: stopped,
			ChannelRef:       "discord:0",
			ChannelLabel:     "discord #1",
			Platform:         "discord",
			Slot:             0,
			Status:           "running",
			LimitPerMinute:   100,
			LimitPerSecond:   10,
			Sent:             5,
			Total:            10,
			SuccessRate:      50,
			AverageTimeMs:    120,
			EtaMs:            1000,
		},
		{
			SessionStartedAt: started,
			SessionStoppedAt: stopped,
			ChannelRef:       "telegram:1",
			ChannelLabel:     "telegram #2",
			Platform:         "telegram",
			Slot:             1,
			Status:           "error",
			LastError:        "test error",
			LimitPerMinute:   60,
			LimitPerSecond:   5,
			Sent:             2,
			Total:            4,
			SuccessRate:      50,
			AverageTimeMs:    200,
			EtaMs:            0,
		},
	})
	testutil.RequireNoError(t, err)

	list, err := repository.GetList(ctx)
	testutil.RequireNoError(t, err)
	testutil.RequireEqual(t, 2, len(list))
	testutil.RequireEqual(t, "telegram:1", list[0].ChannelRef)
	testutil.RequireEqual(t, int64(5), list[1].Sent)
	testutil.RequireEqual(t, "test error", list[0].LastError)
}
