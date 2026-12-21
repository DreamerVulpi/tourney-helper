package challonge

// State of the Matches
type State string

const (
	Complete State = "complete"
	Open     State = "open"
	Pending  State = "pending"
)

type ApidogMatchesResponse struct {
	Data []ModelMatches `json:"data"`
}

type ModelMatches struct {
	ID            string             `json:"id"`
	Type          string             `json:"type"`
	Attributes    MatchOutput        `json:"attributes"`
	Relationships MatchRelationships `json:"relationships"`
}

type MatchOutput struct {
	ID                  string             `json:"-"`
	State               State              `json:"state"`
	Round               int                `json:"round"`
	Identifier          string             `json:"identifier"`
	SuggestedPlayOrder  int64              `json:"suggested_play_order"`
	Scores              string             `json:"scores"`
	ScoreInSets         [][]int            `json:"score_in_sets"`
	PointsByParticipant []PointRecord      `json:"points_by_participant"`
	Timestamps          Timestamps         `json:"timestamps"`
	WinnerID            int64              `json:"winner_id"`
	Tie                 bool               `json:"tie"`
	Relationships       MatchRelationships `json:"-"`
}

type Timestamps struct {
	StartedAt  string `json:"started_at"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
	UnderwayAt string `json:"underway_at"`
}

type PointRecord struct {
	ParticipantID int64 `json:"participant_id"`
	Scores        []int `json:"scores"`
}

type MatchRelationships struct {
	Player1 *PlayerRelation `json:"player1"`
	Player2 *PlayerRelation `json:"player2"`
}

type PlayerRelation struct {
	Data *PlayerData `json:"data"`
}

type PlayerData struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}
