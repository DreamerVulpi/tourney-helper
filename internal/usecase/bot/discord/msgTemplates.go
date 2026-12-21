package discord

import (
	"fmt"
	"log"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/dreamervulpi/tourney-helper/config"
	"github.com/dreamervulpi/tourney-helper/internal/entity/db"
	entityLocale "github.com/dreamervulpi/tourney-helper/internal/entity/locale/bot"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/bot/common"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
)

func formatDisplay(local entityLocale.Lang, raw string) string {
	return common.FormatDisplay(local, raw)
}

const (
	ColorDefault = 0x3498db // Blue: standard matches and information messages (Hex: #3498db)
	ColorStream  = 0x9b59b6 // Purple: matches on stream (Hex: #9b59b6)
	ColorFinal   = 0xe74c3c // Red: final stage tournament (Hex: #e74c3c)
	ColorSuccess = 0x2ecc71 // Green: success status (Hex: #2ecc71)
	ColorError   = 0x960018 // Dark-red: errors (Hex: #960018)
	ColorSystem  = 0x9c9c9c // Grey: check data and log (Hex: #9c9c9c)
)

type responseLocale struct {
	errorMsg       entityLocale.ErrorMessage
	vdMsg          entityLocale.ViewDataMessage
	invMsg         entityLocale.InviteMessage
	streamMsg      entityLocale.StreamLobbyMessage
	responseMsg    entityLocale.ResponseMessage
	logMsg         entityLocale.LogMessage
	contactMsg     entityLocale.ContactMsg
	crossplayRules string
	crossplayLobby string
	area           string
	lang           string
	conn           string
}

func (h *Handler) msgContactData(nickname, gameName string, listContacts db.ParticipantGetParticipantsListWithTotalCountResponse, local responseLocale) ([]*discordgo.MessageEmbed, error) {
	embed := []*discordgo.MessageEmbed{}

	if len(listContacts.Items) == 0 {
		embed = append(embed, &discordgo.MessageEmbed{
			Title:       fmt.Sprintf("🔎 %s: %s", local.contactMsg.Title, nickname),
			Description: fmt.Sprintf("❌ "+local.contactMsg.FailedResult, nickname),
			Color:       ColorError,
			Timestamp:   time.Now().Format(time.RFC3339),
			Footer: &discordgo.MessageEmbedFooter{
				Text: "TourneyHelper",
			},
		})
		return embed, nil
	}

	player := listContacts.Items[0]
	clearGameNickname := escapeMarkdown(player.GameNickname)
	clearMessengerLogin := escapeMarkdown(player.MessengerLogin)
	contactEmbed := &discordgo.MessageEmbed{
		Title:       fmt.Sprintf("🔎 %s: %s", local.contactMsg.Title, clearGameNickname),
		Color:       ColorSuccess,
		Description: fmt.Sprintf("✅ "+local.contactMsg.SuccessResult, nickname),
		Fields: []*discordgo.MessageEmbedField{
			{
				Name:   fmt.Sprintf("📝 %s Start.gg", local.contactMsg.TourneyPlatform),
				Value:  fmt.Sprintf("🎮 %s: %s\n✏️ %s\n```fix\n%s\n```", local.contactMsg.GameName, gameName, local.contactMsg.GameNickname, clearGameNickname),
				Inline: true,
			},
			{
				Name:   fmt.Sprintf("💬 %s", local.contactMsg.MessengerContact),
				Value:  fmt.Sprintf("✉️ <@%s>\n✏️ %s```fix\n%s\n```", clearMessengerLogin, local.contactMsg.MessengerLogin, player.MessengerLogin),
				Inline: true,
			},
		},
		Timestamp: time.Now().Format(time.RFC3339),
		Footer: &discordgo.MessageEmbedFooter{
			Text: "TourneyHelper",
		},
	}

	embed = append(embed, contactEmbed)

	return embed, nil
}

func effectiveInvitationStructure(cfg config.NotificationSystem) config.InvitationStructure {
	structure := cfg.InvitationStructure
	structure.EnsureInvitationStructure()
	return structure
}

func sectionHeader(sectionID string, stream bool, local entityLocale.Lang) string {
	switch sectionID {
	case "contact":
		return local.InviteMessage.MessageHeader
	case "settings":
		if stream {
			return local.StreamLobbyMessage.ParamsHeader
		}
		return local.InviteMessage.SettingsHeader
	default:
		return ""
	}
}

func buildDiscordField(
	id string,
	stream bool,
	opponent entitySender.Participant,
	set entitySender.SetData,
	cfg config.NotificationSystem,
	local entityLocale.Lang,
	format config.MatchFormat,
	discordDisplay string,
) (*discordgo.MessageEmbedField, bool) {
	noData := local.ErrorMessage.NoData

	switch id {
	case "nickname":
		value := opponent.GameNickname
		if value == "" || value == "N/D" {
			value = noData
		}
		return &discordgo.MessageEmbedField{Name: local.InviteMessage.Nickname, Value: fmt.Sprintf("```%v```", value), Inline: true}, true
	case "game_id":
		value := opponent.GameID
		if value == "" || value == "N/D" {
			value = noData
		}
		return &discordgo.MessageEmbedField{Name: local.InviteMessage.GameID, Value: fmt.Sprintf("```%v```", value), Inline: true}, true
	case "messenger":
		return &discordgo.MessageEmbedField{Name: local.InviteMessage.Discord, Value: discordDisplay, Inline: true}, true
	case "checkin":
		name := local.InviteMessage.CheckIn
		if stream {
			name = local.StreamLobbyMessage.MessageHeader
		}
		return &discordgo.MessageEmbedField{Name: name, Value: set.FullInviteLink}, true
	case "format":
		return &discordgo.MessageEmbedField{Name: local.InviteMessage.StandardFormat, Value: formatDisplay(local, string(format)), Inline: true}, true
	case "stage":
		return &discordgo.MessageEmbedField{Name: local.InviteMessage.Stage, Value: fieldStage(local, cfg.Rules.Stage), Inline: true}, true
	case "rounds":
		return &discordgo.MessageEmbedField{Name: local.InviteMessage.Rounds, Value: fmt.Sprintf("%v", cfg.Rules.Rounds), Inline: true}, true
	case "duration":
		return &discordgo.MessageEmbedField{Name: local.InviteMessage.Duration, Value: fmt.Sprintf(local.InviteMessage.DurationCount, cfg.Rules.Duration), Inline: true}, true
	case "crossplay":
		name := local.InviteMessage.Crossplatform
		if stream {
			name = local.StreamLobbyMessage.Crossplatform
		}
		return &discordgo.MessageEmbedField{Name: name, Value: fieldCrossplay(local, cfg.Stream.Crossplatform), Inline: true}, true
	case "stream_link":
		var streamURL string
		if set.StreamSourse == "TWITCH" {
			streamURL = "https://www.twitch.tv/" + set.StreamName
		}
		if set.StreamSourse == "YOUTUBE" {
			streamURL = "https://www.youtube.com/@" + set.StreamName
		}
		if streamURL == "" {
			streamURL = noData
		}
		return &discordgo.MessageEmbedField{Name: local.StreamLobbyMessage.StreamLink, Value: streamURL}, true
	case "region":
		return &discordgo.MessageEmbedField{Name: local.StreamLobbyMessage.Area, Value: fieldArea(local, cfg.Stream.Area), Inline: true}, true
	case "connection":
		return &discordgo.MessageEmbedField{Name: local.StreamLobbyMessage.TypeConnection, Value: fieldConnection(local, cfg.Stream.Conn), Inline: true}, true
	case "crossplatform":
		return &discordgo.MessageEmbedField{Name: local.StreamLobbyMessage.Crossplatform, Value: fieldCrossplay(local, cfg.Stream.Crossplatform), Inline: true}, true
	case "passcode":
		return &discordgo.MessageEmbedField{Name: local.StreamLobbyMessage.Passcode, Value: fmt.Sprintf(local.StreamLobbyMessage.PasscodeTemplate, cfg.Stream.Passcode), Inline: true}, true
	case "lobby_link":
		if cfg.Stream.LinkToLobby == "" {
			return nil, false
		}
		return &discordgo.MessageEmbedField{Name: local.StreamLobbyMessage.LinkToLobby, Value: cfg.Stream.LinkToLobby}, true
	default:
		return nil, false
	}
}

func (s *DiscordSender) buildDiscordFields(
	opponent entitySender.Participant,
	set entitySender.SetData,
	cfg config.NotificationSystem,
	structure config.InvitationStructure,
	local entityLocale.Lang,
	format config.MatchFormat,
	stream bool,
	discordDisplay string,
) []*discordgo.MessageEmbedField {
	var fields []*discordgo.MessageEmbedField

	for _, section := range structure.Sections {
		if !section.Visible {
			continue
		}

		variant := section.Normal
		if stream {
			variant = section.Stream
		}

		var sectionFields []*discordgo.MessageEmbedField
		for _, field := range variant {
			if !field.Visible {
				continue
			}
			if built, ok := buildDiscordField(field.ID, stream, opponent, set, cfg, local, format, discordDisplay); ok {
				sectionFields = append(sectionFields, built)
			}
		}

		if len(sectionFields) == 0 {
			continue
		}
		if header := sectionHeader(section.ID, stream, local); header != "" {
			fields = append(fields, &discordgo.MessageEmbedField{Name: header})
		}
		fields = append(fields, sectionFields...)
	}

	return fields
}

func (s *DiscordSender) prepareMsgSetData(opponent entitySender.Participant, set entitySender.SetData, local entityLocale.Lang) (*discordgo.MessageEmbed, error) {
	cfg := s.cfg()
	structure := effectiveInvitationStructure(cfg)
	stream := len(set.StreamSourse) > 0
	format := cfg.Rules.StandardFormat
	embedColor := ColorDefault

	if set.IsFinals {
		format = cfg.Rules.FinalsFormat
		embedColor = ColorFinal
	}
	if stream {
		embedColor = ColorStream
	}

	title := ""
	description := ""
	if stream {
		title = fmt.Sprintf(local.StreamLobbyMessage.Title, set.TournamentName)
		description = local.StreamLobbyMessage.Description
	} else {
		title = fmt.Sprintf(local.InviteMessage.Title, set.TournamentName)
		description = local.InviteMessage.Description
	}

	rawID := opponent.MessengerID
	login := opponent.MessengerLogin
	var discordDisplay string
	if len(rawID) == 5 && len(login) == 0 {
		discordDisplay = local.ErrorMessage.NoData
	} else if len(rawID) > 0 && rawID != "000000000000000000" && rawID != "N/D" {
		discordDisplay = fmt.Sprintf("<@%v>", rawID)
	} else if len(login) > 3 {
		discordDisplay = login
	} else {
		discordDisplay = local.ErrorMessage.NoData
	}

	fields := s.buildDiscordFields(opponent, set, cfg, structure, local, format, stream, discordDisplay)
	message := msgEmbed(title, fields, embedColor, cfg, true)
	message.Description = description
	return message, nil
}
func (s *DiscordSender) btnSupport(donName, donURL, donEmoji string, declineToken string, declineLabel string) []discordgo.MessageComponent {
	buttons := []discordgo.MessageComponent{
		discordgo.Button{
			Label: "GitHub",
			Style: discordgo.LinkButton,
			URL:   "https://github.com/DreamerVulpi/tourney-helper",
			Emoji: &discordgo.ComponentEmoji{Name: "📦"},
		},
		discordgo.Button{
			Label: donName,
			Style: discordgo.LinkButton,
			URL:   donURL,
			Emoji: &discordgo.ComponentEmoji{Name: donEmoji},
		},
	}
	if declineToken != "" {
		buttons = append(buttons, discordgo.Button{
			Label:    declineLabel,
			Style:    discordgo.DangerButton,
			CustomID: "decline:" + declineToken,
		})
	}
	return []discordgo.MessageComponent{
		discordgo.ActionsRow{Components: buttons},
	}
}

func (s *DiscordSender) msgInvite(targetID string, set entitySender.SetData, discordLocale string) (*discordgo.MessageEmbed, entityLocale.Lang, entitySender.Participant) {
	var recipient entitySender.Participant
	var opponent entitySender.Participant
	var sidePrefix string

	switch targetID {
	case set.ContactPlayer1.MessengerID:
		recipient = set.ContactPlayer1
		opponent = set.ContactPlayer2
		sidePrefix = "[P1] "
	case set.ContactPlayer2.MessengerID:
		recipient = set.ContactPlayer2
		opponent = set.ContactPlayer1
		sidePrefix = "[P2] "
	default:
		recipient = set.ContactPlayer1
		opponent = set.ContactPlayer2
		sidePrefix = "[DEBUG] "
	}

	var local entityLocale.Lang

	if discordLocale == "" || discordLocale == "N/D" {
		local = s.defaultLocale
	} else {
		localeTarget, errL := s.reconizeLocale(discordLocale)
		if errL != nil {
			local = s.defaultLocale
		} else {
			local = localeTarget
		}
	}

	message, err := s.prepareMsgSetData(opponent, set, local)
	if err != nil {
		logger.Log(entityLogger.Error, fmt.Sprintf("Can't prepare Discord message: %v\n", err.Error()))

		if s.params.debugChannelID != "" {
			s.logMsgToDiscord(false, err.Error(), set, local, recipient.GameNickname)
		}
		return &discordgo.MessageEmbed{}, entityLocale.En, entitySender.Participant{}
	}

	if set.IsTest {
		message.Title = sidePrefix + message.Title
	}

	return message, local, recipient
}

func (_ *Handler) typeLocale(language string) entityLocale.Lang {
	var local entityLocale.Lang
	switch language {
	case "Russian":
		local = entityLocale.Ru
	case "ru":
		local = entityLocale.Ru
	default:
		local = entityLocale.En
	}
	return local
}

func msgEmbed(title string, fields []*discordgo.MessageEmbedField, color int, cfg config.NotificationSystem, showLogo bool) *discordgo.MessageEmbed {
	defaultLogo := "https://raw.githubusercontent.com/DreamerVulpi/tourney-helper/main/branding/icons/256.png"

	var urlToLogo string
	if len(cfg.Logo.Img) != 0 {
		urlToLogo = cfg.Logo.Img
	} else {
		urlToLogo = defaultLogo
	}

	embed := &discordgo.MessageEmbed{
		Title: title,
		Color: color,
		Author: &discordgo.MessageEmbedAuthor{
			IconURL: defaultLogo,
			URL:     "https://github.com/DreamerVulpi/tourney-helper",
			Name:    "TourneyHelper",
		},
		Fields:    fields,
		Timestamp: time.Now().Format(time.RFC3339),
		Footer: &discordgo.MessageEmbedFooter{
			Text:    "by DreamerVulpi | https://www.twitch.tv/dreamervulpi",
			IconURL: defaultLogo,
		},
	}

	if showLogo {
		embed.Thumbnail = &discordgo.MessageEmbedThumbnail{URL: urlToLogo}
	}

	return embed
}

func (s *DiscordSender) logMsgToDiscord(success bool, errStr string, set entitySender.SetData, local entityLocale.Lang, gameNickname string) {
	var logFields []*discordgo.MessageEmbedField
	var color int

	var state string
	if success {
		color = ColorSuccess
		state = local.LogMessage.SuccessfulMsgHeader
	} else {
		color = ColorError
		state = local.LogMessage.FailMsgHeader
	}

	logFields = []*discordgo.MessageEmbedField{
		{Name: fmt.Sprintf(local.LogMessage.SuccesfullSendedMsg, state), Value: "\u200B"},
		{Name: fmt.Sprintf("Set #%v ", set.SetID), Value: fmt.Sprintf("%v vs %v", set.ContactPlayer1.GameNickname, set.ContactPlayer2.GameNickname)},
	}

	if !success {
		logFields = append(logFields, &discordgo.MessageEmbedField{
			Name: fmt.Sprintf(local.LogMessage.FailedSentMsg, gameNickname, errStr), Value: "\u200B",
		})
	}

	logEmbed := msgEmbed(fmt.Sprintf(local.LogMessage.Title, set.TournamentName), logFields, color, s.cfg(), true)
	_, err := s.session.ChannelMessageSendComplex(s.params.debugChannelID, &discordgo.MessageSend{
		Embed: logEmbed,
		Components: s.btnSupport(
			local.DonateField.Name,
			local.DonateField.URL,
			local.DonateField.Emoji,
			"",
			"",
		),
	})
	if err != nil {
		log.Printf("logToDiscord | error sending to debug channel: %v", err)
	}
}
