package sender

import (
	"context"
	"fmt"
	"time"

	entityMetrics "github.com/dreamervulpi/tourney-helper/internal/entity/metrics"
	entityPlatformRules "github.com/dreamervulpi/tourney-helper/internal/entity/platformRules"
)

func (ns *NotificationSystem) GetMessengerMetrics() entityMetrics.Snapshot {
	total := ns.TotalMessages.Load()
	sent := ns.MessagesSentCurrentCycle.Load()
	remaining := total - sent
	if remaining < 0 {
		remaining = 0
	}

	if ns.MetricsDeliveryMethod == nil {
		return entityMetrics.Snapshot{}
	}

	snapshot := ns.MetricsDeliveryMethod.Snapshot()
	eta := ns.estimateRemaining(remaining)
	snapshot.EstimateRemainingMs = eta.Milliseconds()
	if eta > 0 {
		ns.lastEtaMs.Store(eta.Milliseconds())
	}
	return snapshot
}

func (ns *NotificationSystem) LastEtaMs() int64 {
	return ns.lastEtaMs.Load()
}

func (ns *NotificationSystem) recordEta() {
	total := ns.TotalMessages.Load()
	sent := ns.MessagesSentCurrentCycle.Load()
	remaining := total - sent
	if remaining <= 0 {
		return
	}

	eta := ns.estimateRemaining(remaining)
	if eta > 0 {
		ns.lastEtaMs.Store(eta.Milliseconds())
	}
}

func (ns *NotificationSystem) GetTournamentPlatformMetrics() entityMetrics.Snapshot {
	if ns.MetricsTournamentPlatform == nil {
		return entityMetrics.Snapshot{}
	}
	return ns.MetricsTournamentPlatform.Snapshot()
}

func (ns *NotificationSystem) GetMessengerLimits() entityPlatformRules.Limits {
	if ns.LimiterDeliveryMethod == nil {
		return entityPlatformRules.Limits{}
	}
	return ns.LimiterDeliveryMethod.Limits()
}

func (ns *NotificationSystem) GetMessengerMessageLimit() int64 {
	if ns.LimiterDeliveryMethod == nil {
		return 0
	}

	if ns.DeliveryMethod == nil {
		return 0
	}

	limits := ns.LimiterDeliveryMethod.Limits()

	if ns.DeliveryMethod.IsLogChannelEnabled() {
		return limits.MessagesPerMinute / 2
	}
	return limits.MessagesPerMinute
}

func (ns *NotificationSystem) GetTournamentPlatformLimits() entityPlatformRules.Limits {
	if ns.LimiterTournamentPlatform == nil {
		return entityPlatformRules.Limits{}
	}
	return ns.LimiterTournamentPlatform.Limits()
}

func (ns *NotificationSystem) IsReady() bool {
	return ns.DeliveryMethod != nil
}

func (ns *NotificationSystem) effectiveParallelism() int {
	workers := ns.Parallelism
	if workers < 1 {
		workers = 1
	}
	if ns.DebugMode {
		workers = 1
	}
	return workers
}

func (ns *NotificationSystem) estimateRemaining(remaining int64) time.Duration {
	if remaining <= 0 {
		return 0
	}

	// In debug mode a single chat is used. Telegram's per-chat limit is much
	// lower than the global one, so the global estimate would be misleading.
	if ns.DebugMode && ns.PerChatInterval > 0 {
		return time.Duration(remaining) * ns.PerChatInterval
	}

	if ns.MetricsDeliveryMethod == nil {
		return 0
	}

	latencyEta := ns.MetricsDeliveryMethod.EstimateRemainingWithParallelism(remaining, ns.effectiveParallelism())

	var rateEta time.Duration
	if ns.LimiterDeliveryMethod != nil {
		limits := ns.LimiterDeliveryMethod.Limits()
		if limits.MessagesPerMinute > 0 {
			rateEta = time.Duration(remaining) * time.Minute / time.Duration(limits.MessagesPerMinute)
		}
		if limits.RequestPerSecond > 0 {
			secondEta := time.Duration(remaining) * time.Second / time.Duration(limits.RequestPerSecond)
			if secondEta > rateEta {
				rateEta = secondEta
			}
		}
	}

	if rateEta > latencyEta {
		return rateEta
	}
	return latencyEta
}

func (ns *NotificationSystem) getDebugDMChannel(ctx context.Context) (string, error) {
	start := time.Now()
	if ns.TestContact.ContactData != nil && *ns.TestContact.ContactData != "" {
		return *ns.TestContact.ContactData, nil
	}

	if ns.DeliveryMethod == nil {
		return "", fmt.Errorf("getDebugDMChannel | delivery method is not initialized")
	}

	channel, err := ns.DeliveryMethod.CreateDMChannel(ctx, ns.TestContact.MessengerID)
	if err != nil {
		return "", err
	}

	ns.TestContact.ContactData = channel
	if ns.MetricsDeliveryMethod != nil {
		ns.MetricsDeliveryMethod.RecordAPIRequest(err, time.Since(start))
	}
	return *channel, nil
}
