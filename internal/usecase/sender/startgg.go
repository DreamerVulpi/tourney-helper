package sender

import (
	"context"
	"fmt"
	"log"
	"math"
	"regexp"
	"strconv"

	"encoding/csv"
	"errors"
	"os"
	"strings"

	loggerEntity "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	"github.com/dreamervulpi/tourney-helper/internal/entity/sender"
	entityStartgg "github.com/dreamervulpi/tourney-helper/internal/entity/startgg"
	"github.com/dreamervulpi/tourney-helper/internal/infrastructure/startgg"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
)

var startggTemplateSlug = regexp.MustCompile(`tournament/[^/]+/event/[^/]+`)

// start.gg ограничивает каждый запрос 1000 возвращаемыми объектами.
// GetSets тянет вложенных участников/аккаунты, поэтому держим perPage
// с запасом, чтобы не упереться в лимит сложности.
const setsPerPage = 30

type StartggSetAdapter struct {
	sender.StartggSetAdapter
}

func NewStartggAdapter(client *startgg.Client, messengerName string, url string, debug bool, game string, contacts map[string]sender.Participant, gameProvider func() string) *StartggSetAdapter {
	return &StartggSetAdapter{
		StartggSetAdapter: sender.StartggSetAdapter{
			Client:        client,
			UrlToEvent:    url,
			MessengerName: messengerName,
			DebugMode:     debug,
			Contacts:      contacts,
			Game:          game,
			GameProvider:  gameProvider,
		},
	}
}

// Get discord contacts from CSV file Startgg
func LoadCSV(path string) (map[string]sender.Participant, error) {
	if path == "" {
		return nil, errors.New("loadCSV: filename is empty")
	}

	log.Println(path)

	f, err := os.Open(path)
	if err != nil {
		return map[string]sender.Participant{}, fmt.Errorf("loadCSV: open file, %v", err)
	}
	defer f.Close() //nolint:errcheck

	csvReader := csv.NewReader(f)
	records, err := csvReader.ReadAll()
	if err != nil {
		return map[string]sender.Participant{}, fmt.Errorf("loadCSV: read CSV, %v", err)
	}

	if len(records) == 0 {
		return map[string]sender.Participant{}, fmt.Errorf("loadCSV: 0 records CSV, %v", err)
	}

	// Search index for get data
	var idxDiscordColumn, idxGamerTagColumn, idxConnectColumn int
	for index, column := range records[0] {
		if strings.Contains(column, "Discord!") {
			idxDiscordColumn = index
		}
		if column == "Short GamerTag" {
			idxGamerTagColumn = index
		}
		if column == "Connect" {
			idxConnectColumn = index
		}
	}

	contacts := make(map[string]sender.Participant, len(records)-1)
	for i := 1; i < len(records); i++ {
		attendee := records[i]

		if len(attendee) <= idxDiscordColumn || len(attendee) <= idxConnectColumn {
			continue
		}

		var discordLogin string
		if val := attendee[idxDiscordColumn]; val != "" {
			discordLogin = val
		}

		var gameID string
		if val := attendee[idxConnectColumn]; val != "" {
			rawGameID := strings.Split(attendee[idxConnectColumn], " ")
			if len(rawGameID) >= 2 {
				gameID = strings.ReplaceAll(rawGameID[1], ",", "")
			}
		}

		var gameNickname string
		if val := attendee[idxGamerTagColumn]; val != "" {
			gameNickname = val
		}

		if gameID == "" {
			gameID = "N/D"
		}
		if gameNickname == "" {
			gameNickname = "N/D"
		}
		if discordLogin == "" {
			discordLogin = "N/D"
		}

		key := attendee[idxGamerTagColumn]
		if key != "" {
			contacts[key] = sender.Participant{
				MessengerLogin: discordLogin,
				MessengerName:  "Discord",
				GameID:         gameID,
				GameNickname:   gameNickname,
			}
		}
	}

	return contacts, nil
}

func (s *StartggSetAdapter) GetPlatformTournamentName() string {
	return "Startgg"
}

func (s *StartggSetAdapter) GetTournamentName(ctx context.Context, slug string) (string, error) {
	parts := strings.Split(slug, "/")
	if len(parts) < 2 {
		return "", fmt.Errorf("GetTournamentName | Startgg | incorrect slug")
	}
	tournament, err := s.Client.GetTournament(parts[1])
	if err != nil {
		return "", fmt.Errorf("GetTournamentName | Startgg | %w", err)
	}
	return tournament.Name, nil
}

func (s *StartggSetAdapter) GetTournamentSlug() (string, error) {
	log.Printf("DEBUG: GetTournamentSlug called with URL: '%s'", s.UrlToEvent)
	slug := startggTemplateSlug.FindString(s.UrlToEvent)

	if slug == "" {
		return "", fmt.Errorf("GetTournamentSlug | Startgg | incorrect format url")
	}

	return slug, nil
}

func (s *StartggSetAdapter) GetSetsData(ctx context.Context, slug string) ([]sender.SetData, error) {
	tournament, err := s.Client.GetTournament(strings.Split(slug, "/")[1])
	if err != nil {
		return nil, fmt.Errorf("GetSetsData | Startgg | get tournament error: %w", err)
	}

	states := []int{1}
	if s.DebugMode {
		states = []int{1, 2, 3}
	}

	phaseGroups, err := s.Client.GetListGroups(slug, states)
	if err != nil {
		return nil, fmt.Errorf("GetSetsData | Startgg | get groups error: %w", err)
	}

	var setsData []sender.SetData

	for _, phaseGroupInfo := range phaseGroups {
		total := phaseGroupInfo.Sets.PageInfo.Total
		if total == 0 {
			continue
		}

		var pages int
		if total <= setsPerPage {
			pages = 1
		} else {
			pages = int(math.Ceil(float64(total) / float64(setsPerPage)))
		}

		for i := 0; i < pages; i++ {
			sets, err := s.Client.GetSets(phaseGroupInfo.Id, i+1, setsPerPage, states)
			if err != nil {
				log.Printf("GetSetsData | Startgg | Can't get data of sets: %v", err)
				continue
			}

			for _, set := range sets {
				if ctx.Err() != nil {
					return nil, ctx.Err()
				}

				if set.Id.IsPreview() {
					logger.Log(loggerEntity.Info, fmt.Sprintf("GetSetsData | Startgg | skip preview set: %s", set.Id))
					continue
				}

				id, ok := set.Id.Numeric()
				if !ok {
					logger.Log(loggerEntity.Warning, fmt.Sprintf("GetSetsData | Startgg | unexpected non-numeric set id: %s", set.Id))
					continue
				}

				if len(set.Slots[0].Entrant.Participants) == 0 || len(set.Slots[1].Entrant.Participants) == 0 {
					logger.Log(loggerEntity.Info, "GetSetsData | Startgg | No contact data from platform")
					continue
				}

				p1 := s.ConvertContacts(set.Slots[0].Entrant.Participants[0])
				p2 := s.ConvertContacts(set.Slots[1].Entrant.Participants[0])

				isFinals := false
				if s.Finals.FinalBracketId == phaseGroupInfo.Id {
					round := set.Round
					if s.Finals.MinRoundNumA <= round && round <= s.Finals.MinRoundNumB || s.Finals.MaxRoundNumA <= round && round <= s.Finals.MaxRoundNumB {
						isFinals = true
					}
				}

				set := sender.SetData{
					TournamentName: tournament.Name,
					SetID:          id,
					StreamName:     set.Stream.StreamName,
					StreamSourse:   set.Stream.StreamSource,
					RoundNum:       set.Round,
					PhaseGroupId:   phaseGroupInfo.Id,
					ContactPlayer1: p1,
					ContactPlayer2: p2,
					IsFinals:       isFinals,
					State:          int(set.State),
					FullInviteLink: fmt.Sprint("https://www.start.gg/", slug, "/set/", id),
				}
				setsData = append(setsData, set)
			}
			logger.Log(loggerEntity.Success, fmt.Sprintf("Startgg | Bracket #%v - Sets %v", phaseGroupInfo.Id, phaseGroupInfo.Sets.PageInfo.Total))
		}
	}
	return setsData, nil
}

func (s *StartggSetAdapter) ConvertContacts(data entityStartgg.Participant) sender.Participant {
	p := sender.Participant{
		GameNickname:            data.GamerTag,
		MessengerName:           s.MessengerName,
		TournamentPlatformName:  s.GetPlatformTournamentName(),
		TournamentPlatformID:    strconv.FormatInt(data.User.ID, 10),
		TournamentPlatformLogin: data.GamerTag,
	}

	if len(data.User.Authorizations) > 0 {
		p.MessengerLogin = data.User.Authorizations[0].Discord
	} else {
		p.MessengerLogin = "N/D"
	}

	game := s.Game
	if s.GameProvider != nil {
		game = s.GameProvider()
	}

	noGame := sender.IsNoGame(game)
	gameLower := strings.ToLower(game)
	if !noGame {
		if strings.Contains(gameLower, "tekken") {
			p.GameID = data.ConnectedAccounts.Tekken.TekkenID
			p.GameName = "Tekken8"
		} else if strings.Contains(gameLower, "sf6") || strings.Contains(gameLower, "street") {
			p.GameID = data.ConnectedAccounts.SF6.GameID
			p.GameName = "SF6"
		}
	}

	if p.GameID == "" || p.MessengerLogin == "" || p.GameNickname == "" || p.MessengerID == "" {
		if val, ok := s.Contacts[strings.ToLower(data.GamerTag)]; ok {
			if p.GameID == "" && !noGame {
				p.GameID = val.GameID
				p.GameName = val.GameName
			}
			if p.MessengerLogin == "" {
				p.MessengerLogin = val.MessengerLogin
			}
			if p.GameNickname == "" {
				p.GameNickname = val.GameNickname
			}
			if p.MessengerID == "" {
				p.MessengerID = val.MessengerID
			}
		}
	}

	if noGame {
		p.GameID = "N/D"
		p.GameName = "N/D"
	}
	if p.GameID == "" {
		p.GameID = "N/D"
	}
	if p.GameName == "" {
		p.GameName = "N/D"
	}
	if p.MessengerLogin == "" {
		p.MessengerLogin = "N/D"
	}
	if p.MessengerID == "" {
		p.MessengerID = "N/D"
	}

	return p
}
