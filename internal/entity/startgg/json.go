package startgg

type ParticipantImportContact struct {
	MessengerLogin string `json:"messengerLogin"`
	MessengerName  string `json:"messengerName"`
	GameName       string `json:"gameName"`
	GameNickname   string `json:"gameNickname"`
	GameID         string `json:"gameId"`
	Region         string `json:"region"`
	Locale         string `json:"locale"`
	Rating         int    `json:"rating"`
	TeamID         *int   `json:"teamId"`
}
