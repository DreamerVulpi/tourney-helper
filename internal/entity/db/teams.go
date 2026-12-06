package db

import (
	"context"
	"time"
)

type TeamType int

const (
	TeamTypeStandard  TeamType = 0
	TeamTypeTemporary TeamType = 1
	TeamTypeSponsor   TeamType = 2
)

type TeamsRepo interface {
	Add(
		ctx context.Context,
		name string,
		tag string,
		pathLogo string,
		rating int,
		temp TeamType,
	) (int, error)
	Edit(
		ctx context.Context,
		id int,
		name string,
		tag string,
		pathLogo string,
		rating int,
		temp TeamType,
	) error
	Delete(
		ctx context.Context,
		id int,
	) error
	GetById(
		ctx context.Context,
		id int,
	) (Team, error)
	GetByName(
		ctx context.Context,
		name string,
	) (Team, error)
	GetByTag(
		ctx context.Context,
		tag string,
	) (Team, error)
	GetList(
		ctx context.Context,
	) ([]Team, error)
	ResetRating(
		ctx context.Context,
	) error
	WithTx(tx SQLHandler) TeamsRepo
}

type Team struct {
	Id        int       `json:"id"`
	Name      string    `json:"name"`
	Tag       string    `json:"tag"`
	PathLogo  string    `json:"path_logo"`
	Rating    int       `json:"rating"`
	Temp      TeamType  `json:"temp"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TeamAddRequest struct {
	Name     string   `json:"name"`
	Tag      string   `json:"tag"`
	PathLogo string   `json:"path_logo"`
	Rating   int      `json:"rating"`
	Temp     TeamType `json:"temp"`
}

type TeamEditRequest struct {
	Id       int      `json:"id"`
	Name     string   `json:"name"`
	Tag      string   `json:"tag"`
	PathLogo string   `json:"path_logo"`
	Rating   int      `json:"rating"`
	Temp     TeamType `json:"temp"`
}

type TeamDeleteRequest struct {
	Id int `json:"id"`
}

type TeamGetRequestById struct {
	Id int `json:"id"`
}

type TeamGetRequestByName struct {
	Name string `json:"name"`
}

type TeamAddResponse struct {
	Id int `json:"id"`
}

type TeamEditResponse struct{}

type TeamDeleteResponse struct{}

type TeamGetResponse struct {
	Id        int       `json:"id"`
	Name      string    `json:"name"`
	Tag       string    `json:"tag"`
	PathLogo  string    `json:"path_logo"`
	Rating    int       `json:"rating"`
	Temp      TeamType  `json:"temp"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TeamGetListResponse struct {
	List []Team `json:"list"`
}
