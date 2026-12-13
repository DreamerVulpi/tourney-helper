package challonge

type ApidogStationsResponse struct {
	Data []StationModel `json:"data"`
}

type StationModel struct {
	ID         string        `json:"id"`
	Type       string        `json:"type"`
	Attributes StationOutput `json:"attributes"`
}

type StationOutput struct {
	ID        string `json:"-"`
	Name      string `json:"name"`
	StreamURL string `json:"stream_url"`
	Details   string `json:"details"`
	MatchID   int64  `json:"match_id"`
}
