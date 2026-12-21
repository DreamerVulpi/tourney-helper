package metrics

import (
	"sync"
	"sync/atomic"
	"time"

	entityPlatformRules "github.com/dreamervulpi/tourney-helper/internal/entity/platformRules"
)

type Totals struct {
	RequestsAttempts atomic.Int64
	RequestSuccess   atomic.Int64
	RequestErrors    atomic.Int64

	MessagesAttempts atomic.Int64
	MessagesSuccess  atomic.Int64
	MessagesErrors   atomic.Int64

	RequestDuration Duration
	MessageDuration Duration
}

type Duration struct {
	Total atomic.Int64
	Count atomic.Int64
	Min   atomic.Int64
	Max   atomic.Int64
}

type Current struct {
	RequestAttemptsLastSecond atomic.Int64
	RequestAttemptsLastMinute atomic.Int64

	MessageAttemptsLastMinute atomic.Int64
	MessageSuccessLastMinute  atomic.Int64

	RequestSecondWindowStarted time.Time
	RequestMinuteWindowStarted time.Time
	MessageMinuteWindowStarted time.Time

	Mu sync.Mutex
}

type State struct {
	Mu          sync.RWMutex
	LastRequest time.Time
	LastMessage time.Time

	LastError error
}

type Snapshot struct {
	Totals              TotalsView
	Current             CurrentView
	State               StateView
	EstimateRemainingMs int64
}

type TotalsView struct {
	RequestsAttempts int64
	RequestSuccess   int64
	RequestErrors    int64

	MessagesAttempts int64
	MessagesSuccess  int64
	MessagesErrors   int64

	RequestDuration DurationView
	MessageDuration DurationView

	MessageSuccessRate float64
	RequestSuccessRate float64
}

type CurrentView struct {
	RequestAttemptsLastSecond int64
	RequestAttemptsLastMinute int64

	MessageAttemptsLastMinute int64
	MessageSuccessLastMinute  int64

	RequestWindowRemaining       time.Duration
	RequestMinuteWindowRemaining time.Duration
	MessageWindowRemaining       time.Duration
}

type StateView struct {
	LastRequest time.Time
	LastMessage time.Time
	LastError   string
}

type DurationView struct {
	AverageMs int64
	MinMs     int64
	MaxMs     int64
}

// ChannelSnapshot describes the state of a single delivery channel.
type ChannelSnapshot struct {
	Ref        string                     `json:"ref"`
	Platform   string                     `json:"platform"`
	Slot       int                        `json:"slot"`
	Label      string                     `json:"label"`
	Status     string                     `json:"status"`
	LastError  string                     `json:"lastError"`
	Limits     entityPlatformRules.Limits `json:"limits"`
	Metrics    Snapshot                   `json:"metrics"`
	Total      int64                      `json:"total"`
	Sent       int64                      `json:"sent"`
	LastEtaMs  int64                      `json:"lastEtaMs"`
	LogChannel bool                       `json:"logChannel"`
}

// DataSourceSnapshot describes the shared tournament platform data source.
type DataSourceSnapshot struct {
	Platform string                     `json:"platform"`
	Metrics  Snapshot                   `json:"metrics"`
	Limits   entityPlatformRules.Limits `json:"limits"`
}

// MailingSnapshot is the aggregated monitoring view for the whole session.
type DeclineSnapshot struct {
	SetID               int64     `json:"setId"`
	ParticipantNickname string    `json:"participantNickname"`
	TournamentPlatform  string    `json:"tournamentPlatform"`
	TournamentSlug      string    `json:"tournamentSlug"`
	DeliveryMethod      string    `json:"deliveryMethod"`
	DeliveryRef         string    `json:"deliveryRef"`
	Side                int       `json:"side"`
	DeclinerPlatform    string    `json:"declinerPlatform"`
	DeclinerPlatformID  string    `json:"declinerPlatformId"`
	DeclinerNickname    string    `json:"declinerNickname"`
	ReceivedAt          time.Time `json:"receivedAt"`
	IsDebug             bool      `json:"isDebug"`
}

type MailingSnapshot struct {
	StartedAt           time.Time          `json:"startedAt"`
	CycleIntervalMs     int64              `json:"cycleIntervalMs"`
	EstimateRemainingMs int64              `json:"estimateRemainingMs"`
	DataSource          DataSourceSnapshot `json:"dataSource"`
	Channels            []ChannelSnapshot  `json:"channels"`
	Declines            []DeclineSnapshot  `json:"declines"`
	DeclineCount        int                `json:"declineCount"`
	Totals              TotalsView         `json:"totals"`
	Ready               bool               `json:"ready"`
}
