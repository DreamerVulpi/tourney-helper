package sender

import (
	"context"
	"strings"
	"time"
)

type ParticipantContact struct {
	Platform    string  `json:"platform"`
	Login       string  `json:"login"`
	PlatformID  string  `json:"platformId"`
	ContactData *string `json:"contactData"`
}

type Participant struct {
	Id                      int                  `json:"id"`
	MessengerID             string               `json:"messengerId"`
	MessengerLogin          string               `json:"messengerLogin"`
	MessengerName           string               `json:"messengerName"`
	Email                   string               `json:"email"`
	Phone                   string               `json:"phone"`
	TournamentPlatformName  string               `json:"tournamentPlatformName"`
	TournamentPlatformLogin string               `json:"tournamentPlatformLogin"`
	TournamentPlatformID    string               `json:"tournamentPlatformId"`
	GameName                string               `json:"gameName"`
	PreviousGameName        string               `json:"previousGameName"`
	GameNickname            string               `json:"gameNickname"`
	ContactData             *string              `json:"contactData"`
	GameID                  string               `json:"gameId"`
	TeamID                  *int                 `json:"teamId"`
	TeamTag                 string               `json:"teamTag"`
	Contacts                []ParticipantContact `json:"contacts"`
	SyncContacts            bool                 `json:"syncContacts"`
	Region                  string               `json:"region"`
	Locale                  string               `json:"locale"`
	Rating                  int                  `json:"rating"`
	IsFound                 bool                 `json:"isFound"`
	IsBanned                string               `json:"isBanned"`
	UpdatedAt               time.Time            `json:"updatedAt"`
	TypeBan                 string               `json:"typeBan"`
	Reason                  string               `json:"reason"`
	BannedAt                *time.Time           `json:"bannedAt"`
	ExpiresAt               *time.Time           `json:"expiresAt"`
}

type SetData struct {
	TournamentName string
	SetID          int64
	StreamName     string
	StreamSourse   string
	RoundNum       int
	PhaseGroupId   int64
	ContactPlayer1 Participant
	ContactPlayer2 Participant
	FullInviteLink string
	DeclineToken   string
	IsFinals       bool
	IsTest         bool
	State          int
}

type NotificationSender interface {
	FindContactOfParticipant(ctx context.Context, participant Participant) (Participant, error)
	SendMessage(ctx context.Context, targetID string, dmChannelID *string, data SetData) (string, error)
	GetPlatformMessengerName() string
	CreateDMChannel(ctx context.Context, platformID string) (*string, error)
	IsLogChannelEnabled() bool
	GetParticipantLocale(ctx context.Context, messengerID string) (string, error)
}

type NotificationData interface {
	GetSetsData(ctx context.Context, slug string) ([]SetData, error)
	GetPlatformTournamentName() string
	GetTournamentSlug() (string, error)
}

// TournamentNamer is an optional capability of a NotificationData adapter.
type TournamentNamer interface {
	GetTournamentName(ctx context.Context, slug string) (string, error)
}

func IsNoGame(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "-", "n/d":
		return true
	default:
		return false
	}
}
