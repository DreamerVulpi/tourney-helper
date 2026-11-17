package widget

import "context"

const (
	ElectronicQueueStatusWaiting    = "waiting"
	ElectronicQueueStatusInProgress = "in_progress"
	ElectronicQueueStatusDone       = "done"
	ElectronicQueueStatusLate       = "late"
)

// ElectronicQueueEntry is a single row of the electronic queue widget.
// Every match always has exactly two participants and two results.
type ElectronicQueueEntry struct {
	ID               int    `json:"id"`
	CreatedAt        string `json:"createdAt"`
	TableID          string `json:"tableId"`
	MatchID          string `json:"matchId"`
	StartAt          string `json:"startAt"`
	Format           string `json:"format"`
	TeamTag1         string `json:"teamTag1"`
	ParticipantName1 string `json:"participantName1"`
	TeamTag2         string `json:"teamTag2"`
	ParticipantName2 string `json:"participantName2"`
	Status           string `json:"status"`
	Result1          string `json:"result1"`
	Result2          string `json:"result2"`
	TrialFlags       []int  `json:"trialFlags"`
	Broadcast        bool   `json:"broadcast"`
	CompletedAt      int64  `json:"completedAt"`
}

// ElectronicQueueState is the runtime state shared by the panel and the widget.
type ElectronicQueueState struct {
	Theme               string `json:"theme"`
	Mode                string `json:"mode"`
	Paused              bool   `json:"paused"`
	Scale               int    `json:"scale"`
	Lang                string `json:"lang"`
	AlertID             int    `json:"alertId"`
	AlertSeq            int    `json:"alertSeq"`
	TrialPointValue     int    `json:"trialPointValue"`
	TrialFailPenalty    int    `json:"trialFailPenalty"`
	TrialRanked         bool   `json:"trialRanked"`
	LobbyPointValue     int    `json:"lobbyPointValue"`
	LobbyWinStreakBonus int    `json:"lobbyWinStreakBonus"`
}

// ElectronicQueueProvider loads queue rows from the persistent storage.
type ElectronicQueueProvider interface {
	ListElectronicQueue(ctx context.Context) ([]ElectronicQueueEntry, error)
}
