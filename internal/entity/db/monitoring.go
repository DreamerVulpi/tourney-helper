package db

import (
	"context"
	"time"
)

type MonitoringRepo interface {
	AddBatch(ctx context.Context, items []Monitoring) error
	GetList(ctx context.Context) ([]Monitoring, error)
}

type Monitoring struct {
	Id               int       `json:"id"`
	SessionStartedAt time.Time `json:"session_started_at"`
	SessionStoppedAt time.Time `json:"session_stopped_at"`
	ChannelRef       string    `json:"channel_ref"`
	ChannelLabel     string    `json:"channel_label"`
	Platform         string    `json:"platform"`
	Slot             int       `json:"slot"`
	Status           string    `json:"status"`
	LastError        string    `json:"last_error"`
	LimitPerMinute   int64     `json:"limit_per_minute"`
	LimitPerSecond   int64     `json:"limit_per_second"`
	Sent             int64     `json:"sent"`
	Total            int64     `json:"total"`
	SuccessRate      float64   `json:"success_rate"`
	AverageTimeMs    int64     `json:"average_time_ms"`
	EtaMs            int64     `json:"eta_ms"`
	CreatedAt        time.Time `json:"created_at"`
}

type MonitoringGetListResponse struct {
	List []Monitoring `json:"list"`
}
