package discord

import (
	"github.com/bwmarrin/discordgo"
	"github.com/dreamervulpi/tourney-helper/config"
)

// Response for instant command
// func (h *Handler) responseEmbedMsgImmediate(i *discordgo.InteractionCreate, embed []*discordgo.MessageEmbed) error {
// 	return h.session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
// 		Type: discordgo.InteractionResponseChannelMessageWithSource,
// 		Data: &discordgo.InteractionResponseData{
// 			Embeds: embed,
// 		},
// 	})
// }

// Response for heavy command using gorutines
func (h *Handler) responseEmbedMsgFollowup(i *discordgo.InteractionCreate, embed []*discordgo.MessageEmbed) error {
	_, err := h.session.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{
		Embeds: embed,
	})
	return err
}

func (h *Handler) configResponseMsg(language string) responseLocale {
	local := h.typeLocale(language)

	var stream config.StreamLobby
	if h.Runtime != nil {
		stream = h.Runtime.Get().Stream
	}

	var result responseLocale
	result.errorMsg = local.ErrorMessage
	result.vdMsg = local.ViewDataMessage
	result.invMsg = local.InviteMessage
	result.streamMsg = local.StreamLobbyMessage
	result.responseMsg = local.ResponseMessage
	result.contactMsg = local.ContactMessage

	rulesCrossplatform := local.InviteMessage.CrossplatformStatusTrue
	if !stream.Crossplatform {
		rulesCrossplatform = local.InviteMessage.CrossplatformStatusFalse
	}

	streamCrossplatform := local.StreamLobbyMessage.CrossplatformStatusTrue
	if !stream.Crossplatform {
		streamCrossplatform = local.StreamLobbyMessage.CrossplatformStatusFalse
	}

	result.area = fieldArea(local, stream.Area)
	result.conn = fieldConnection(local, stream.Conn)
	result.lang = fieldLanguage(local, stream.Language)
	result.crossplayLobby = streamCrossplatform
	result.crossplayRules = rulesCrossplatform

	return result
}
