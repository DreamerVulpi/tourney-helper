package challonge

type ApidogParticipantResponse struct {
	Data ParticipantModel `json:"data"`
}

type ApidogParticipantsResponse struct {
	Data []ParticipantModel `json:"data"`
}

type ParticipantModel struct {
	ID         string            `json:"id"`
	Type       string            `json:"type"`
	Attributes ParticipantOutput `json:"attributes"`
}

// ParticipantOutput
type ParticipantOutput struct {
	ID           string     `json:"-"`
	Name         string     `json:"name"`
	Seed         int64      `json:"seed"`
	GroupID      int64      `json:"group_id"`
	TournamentID int64      `json:"tournament_id"`
	Username     string     `json:"username"`
	FinalRank    int64      `json:"final_rank"`
	States       States     `json:"states"`
	Misc         string     `json:"misc"`
	Timestamps   Timestamps `json:"timestamps"`
	LinkCheckIn  string     `json:"-"`
}

type States struct {
	Active bool `json:"active"`
}
