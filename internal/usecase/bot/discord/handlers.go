package discord

import (
	"context"
	"log"

	"github.com/bwmarrin/discordgo"
)

func (h *Handler) viewContact(i *discordgo.InteractionCreate) {
	local := h.configResponseMsg(i.Locale.String())

	_ = h.session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	})
	go func() {
		embed, err := h.getContact(i, local)
		if err != nil {
			log.Println("getContact business logic error:", err)
			return
		}

		if len(embed) > 0 {
			if err := h.responseEmbedMsgFollowup(i, embed); err != nil {
				log.Println("viewContact response error:", err)
			}
		}
	}()
}

func (h *Handler) handleDeclineComponent(i *discordgo.InteractionCreate, token string) {
	local := h.configResponseMsg(i.Locale.String())
	text := local.invMsg.DeclineAccepted
	if h.Ns == nil || h.Ns.Declines == nil {
		text = local.invMsg.DeclineFailed
	} else if _, isDebug, err := h.Ns.Declines.RecordToken(context.Background(), token); err != nil {
		log.Println("discord decline:", err)
		text = local.invMsg.DeclineFailed
	} else if isDebug {
		text = local.invMsg.DeclineDebugAccepted
	}

	_ = h.session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: text,
			Flags:   1 << 6,
		},
	})
}
