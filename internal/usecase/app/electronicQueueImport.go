package application

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	entityChallonge "github.com/dreamervulpi/tourney-helper/internal/entity/challonge"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	entityStartgg "github.com/dreamervulpi/tourney-helper/internal/entity/startgg"
	entityWidgets "github.com/dreamervulpi/tourney-helper/internal/entity/widgets"
	infraChallonge "github.com/dreamervulpi/tourney-helper/internal/infrastructure/challonge"
	infraStartgg "github.com/dreamervulpi/tourney-helper/internal/infrastructure/startgg"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
	startggProvider "github.com/dreamervulpi/tourney-helper/internal/widgets/provider/startgg"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func queueImportFormat(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "bo":
		return "BO3"
	case "ft":
		return "FT2"
	default:
		return "FT2"
	}
}

func queueEntryFromStartggSet(set entityWidgets.Set, format string) (entityWidgets.ElectronicQueueEntry, bool) {
	setID := strings.TrimSpace(set.Id)
	if setID == "" || strings.HasPrefix(setID, "preview_") {
		return entityWidgets.ElectronicQueueEntry{}, false
	}
	if set.State == int(entityStartgg.IsDone) {
		return entityWidgets.ElectronicQueueEntry{}, false
	}

	side := func(index int) (string, string) {
		if index >= len(set.Slots) {
			return "", ""
		}
		return strings.TrimSpace(set.Slots[index].Prefix), strings.TrimSpace(set.Slots[index].GameNickname)
	}
	tag1, name1 := side(0)
	tag2, name2 := side(1)
	if tag1 == "" && name1 == "" && tag2 == "" && name2 == "" {
		return entityWidgets.ElectronicQueueEntry{}, false
	}

	return entityWidgets.ElectronicQueueEntry{
		MatchID:          setID,
		Format:           format,
		TeamTag1:         tag1,
		ParticipantName1: name1,
		TeamTag2:         tag2,
		ParticipantName2: name2,
		Status:           entityWidgets.ElectronicQueueStatusWaiting,
		Result1:          "0",
		Result2:          "0",
		Broadcast:        strings.TrimSpace(set.Stream) != "",
	}, true
}

func challongePlayerID(relation *entityChallonge.PlayerRelation) string {
	if relation == nil || relation.Data == nil {
		return ""
	}
	return strings.TrimSpace(relation.Data.ID)
}

func challongeParticipantName(participant entityChallonge.ParticipantOutput) string {
	name := strings.TrimSpace(participant.Name)
	if name == "" {
		name = strings.TrimSpace(participant.Username)
	}
	return name
}

func (a *App) loadStartggQueueMatches(ctx context.Context, groupID, format string) ([]entityWidgets.ElectronicQueueEntry, error) {
	client := infraStartgg.NewClient(a.TournamentClient.HTTPClient)
	provider := startggProvider.NewStartGGBracketProvider(client)
	bracket, err := provider.GetBracket(ctx, groupID)
	if err != nil {
		return nil, fmt.Errorf("get start.gg bracket: %w", err)
	}

	items := make([]entityWidgets.ElectronicQueueEntry, 0, len(bracket.Sets))
	for _, set := range bracket.Sets {
		if entry, ok := queueEntryFromStartggSet(set, format); ok {
			items = append(items, entry)
		}
	}
	return items, nil
}

func (a *App) loadChallongeQueueMatches(ctx context.Context, slug, format string) ([]entityWidgets.ElectronicQueueEntry, error) {
	token := ""
	if a.TournamentClient != nil && a.TournamentClient.Token != nil {
		token = a.TournamentClient.Token.AccessToken
	}
	client := infraChallonge.NewClient(a.TournamentClient.HTTPClient, token)

	matches, err := client.GetMatches(ctx, slug, []entityChallonge.State{
		entityChallonge.Open,
		entityChallonge.Pending,
	})
	if err != nil {
		return nil, fmt.Errorf("get challonge matches: %w", err)
	}

	participants, err := client.ListParticipants(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("get challonge participants: %w", err)
	}
	participantsByID := make(map[string]entityChallonge.ParticipantOutput, len(participants))
	for _, participant := range participants {
		participantsByID[participant.ID] = participant
	}

	streamsByMatchID := make(map[int64]string)
	stations, stationsErr := client.ListStations(ctx, slug)
	if stationsErr != nil {
		logger.Log(entityLogger.Warning, fmt.Sprintf("Challonge stations unavailable: %v", stationsErr))
	} else {
		for _, station := range stations {
			if station.MatchID <= 0 || strings.TrimSpace(station.StreamURL) == "" {
				continue
			}
			streamsByMatchID[station.MatchID] = strings.TrimSpace(station.StreamURL)
		}
	}

	items := make([]entityWidgets.ElectronicQueueEntry, 0, len(matches))
	for _, match := range matches {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		firstID := challongePlayerID(match.Relationships.Player1)
		secondID := challongePlayerID(match.Relationships.Player2)
		var name1, name2 string
		if participant, ok := participantsByID[firstID]; ok {
			name1 = challongeParticipantName(participant)
		}
		if participant, ok := participantsByID[secondID]; ok {
			name2 = challongeParticipantName(participant)
		}
		if name1 == "" && name2 == "" {
			continue
		}

		matchID := strings.TrimSpace(match.ID)
		if matchID == "" {
			continue
		}
		matchesID, _ := strconv.ParseInt(matchID, 10, 64)

		items = append(items, entityWidgets.ElectronicQueueEntry{
			MatchID:          matchID,
			Format:           format,
			TeamTag1:         "",
			ParticipantName1: name1,
			TeamTag2:         "",
			ParticipantName2: name2,
			Status:           entityWidgets.ElectronicQueueStatusWaiting,
			Result1:          "0",
			Result2:          "0",
			Broadcast:        strings.TrimSpace(streamsByMatchID[matchesID]) != "",
		})
	}
	return items, nil
}

// LoadTournamentBracketMatchesForQueue loads queue-ready matches from the
// selected tournament platform bracket.
func (a *App) LoadTournamentBracketMatchesForQueue(platformName string, slotIndex int, rawURL string) ([]entityWidgets.ElectronicQueueEntry, error) {
	platformName = strings.ToLower(strings.TrimSpace(platformName))
	if platformName != "startgg" && platformName != "challonge" {
		return nil, fmt.Errorf("unsupported tournament platform: %s", platformName)
	}
	credential, err := a.resolveTournamentCredentials(platformName, slotIndex, a.AuthorizationsCfg)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return nil, err
	}
	if err := a.authorizeTournamentPlatform(platformName, credential, slotIndex); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return nil, err
	}
	if a.TournamentClient == nil {
		err := fmt.Errorf("tournament platform %s is not authorized", platformName)
		logger.Log(entityLogger.Error, err.Error())
		return nil, err
	}

	format := queueImportFormat(a.SettingsCfg.MatchFormatMode)
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}

	var items []entityWidgets.ElectronicQueueEntry
	switch platformName {
	case "startgg":
		groupID, err := a.ParseTournamentURLForWidget(platformName, rawURL)
		if err != nil {
			logger.Log(entityLogger.Error, err.Error())
			return nil, err
		}
		items, err = a.loadStartggQueueMatches(ctx, groupID, format)
		if err != nil {
			logger.Log(entityLogger.Error, err.Error())
			return nil, err
		}
	case "challonge":
		slug, err := a.ParseTournamentURLForNotification(platformName, rawURL)
		if err != nil {
			logger.Log(entityLogger.Error, err.Error())
			return nil, err
		}
		items, err = a.loadChallongeQueueMatches(ctx, slug, format)
		if err != nil {
			logger.Log(entityLogger.Error, err.Error())
			return nil, err
		}
	}

	logger.Log(entityLogger.Success, fmt.Sprintf(
		"Loaded %d queue matches from %s",
		len(items),
		platformName,
	))
	return items, nil
}

const electronicQueueImportTemplateJSON = `[
  {
    "matchId": "M-001",
    "tableId": "1",
    "startAt": "18:00",
    "format": "FT2",
    "p1": {
      "nickname": "Player1",
      "tag": "TAG1"
    },
    "p2": {
      "nickname": "Player2",
      "tag": "TAG2"
    }
  }
]
`

// ExportElectronicQueueImportTemplate saves a JSON template for the electronic
// queue import through the native save dialog.
func (a *App) ExportElectronicQueueImportTemplate() (string, error) {
	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export electronic queue template",
		DefaultFilename: "electronic-queue-template.json",
		Filters: []runtime.FileFilter{
			{DisplayName: "JSON files (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil {
		return "", err
	}
	if savePath == "" {
		return "", nil
	}
	if !strings.HasSuffix(strings.ToLower(savePath), ".json") {
		savePath += ".json"
	}
	if err := os.WriteFile(savePath, []byte(electronicQueueImportTemplateJSON), 0644); err != nil {
		return "", fmt.Errorf("write electronic queue template: %w", err)
	}

	logger.Log(entityLogger.Success, "Electronic queue import template exported to "+savePath)

	return savePath, nil
}
