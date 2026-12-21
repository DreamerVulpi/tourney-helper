package repo

import (
	"context"
	"fmt"

	entity "github.com/dreamervulpi/tourney-helper/internal/entity/db"
)

type Monitoring struct {
	Conn entity.SQLHandler
}

func (m *Monitoring) AddBatch(ctx context.Context, items []entity.Monitoring) error {
	const sql = `
		INSERT INTO monitoring (
			session_started_at,
			session_stopped_at,
			channel_ref,
			channel_label,
			platform,
			slot,
			status,
			last_error,
			limit_per_minute,
			limit_per_second,
			sent,
			total,
			success_rate,
			average_time_ms,
			eta_ms
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`

	for _, item := range items {
		_, err := m.Conn.ExecContext(
			ctx,
			sql,
			item.SessionStartedAt,
			item.SessionStoppedAt,
			item.ChannelRef,
			item.ChannelLabel,
			item.Platform,
			item.Slot,
			item.Status,
			item.LastError,
			item.LimitPerMinute,
			item.LimitPerSecond,
			item.Sent,
			item.Total,
			item.SuccessRate,
			item.AverageTimeMs,
			item.EtaMs,
		)
		if err != nil {
			return fmt.Errorf("unable to save monitoring for channel (%v), %w", item.ChannelLabel, err)
		}
	}

	return nil
}

func (m *Monitoring) GetList(ctx context.Context) ([]entity.Monitoring, error) {
	const sql = `
		SELECT
			id,
			session_started_at,
			session_stopped_at,
			channel_ref,
			channel_label,
			platform,
			slot,
			status,
			last_error,
			limit_per_minute,
			limit_per_second,
			sent,
			total,
			success_rate,
			average_time_ms,
			eta_ms,
			created_at
		FROM monitoring
		ORDER BY session_stopped_at DESC, id DESC`

	rows, err := m.Conn.QueryContext(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	var list []entity.Monitoring
	for rows.Next() {
		var item entity.Monitoring
		err := rows.Scan(
			&item.Id,
			&item.SessionStartedAt,
			&item.SessionStoppedAt,
			&item.ChannelRef,
			&item.ChannelLabel,
			&item.Platform,
			&item.Slot,
			&item.Status,
			&item.LastError,
			&item.LimitPerMinute,
			&item.LimitPerSecond,
			&item.Sent,
			&item.Total,
			&item.SuccessRate,
			&item.AverageTimeMs,
			&item.EtaMs,
			&item.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
		list = append(list, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}
	return list, nil
}
