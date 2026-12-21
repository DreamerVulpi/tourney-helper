package discord

import (
	"fmt"
	"strings"

	"github.com/bwmarrin/discordgo"
	"github.com/dreamervulpi/tourney-helper/config"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
)

func (h *Handler) commands() []*discordgo.ApplicationCommand {
	dmPermission := false

	return []*discordgo.ApplicationCommand{
		{
			Name:        "contact",
			Description: "Retrieve a player's contact information from the TourneyHelper database",
			NameLocalizations: &map[discordgo.Locale]string{
				discordgo.Russian: "контакт",
			},
			DescriptionLocalizations: &map[discordgo.Locale]string{
				discordgo.Russian: "Получить контакт игрока из базы данных TourneyHelper",
			},
			DMPermission: &dmPermission,
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "nickname",
					Description: "Player nickname (case-insensitive)",
					Required:    true,
					NameLocalizations: map[discordgo.Locale]string{
						discordgo.Russian: "никнейм",
					},
					DescriptionLocalizations: map[discordgo.Locale]string{
						discordgo.Russian: "Никнейм игрока (регистр символов не важен)",
					},
				},
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "game",
					Description: "Select the game",
					Required:    true, // Делаем обязательным, чтобы не путать фильтры
					NameLocalizations: map[discordgo.Locale]string{
						discordgo.Russian: "игра",
					},
					DescriptionLocalizations: map[discordgo.Locale]string{
						discordgo.Russian: "Выберите дисциплину (игру)",
					},
					Choices: []*discordgo.ApplicationCommandOptionChoice{
						{
							Name:  "Tekken 8",
							Value: "Tekken8",
							NameLocalizations: map[discordgo.Locale]string{
								discordgo.Russian: "Tеккен 8",
							},
						},
						{
							Name:  "Street Fighter 6",
							Value: "SF6",
							NameLocalizations: map[discordgo.Locale]string{
								discordgo.Russian: "Street Fighter 6",
							},
						},
					},
				},
			},
		},
	}
}

func (h *Handler) InitCommands(
	appID string,
	session *discordgo.Session,
	tournament *config.NotificationSystem,
	botCred *config.ClientCredentials,
) ([]*discordgo.ApplicationCommand, error) {
	if session.State == nil || session.State.Application == nil {
		return nil, fmt.Errorf(
			"InitCommands: session application state is not ready (is the session opened?)",
		)
	}
	if session.State.Application.ID != appID {
		return nil, fmt.Errorf(
			"InitCommands: appID %q does not match session application %q "+
				"(check that you pass botCred.ClientID, not tourneyCred.ClientID)",
			appID, session.State.Application.ID,
		)
	}
	commandHandlers := make(map[string]func(i *discordgo.InteractionCreate))
	commandHandlers["contact"] = h.viewContact

	if err := h.createTourneyRole(session); err != nil {
		return nil, err
	}

	session.AddHandler(func(
		s *discordgo.Session,
		i *discordgo.InteractionCreate,
	) {
		switch i.Type {
		case discordgo.InteractionApplicationCommand:
			if h, ok := commandHandlers[i.ApplicationCommandData().Name]; ok {
				h(i)
			}
		case discordgo.InteractionMessageComponent:
			customID := i.MessageComponentData().CustomID
			if strings.HasPrefix(customID, "decline:") {
				h.handleDeclineComponent(i, strings.TrimPrefix(customID, "decline:"))
			}
		}
	})

	logger.Log(entityLogger.Info, "Discord: adding commands...")
	commands := h.commands()
	registeredCommands := make([]*discordgo.ApplicationCommand, len(commands))
	for i, command := range commands {
		cmd, err := session.ApplicationCommandCreate(appID, botCred.GuildID, command)
		if err != nil {
			logger.Log(entityLogger.Error,
				fmt.Sprintf("can't create '%v' command: %v\n", command.Name, err))
		}
		logger.Log(entityLogger.Info,
			fmt.Sprintf("Discord: Success added command - %v\n", command.Name))
		registeredCommands[i] = cmd
	}

	return registeredCommands, nil
}
