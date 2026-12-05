package sender

import (
	"fmt"
	"strings"

	"github.com/dreamervulpi/tourney-helper/internal/auth"
	"github.com/dreamervulpi/tourney-helper/internal/entity/sender"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/metrics"
)

func GetTournamentAdapter(collector *metrics.Collector, authClient *auth.AuthClient, deliveryMethodName string, url string, debug bool, game string, contacts map[string]sender.Participant, gameProvider func() string) (sender.NotificationData, error) {
	switch strings.ToLower(authClient.NamePlatform) {
	case "startgg":
		client, err := auth.GetClientStartgg(authClient, collector)
		if err != nil {
			return nil, err
		}
		return NewStartggAdapter(client, deliveryMethodName, url, debug, game, contacts, gameProvider), nil
	case "challonge":
		client, err := auth.GetClientChallonge(authClient)
		if err != nil {
			return nil, err
		}
		// TODO: Load contacts from file for challonge
		// TODO: Change to actual version like Startgg
		return NewChallongeAdapter(client, url, debug, contacts), nil
	default:
		return nil, fmt.Errorf("getTournamentAdapter | Can't get adapter for platform called: %s", authClient.NamePlatform)
	}
}
