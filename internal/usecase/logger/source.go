package logger

import (
	"strings"

	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
)

// sourceForFile maps a caller's source file path to a logical log source.
func sourceForFile(file string) string {
	p := strings.ReplaceAll(file, "\\", "/")

	switch {
	case strings.Contains(p, "/usecase/sender/"),
		strings.Contains(p, "/usecase/bot/"),
		strings.Contains(p, "NotificationSystemPanel"),
		strings.Contains(p, "sentSets.go"):
		return entityLogger.SourceNotifications

	case strings.Contains(p, "DatabasePlate"),
		strings.Contains(p, "/usecase/dbManager/"),
		strings.Contains(p, "teams.go"),
		strings.Contains(p, "monitoring.go"),
		strings.Contains(p, "participantContacts.go"):
		return entityLogger.SourceDataStorage

	case strings.Contains(p, "WidgetBracketPanel"),
		strings.Contains(p, "/widgets/handler/bracket"),
		strings.Contains(p, "/widgets/renderer/startgg/"):
		return entityLogger.SourceBracket

	case strings.Contains(p, "WidgetScoreboard"),
		strings.Contains(p, "/widgets/renderer/scoreboard/"),
		strings.Contains(p, "/widgets/handler/scoreboard"):
		return entityLogger.SourceScoreboard

	case strings.Contains(p, "electronicQueue"),
		strings.Contains(p, "/widgets/handler/electronic_queue"),
		strings.Contains(p, "/widgets/renderer/electronicqueue/"):
		return entityLogger.SourceElectronicQueue

	default:
		return entityLogger.SourceSystem
	}
}
