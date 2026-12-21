package db

import (
	"context"
	"time"
)

type SetState int

const (
	StatePending    SetState = 1 // 1 - Not started set
	StateInProgress SetState = 2 // 2 - Set in progress
	StateCompleted  SetState = 3 // 3 - Completed set
)

func ConvertToSetState(num int) SetState {
	switch num {
	case 1:
		return StatePending
	case 2:
		return StateInProgress
	case 3:
		return StateCompleted
	default:
		return 0
	}
}

func PointerSetState(s SetState) *SetState {
	return &s
}

type SentSetRepo interface {
	Add(ctx context.Context, setId int64, tournamentPlatform string, deliveryMethod string, deliveryRef string, tournamentSlug string, state *SetState, sent_at_p1 *time.Time, sent_at_p2 *time.Time) (int64, error)
	Get(ctx context.Context, setId int64, tournamentPlatform string, deliveryRef string) (SentSet, error)
	GetListByKey(ctx context.Context, tournamentPlatform string, deliveryRef string, setIDs []int64) ([]SentSet, error)
	GetList(ctx context.Context) ([]SentSet, error)
	Del(ctx context.Context, setId int64) error
	DeleteByKey(ctx context.Context, setId int64, tournamentPlatform string, deliveryRef string) error
	Edit(ctx context.Context, setId int64, tournamentPlatform string, deliveryMethod string, deliveryRef string, tournamentSlug string, state *SetState, sent_at_p1 *time.Time, sent_at_p2 *time.Time) error
	SetDeclined(ctx context.Context, setId int64, tournamentPlatform string, deliveryRef string, side int, at time.Time) error
	Exists(ctx context.Context, setId int64) (bool, error)
	WithTx(tx SQLHandler) SentSetRepo
}

type SentSet struct {
	SetId              int64         `json:"setId"`
	TournamentPlatform string        `json:"tournamentPlatform"`
	DeliveryMethod     string        `json:"deliveryMethod"`
	DeliveryRef        string        `json:"deliveryRef"`
	TournamentSlug     string        `json:"tournamentSlug"`
	State              *SetState     `json:"state"`
	SentAtP1           *time.Time    `json:"sentAtP1"`
	SentAtP2           *time.Time    `json:"sentAtP2"`
	DeclinedAtP1       *time.Time    `json:"declinedAtP1"`
	DeclinedAtP2       *time.Time    `json:"declinedAtP2"`
	DeclineActorP1     *DeclineActor `json:"declineActorP1,omitempty"`
	DeclineActorP2     *DeclineActor `json:"declineActorP2,omitempty"`
}

type SentSetCheckRequest struct {
	SetId int64 `json:"setId"`
}

type SentSetAddRequest struct {
	SetId              int64      `json:"setId"`
	TournamentPlatform string     `json:"sourcePlatform"`
	DeliveryMethod     string     `json:"deliveryMethod"`
	DeliveryRef        string     `json:"deliveryRef"`
	TournamentSlug     string     `json:"tournamentSlug"`
	State              *SetState  `json:"state"`
	SentAtP1           *time.Time `json:"sentAtP1"`
	SentAtP2           *time.Time `json:"sentAtP2"`
	DeclinedAtP1       *time.Time `json:"declinedAtP1"`
	DeclinedAtP2       *time.Time `json:"declinedAtP2"`
}

type SentSetEditRequest struct {
	SetId              int64      `json:"setId"`
	TournamentPlatform string     `json:"sourcePlatform"`
	DeliveryMethod     string     `json:"deliveryMethod"`
	DeliveryRef        string     `json:"deliveryRef"`
	TournamentSlug     string     `json:"tournamentSlug"`
	State              *SetState  `json:"state"`
	SentAtP1           *time.Time `json:"sentAtP1"`
	SentAtP2           *time.Time `json:"sentAtP2"`
	DeclinedAtP1       *time.Time `json:"declinedAtP1"`
	DeclinedAtP2       *time.Time `json:"declinedAtP2"`
}

type SentSetDeleteRequest struct {
	SetId int64 `json:"setId"`
}

type SentSetDeleteByKeyRequest struct {
	SetId              int64  `json:"setId"`
	TournamentPlatform string `json:"tournamentPlatform"`
	DeliveryMethod     string `json:"deliveryMethod"`
	DeliveryRef        string `json:"deliveryRef"`
}

type SentSetGetRequest struct {
	SetId int64 `json:"setId"`
}

type SentSetAddResponse struct {
	SetId int64 `json:"setId"`
}

type SentSetCheckResponse struct {
	State bool `json:"state"`
}

type SentSetEditResponse struct{}

type SentSetDeleteResponse struct{}

type SentSetGetListResponse struct {
	List []SentSet `json:"list"`
}

type SentSetGetResponse struct {
	SetId              int64      `json:"setId"`
	TournamentPlatform string     `json:"tournamentPlatform"`
	DeliveryMethod     string     `json:"deliveryMethod"`
	DeliveryRef        string     `json:"deliveryRef"`
	TournamentSlug     string     `json:"tournamentSlug"`
	State              *SetState  `json:"state"`
	SentAtP1           *time.Time `json:"sentAtP1"`
	SentAtP2           *time.Time `json:"sentAtP2"`
	DeclinedAtP1       *time.Time `json:"declinedAtP1"`
	DeclinedAtP2       *time.Time `json:"declinedAtP2"`
}
