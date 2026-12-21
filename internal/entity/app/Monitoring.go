package app

import "time"

// MonitoringRecord is the UI-facing monitoring history row. It uses camelCase
// JSON keys to match the frontend.
type MonitoringRecord struct {
	Id               int       `json:"id"`
	SessionStartedAt time.Time `json:"sessionStartedAt"`
	SessionStoppedAt time.Time `json:"sessionStoppedAt"`
	ChannelRef       string    `json:"channelRef"`
	ChannelLabel     string    `json:"channelLabel"`
	Platform         string    `json:"platform"`
	Slot             int       `json:"slot"`
	Status           string    `json:"status"`
	LastError        string    `json:"lastError"`
	LimitPerMinute   int64     `json:"limitPerMinute"`
	LimitPerSecond   int64     `json:"limitPerSecond"`
	Sent             int64     `json:"sent"`
	Total            int64     `json:"total"`
	SuccessRate      float64   `json:"successRate"`
	AverageTimeMs    int64     `json:"averageTimeMs"`
	EtaMs            int64     `json:"etaMs"`
	CreatedAt        time.Time `json:"createdAt"`
}

type MonitoringListResponse struct {
	List []MonitoringRecord `json:"list"`
}
