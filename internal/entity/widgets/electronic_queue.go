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
	Position         int    `json:"position"`
}

// ElectronicQueueState is the runtime state shared by the panel and the widget.
type ElectronicQueueState struct {
	Theme                string `json:"theme"`
	Mode                 string `json:"mode"`
	Paused               bool   `json:"paused"`
	Scale                int    `json:"scale"`
	OnlineScale          int    `json:"onlineScale"`
	OfflineScale         int    `json:"offlineScale"`
	LobbyScale           int    `json:"lobbyScale"`
	Lang                 string `json:"lang"`
	AlertID              int    `json:"alertId"`
	AlertSeq             int    `json:"alertSeq"`
	TrialPointValue      int    `json:"trialPointValue"`
	TrialFailPenalty     int    `json:"trialFailPenalty"`
	TrialWinStreakBonus  int    `json:"trialWinStreakBonus"`
	TrialRanked          bool   `json:"trialRanked"`
	LobbyPointValue      int    `json:"lobbyPointValue"`
	LobbyWinStreakBonus  int    `json:"lobbyWinStreakBonus"`
	LobbyRoundPointValue int    `json:"lobbyRoundPointValue"`
	LobbyWinStreakLimit  int    `json:"lobbyWinStreakLimit"`
	LobbyRoundCells      int    `json:"lobbyRoundCells"`
	Muted                bool   `json:"muted"`
}

// ElectronicQueueTrialDefinition is a trial shown in the trial list.
type ElectronicQueueTrialDefinition struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Points      int    `json:"points"`
	Position    int    `json:"position"`
}

// ElectronicQueueLobbyPlayer is a participant in the lobby queue with
// accumulated points and the current win streak.
type ElectronicQueueLobbyPlayer struct {
	ID        int    `json:"id"`
	Tag       string `json:"tag"`
	Name      string `json:"name"`
	Points    int    `json:"points"`
	WinStreak int    `json:"winStreak"`
	Status    string `json:"status"`
	Position  int    `json:"position"`
	AFK       bool   `json:"afk"`
	CreatedAt string `json:"createdAt"`
}

// ElectronicQueueLobbyPlayerUpdate carries participant edits plus optional
// manual awards. BonusRounds are converted to points using RoundPointValue.
type ElectronicQueueLobbyPlayerUpdate struct {
	Player              ElectronicQueueLobbyPlayer `json:"player"`
	AwardWinStreakBonus bool                       `json:"awardWinStreakBonus"`
	WinStreakBonus      int                        `json:"winStreakBonus"`
	BonusRounds         int                        `json:"bonusRounds"`
	RoundPointValue     int                        `json:"roundPointValue"`
}

// ElectronicQueueLobbyBout is one completed bout (a row of cells per side).
type ElectronicQueueLobbyBout struct {
	Rounds1 []int `json:"rounds1"`
	Rounds2 []int `json:"rounds2"`
	Winner  int   `json:"winner"`
}

// ElectronicQueueLobbyCurrent is the single active lobby match.
type ElectronicQueueLobbyCurrent struct {
	Format      string                      `json:"format"`
	Player1     *ElectronicQueueLobbyPlayer `json:"player1"`
	Player2     *ElectronicQueueLobbyPlayer `json:"player2"`
	Rounds1     []int                       `json:"rounds1"`
	Rounds2     []int                       `json:"rounds2"`
	Bouts       []ElectronicQueueLobbyBout  `json:"bouts"`
	BoutWins1   int                         `json:"boutWins1"`
	BoutWins2   int                         `json:"boutWins2"`
	CurrentBout int                         `json:"currentBout"`
	Result1     string                      `json:"result1"`
	Result2     string                      `json:"result2"`
	Status      string                      `json:"status"`
}

// ElectronicQueueLobbyData is the full state shown by the lobby mode.
type ElectronicQueueLobbyData struct {
	Players []ElectronicQueueLobbyPlayer `json:"players"`
	Current ElectronicQueueLobbyCurrent  `json:"current"`
}

// ElectronicQueueLobbyFinishRequest carries the entered match data and the
// scoring configuration used when a lobby match is completed.
type ElectronicQueueLobbyFinishRequest struct {
	Format          string `json:"format"`
	Rounds1         []int  `json:"rounds1"`
	Rounds2         []int  `json:"rounds2"`
	RoundPointValue int    `json:"roundPointValue"`
	WinStreakBonus  int    `json:"winStreakBonus"`
	WinStreakLimit  int    `json:"winStreakLimit"`
}

// ElectronicQueueProvider loads queue rows from the persistent storage.
type ElectronicQueueProvider interface {
	ListElectronicQueue(ctx context.Context, mode string) ([]ElectronicQueueEntry, error)
	ListElectronicQueueLobbyData(ctx context.Context) (ElectronicQueueLobbyData, error)
	ReorderElectronicQueueLobbyPlayers(ctx context.Context, ids []int) error
	ReorderElectronicQueueEntries(ctx context.Context, mode string, ids []int) error
	ListElectronicQueueTrialDefinitions(ctx context.Context) ([]ElectronicQueueTrialDefinition, error)
}
