package startgg

type ParticipantContact struct {
	Platform    string  `json:"platform"`
	Login       string  `json:"login"`
	PlatformID  string  `json:"platformId"`
	ContactData *string `json:"contactData"`
}

type ParticipantImportContact struct {
	MessengerLogin string               `json:"messengerLogin"`
	MessengerName  string               `json:"messengerName"`
	Email          string               `json:"email"`
	Phone          string               `json:"phone"`
	GameName       string               `json:"gameName"`
	GameNickname   string               `json:"gameNickname"`
	GameID         string               `json:"gameId"`
	Region         string               `json:"region"`
	Locale         string               `json:"locale"`
	Rating         int                  `json:"rating"`
	TeamID         *int                 `json:"teamId"`
	Contacts       []ParticipantContact `json:"contacts"`
}
