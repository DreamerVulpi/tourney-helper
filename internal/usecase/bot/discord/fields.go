package discord

import (
	locale "github.com/dreamervulpi/tourney-helper/internal/entity/locale/bot"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/bot/common"
)

func fieldCrossplay(local locale.Lang, state bool) string {
	return common.FieldCrossplay(local, state)
}

func fieldStage(local locale.Lang, currentStage string) string {
	return common.FieldStage(local, currentStage)
}

func fieldLanguage(local locale.Lang, currentLanguage string) string {
	return common.FieldLanguage(local, currentLanguage)
}

func fieldArea(local locale.Lang, currentArea string) string {
	return common.FieldArea(local, currentArea)
}

func fieldConnection(local locale.Lang, typeConn string) string {
	return common.FieldConnection(local, typeConn)
}
