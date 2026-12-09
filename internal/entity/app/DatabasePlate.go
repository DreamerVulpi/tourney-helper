package app

type ImportListPlayersResponse struct {
	Success int `json:"success"`
	Total   int `json:"total"`
}

type ParticipantContact struct {
	Platform    string  `json:"platform"`
	Login       string  `json:"login"`
	PlatformId  string  `json:"platformId"`
	ContactData *string `json:"contactData"`
}

type AddParticipantWithContactsRequest struct {
	Nickname string               `json:"nickname"`
	GameId   string               `json:"gameId"`
	GameName string               `json:"gameName"`
	TeamId   *int                 `json:"teamId"`
	Region   string               `json:"region"`
	Locale   string               `json:"locale"`
	Rating   int                  `json:"rating"`
	Email    string               `json:"email"`
	Phone    string               `json:"phone"`
	Contacts []ParticipantContact `json:"contacts"`
}

type EditParticipantRequest struct {
	Id                      int                  `json:"id"`
	Nickname                string               `json:"nickname"`
	GameId                  string               `json:"gameId"`
	GameName                string               `json:"gameName"`
	PreviousGameName        string               `json:"previousGameName"`
	TeamId                  *int                 `json:"teamId"`
	Region                  string               `json:"region"`
	Locale                  string               `json:"locale"`
	Rating                  int                  `json:"rating"`
	MessengerName           string               `json:"messengerName"`
	MessengerLogin          string               `json:"messengerLogin"`
	Email                   string               `json:"email"`
	Phone                   string               `json:"phone"`
	TournamentPlatformName  string               `json:"tournamentPlatformName"`
	TournamentPlatformLogin string               `json:"tournamentPlatformLogin"`
	Contacts                []ParticipantContact `json:"contacts"`
	BanInfo                 *BanRequest          `json:"banInfo"`
}

type BanRequest struct {
	Id          int    `json:"id"`
	TypeBan     string `json:"typeBan"`
	Reason      string `json:"reason"`
	Duration    int    `json:"duration"`
	Unit        string `json:"unit"` // min., h., d., mon.
	IsPermanent bool   `json:"isPermanent"`
}

type UnbanRequest struct {
	ParticipantId int `json:"participantId"`
}

type DeleteParticipantRequest struct {
	ParticipantId int `json:"participantId"`
}
