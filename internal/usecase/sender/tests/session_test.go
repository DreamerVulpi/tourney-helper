package sender_test

import (
	"testing"
	"time"

	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/db"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/dbManager"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/metrics"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/rateLimiter"
	usecaseSender "github.com/dreamervulpi/tourney-helper/internal/usecase/sender"
)

func TestMailingSessionSnapshot_MultipleChannels(t *testing.T) {
	data := fakeNotificationData{name: "Startgg"}
	dbase := &dbManager.Database{
		SentSets: db.SentSet{Repo: &fakeSentSetRepo{sent: map[int64]entityDB.SentSet{}}},
	}

	newChannel := func(ref string, total, sent int64) *usecaseSender.NotificationSystem {
		collector := metrics.NewCollector()
		ns := &usecaseSender.NotificationSystem{
			Data:                  data,
			DeliveryRef:           ref,
			DeliveryMethod:        fakeNotificationSender{name: "Discord"},
			Db:                    dbase,
			MetricsDeliveryMethod: collector,
			LimiterDeliveryMethod: rateLimiter.NewDiscordLimiter(collector),
			ReminderInterval:      5 * time.Minute,
		}
		ns.TotalMessages.Store(total)
		ns.MessagesSentCurrentCycle.Store(sent)
		return ns
	}

	session := usecaseSender.NewMailingSession(
		data,
		nil,
		nil,
		[]*usecaseSender.NotificationSystem{
			newChannel("discord:0", 4, 2),
			newChannel("discord:1", 6, 6),
		},
		nil,
		dbase,
		false,
		5*time.Minute,
	)

	snapshot := session.GetSnapshot()

	if got := len(snapshot.Channels); got != 2 {
		t.Fatalf("expected 2 channels, got %d", got)
	}

	if snapshot.Channels[0].Ref != "discord:0" {
		t.Fatalf("unexpected first ref: %s", snapshot.Channels[0].Ref)
	}
	if snapshot.Channels[1].Ref != "discord:1" {
		t.Fatalf("unexpected second ref: %s", snapshot.Channels[1].Ref)
	}
	if snapshot.Channels[0].Total != 4 || snapshot.Channels[0].Sent != 2 {
		t.Fatalf("unexpected channel counters: total=%d sent=%d", snapshot.Channels[0].Total, snapshot.Channels[0].Sent)
	}
	if snapshot.Channels[1].Label != "discord #2" {
		t.Fatalf("unexpected label: %s", snapshot.Channels[1].Label)
	}
}
