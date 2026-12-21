package db

import (
	"context"
	"time"
)

type DebugParticipationDeclineRepo interface {
	Upsert(ctx context.Context, request DebugParticipationDeclineAddRequest) (DebugParticipationDecline, error)
	GetAll(ctx context.Context) ([]DebugParticipationDecline, error)
	DeleteBySetKey(ctx context.Context, setId int64, tournamentPlatform, deliveryRef string) (int64, error)
	WithTx(tx SQLHandler) DebugParticipationDeclineRepo
}

type DebugParticipationDecline struct {
	Id                  int       `json:"id"`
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

type DebugParticipationDeclineAddRequest struct {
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
