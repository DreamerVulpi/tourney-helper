package application

import (
	"context"
	"time"

	entityApp "github.com/dreamervulpi/tourney-helper/internal/entity/app"
	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/sender"
)

func (a *App) GetMonitoring() (entityApp.MonitoringListResponse, error) {
	if a.Db == nil {
		return entityApp.MonitoringListResponse{}, nil
	}
	result, err := a.Db.Monitoring.GetMonitoring(a.ctx)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return entityApp.MonitoringListResponse{}, err
	}

	list := make([]entityApp.MonitoringRecord, 0, len(result.List))
	for _, item := range result.List {
		list = append(list, entityApp.MonitoringRecord{
			Id:               item.Id,
			SessionStartedAt: item.SessionStartedAt,
			SessionStoppedAt: item.SessionStoppedAt,
			ChannelRef:       item.ChannelRef,
			ChannelLabel:     item.ChannelLabel,
			Platform:         item.Platform,
			Slot:             item.Slot,
			Status:           item.Status,
			LastError:        item.LastError,
			LimitPerMinute:   item.LimitPerMinute,
			LimitPerSecond:   item.LimitPerSecond,
			Sent:             item.Sent,
			Total:            item.Total,
			SuccessRate:      item.SuccessRate,
			AverageTimeMs:    item.AverageTimeMs,
			EtaMs:            item.EtaMs,
			CreatedAt:        item.CreatedAt,
		})
	}

	return entityApp.MonitoringListResponse{List: list}, nil
}

func (a *App) saveMonitoringSnapshot(session *sender.MailingSession, stoppedAt time.Time) {
	if session == nil || a.Db == nil || a.Db.Monitoring.Repo == nil {
		return
	}

	snapshot := session.GetSnapshot()
	if len(snapshot.Channels) == 0 {
		return
	}

	items := make([]entityDB.Monitoring, 0, len(snapshot.Channels))
	hasData := false
	for _, channel := range snapshot.Channels {
		etaMs := channel.Metrics.EstimateRemainingMs
		if etaMs == 0 {
			etaMs = channel.LastEtaMs
		}

		if channel.Total > 0 ||
			channel.Sent > 0 ||
			channel.Metrics.Totals.MessagesAttempts > 0 ||
			channel.Metrics.Totals.RequestsAttempts > 0 {
			hasData = true
		}

		items = append(items, entityDB.Monitoring{
			SessionStartedAt: session.StartedAt,
			SessionStoppedAt: stoppedAt,
			ChannelRef:       channel.Ref,
			ChannelLabel:     channel.Label,
			Platform:         channel.Platform,
			Slot:             channel.Slot,
			Status:           channel.Status,
			LastError:        channel.LastError,
			LimitPerMinute:   channel.Limits.MessagesPerMinute,
			LimitPerSecond:   channel.Limits.RequestPerSecond,
			Sent:             channel.Sent,
			Total:            channel.Total,
			SuccessRate:      channel.Metrics.Totals.MessageSuccessRate,
			AverageTimeMs:    channel.Metrics.Totals.MessageDuration.AverageMs,
			EtaMs:            etaMs,
		})
	}

	if !hasData {
		return
	}

	if err := a.Db.Monitoring.AddMonitoring(context.Background(), items); err != nil {
		logger.Log(entityLogger.Error, "failed to save monitoring session: "+err.Error())
	}
}
