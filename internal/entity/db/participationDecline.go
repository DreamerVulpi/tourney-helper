package db

import (
	"context"
	"time"
)

type DeclineActor struct {
	Platform   string `json:"platform"`
	PlatformID string `json:"platformId"`
	Nickname   string `json:"nickname"`
}

type ParticipationDeclineRepo interface {
	Upsert(ctx context.Context, request ParticipationDeclineAddRequest) (ParticipationDecline, error)
	GetByTournament(ctx context.Context, tournamentPlatform, tournamentSlug string) ([]ParticipationDecline, error)
	GetByParticipant(ctx context.Context, participantId int, tournamentPlatform, tournamentSlug string) (ParticipationDecline, error)
	GetAll(ctx context.Context) ([]ParticipationDecline, error)
	DeleteBySetKey(ctx context.Context, setId int64, tournamentPlatform, deliveryRef string) (int64, error)
	WithTx(tx SQLHandler) ParticipationDeclineRepo
}

type ParticipationDecline struct {
	Id                  int       `json:"id"`
	ParticipantId       int       `json:"participantId"`
	ParticipantNickname string    `json:"participantNickname"`
	TournamentPlatform  string    `json:"tournamentPlatform"`
	TournamentSlug      string    `json:"tournamentSlug"`
	SetId               int64     `json:"setId"`
	Side                int       `json:"side"`
	DeliveryMethod      string    `json:"deliveryMethod"`
	DeliveryRef         string    `json:"deliveryRef"`
	SetState            *int      `json:"setState"`
	DeclinerPlatform    string    `json:"declinerPlatform"`
	DeclinerPlatformID  string    `json:"declinerPlatformId"`
	DeclinerNickname    string    `json:"declinerNickname"`
	ReceivedAt          time.Time `json:"receivedAt"`
	CreatedAt           time.Time `json:"createdAt"`
}

type ParticipationDeclineAddRequest struct {
	ParticipantId       int    `json:"participantId"`
	ParticipantNickname string `json:"participantNickname"`
	TournamentPlatform  string `json:"tournamentPlatform"`
	TournamentSlug      string `json:"tournamentSlug"`
	SetId               int64  `json:"setId"`
	Side                int    `json:"side"`
	DeliveryMethod      string `json:"deliveryMethod"`
	DeliveryRef         string `json:"deliveryRef"`
	SetState            *int   `json:"setState"`
	DeclinerPlatform    string `json:"declinerPlatform"`
	DeclinerPlatformID  string `json:"declinerPlatformId"`
	DeclinerNickname    string `json:"declinerNickname"`
}
