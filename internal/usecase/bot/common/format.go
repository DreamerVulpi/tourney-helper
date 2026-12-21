package common

import (
	"fmt"
	"strings"

	entityLocale "github.com/dreamervulpi/tourney-helper/internal/entity/locale/bot"
)

// FormatDisplay renders an FT/BO format with its localized description.
func FormatDisplay(local entityLocale.Lang, raw string) string {
	value := strings.ToUpper(strings.TrimSpace(raw))
	if value == "" {
		value = "FT2"
	}

	if strings.HasPrefix(value, "BO") {
		return fmt.Sprintf(local.InviteMessage.BO, strings.TrimPrefix(value, "BO"))
	}

	number := strings.TrimPrefix(value, "FT")
	return fmt.Sprintf(local.InviteMessage.FT, number) +
		fmt.Sprintf(local.InviteMessage.FormatDescription, number)
}

func FieldCrossplay(local entityLocale.Lang, state bool) string {
	if state {
		return local.InviteMessage.CrossplatformStatusTrue
	}
	return local.InviteMessage.CrossplatformStatusFalse
}

func FieldStage(local entityLocale.Lang, currentStage string) string {
	switch currentStage {
	case "Any":
		return local.Stages.Any
	case "Random":
		return local.Stages.Random
	case "Repeat":
		return local.Stages.Repeat
	case "Selected":
		return local.Stages.Selected
	case "":
		return local.ErrorMessage.NoData
	default:
		return currentStage
	}
}

func FieldLanguage(local entityLocale.Lang, currentLanguage string) string {
	if currentLanguage == "any" {
		return local.StreamLobbyMessage.AnyLanguage
	}
	return local.StreamLobbyMessage.SameLanguage
}

func FieldArea(local entityLocale.Lang, currentArea string) string {
	switch currentArea {
	case "Any":
		return local.StreamLobbyMessage.ListRegions.Any
	case "Europe":
		return local.StreamLobbyMessage.ListRegions.Europe
	case "Asia":
		return local.StreamLobbyMessage.ListRegions.Asia
	case "NorthAmerica":
		return local.StreamLobbyMessage.ListRegions.NorthAmerica
	case "SouthAmerica":
		return local.StreamLobbyMessage.ListRegions.SouthAmerica
	case "Africa":
		return local.StreamLobbyMessage.ListRegions.Africa
	case "Other":
		return local.StreamLobbyMessage.ListRegions.Other
	case "", "N/D":
		return local.StreamLobbyMessage.ListRegions.ND
	default:
		return currentArea
	}
}

func FieldConnection(local entityLocale.Lang, typeConn string) string {
	if typeConn == "LAN" {
		return local.StreamLobbyMessage.Connection.LAN
	}
	return local.StreamLobbyMessage.Connection.Any
}
