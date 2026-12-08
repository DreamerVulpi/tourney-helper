package discord

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/dreamervulpi/tourney-helper/config"
	entityLocale "github.com/dreamervulpi/tourney-helper/internal/entity/locale/bot"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	entityRateLimiter "github.com/dreamervulpi/tourney-helper/internal/entity/rateLimiter"
	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/metrics"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/rateLimiter"
	usecaseSender "github.com/dreamervulpi/tourney-helper/internal/usecase/sender"
)

type DiscordSender struct {
	session       *discordgo.Session
	params        params
	Runtime       *usecaseSender.RuntimeConfig
	defaultLocale entityLocale.Lang
	Metrics       *metrics.Collector
	Limiter       *rateLimiter.RateLimiter
	searchLimiter chan struct{}
	saveLocale    func(ctx context.Context, gameNickname string, locale string) error

	localeMu    sync.Mutex
	localeCache map[string]string
}

func (s *DiscordSender) waitRequest(ctx context.Context) (func(), error) {
	if s.Limiter == nil {
		return func() {}, nil
	}
	operation := entityRateLimiter.Operation{
		Type:     entityRateLimiter.OperationRequest,
		Priority: entityRateLimiter.PriorityHigh,
		Cost:     1,
	}
	if err := s.Limiter.Wait(ctx, operation); err != nil {
		return nil, err
	}
	return func() { s.Limiter.Release(operation) }, nil
}

func (s *DiscordSender) GetPlatformMessengerName() string {
	return "Discord"
}

func (s *DiscordSender) cfg() config.NotificationSystem {
	if s.Runtime != nil {
		return s.Runtime.Get()
	}
	return s.params.tournament
}

func recipientLocale(targetID string, set entitySender.SetData) string {
	if set.ContactPlayer1.MessengerID == targetID {
		return set.ContactPlayer1.Locale
	}
	if set.ContactPlayer2.MessengerID == targetID {
		return set.ContactPlayer2.Locale
	}
	return ""
}

func (s *DiscordSender) IsLogChannelEnabled() bool {
	return s.params.debugChannelID != ""
}

func (h *Handler) StartSendMessages() {
	h.mtx.Lock()

	if h.cancel != nil {
		h.cancel()
	}

	ctx, cancel := context.WithCancel(context.Background())
	h.cancel = cancel
	h.mtx.Unlock()

	defer func() {
		cancel()
		h.mtx.Lock()
		h.cancel = nil
		h.mtx.Unlock()
	}()

	if err := h.Ns.Run(ctx); err != nil {
		log.Printf("sendingMessages | process failed: %v", err)
	}
}

func (s *DiscordSender) CreateDMChannel(ctx context.Context, messengerId string) (*string, error) {
	release, err := s.waitRequest(ctx)
	if err != nil {
		return nil, err
	}
	defer release()

	start := time.Now()
	channel, err := s.session.UserChannelCreate(messengerId)
	if err != nil {
		s.Metrics.RecordAPIRequest(err, time.Since(start))
		return nil, fmt.Errorf("SendNotification | error creating channel for %s: %w", messengerId, err)
	}
	s.Metrics.RecordAPIRequest(err, time.Since(start))
	return &channel.ID, nil
}

func (s *DiscordSender) SendMessage(ctx context.Context, targetID string, dmChannelID *string, set entitySender.SetData) (channelId string, err error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	if targetID == "" || targetID == "N/D" || len(targetID) == 0 || targetID == "0" {
		return "", fmt.Errorf("SendNotification | targetID is empty")
	}

	timeMsg := time.Now()

	var channelID string
	if dmChannelID != nil && *dmChannelID != "" {
		channelID = *dmChannelID
	} else {
		log.Printf("SendNotification | create channel for %s", targetID)
		channel, err := s.CreateDMChannel(ctx, targetID)
		if err != nil {
			return "", fmt.Errorf("SendNotification | error creating channel for %s: %w", targetID, err)
		}
		channelID = *channel
	}

	discordLocale := recipientLocale(targetID, set)
	if discordLocale == "" || discordLocale == "N/D" {
		cachedLocale, errLocale := s.getMemberLocale(ctx, targetID)
		if errLocale != nil {
			logger.Log(entityLogger.Debug, fmt.Sprintf("failed to get Discord locale: %v", errLocale))
			discordLocale = ""
		} else {
			discordLocale = cachedLocale
		}
	}

	message, local, recipient := s.msgInvite(targetID, set, discordLocale)

	if !set.IsTest && discordLocale != "" && discordLocale != "N/D" {
		if s.saveLocale != nil {
			if err := s.saveLocale(ctx, recipient.GameNickname, discordLocale); err != nil {
				logger.Log(entityLogger.Debug, fmt.Sprintf("failed to save Discord locale for %s: %v", recipient.GameNickname, err))
			}
		}
	}

	release, err := s.waitRequest(ctx)
	if err != nil {
		return "", err
	}
	defer release()

	_, err = s.session.ChannelMessageSendComplex(channelID, &discordgo.MessageSend{
		Embed: message,
		Components: s.btnSupport(
			local.DonateField.Name,
			local.DonateField.URL,
			local.DonateField.Emoji,
			set.DeclineToken,
			local.InviteMessage.DeclineButton,
		),
	})
	if err != nil {
		logger.Log(entityLogger.Error, fmt.Sprintf("NotificationSystem | Can't sent message (targetID: %v): %v\n", targetID, err.Error()))
		if s.params.debugChannelID != "" {
			s.logMsgToDiscord(false, err.Error(), set, local, recipient.GameNickname)
		}
		s.Metrics.RecordMessageSend(err, time.Since(timeMsg))
		return "", err
	}
	s.Metrics.RecordMessageSend(nil, time.Since(timeMsg))

	if s.params.debugChannelID != "" {
		s.logMsgToDiscord(true, "", set, local, recipient.GameNickname)
	}
	return channelID, nil
}

func (s *DiscordSender) cleanDiscordLogin(login string) string {
	res := strings.ReplaceAll(login, "@", "")
	if strings.Contains(res, "#") {
		return strings.Split(res, "#")[0]
	}
	return res
}

func (s *DiscordSender) getLocale(roles []string) string {
	for _, roleID := range roles {
		switch roleID {
		case s.params.rolesIdList.Ru:
			return "ru"
		case s.params.rolesIdList.En:
			return "en"
		}
	}
	return ""
}

func (s *DiscordSender) FindContactOfParticipant(ctx context.Context, p entitySender.Participant) (entitySender.Participant, error) {
	if err := ctx.Err(); err != nil {
		return entitySender.Participant{}, err
	}

	cleanNickname := s.cleanDiscordLogin(p.MessengerLogin)
	currentData := entitySender.Participant{
		MessengerID:             "",
		MessengerLogin:          cleanNickname,
		MessengerName:           s.GetPlatformMessengerName(),
		GameName:                p.GameName,
		TournamentPlatformName:  p.TournamentPlatformName,
		TournamentPlatformID:    p.TournamentPlatformID,
		TournamentPlatformLogin: p.TournamentPlatformLogin,
		GameNickname:            p.GameNickname,
		GameID:                  p.GameID,
		Locale:                  "",
		IsFound:                 false,
	}

	if p.MessengerLogin == "" || p.MessengerLogin == "N/D" {
		return currentData, fmt.Errorf("findContact | member %s not founded in guild (server)\n", p.GameNickname)
	}

	release, err := s.waitRequest(ctx)
	if err != nil {
		return currentData, err
	}
	defer release()

	start := time.Now()
	members, err := s.session.GuildMembersSearch(s.params.guildID, cleanNickname, 1)
	if err != nil {
		s.Metrics.RecordAPIRequest(err, time.Since(start))
		return currentData, fmt.Errorf("findContact | member %s not found in guild (server): %w\n", cleanNickname, err)
	}

	if len(members) != 1 {
		s.Metrics.RecordAPIRequest(err, time.Since(start))
		return currentData, fmt.Errorf("findContact | member %s not found in guild (server)\n", cleanNickname)
	}
	s.Metrics.RecordAPIRequest(err, time.Since(start))
	targetMember := members[0]
	return entitySender.Participant{
		MessengerID:             targetMember.User.ID,
		MessengerLogin:          cleanNickname,
		MessengerName:           s.GetPlatformMessengerName(),
		GameName:                p.GameName,
		TournamentPlatformName:  p.TournamentPlatformName,
		TournamentPlatformID:    p.TournamentPlatformID,
		TournamentPlatformLogin: p.TournamentPlatformLogin,
		GameNickname:            p.GameNickname,
		GameID:                  p.GameID,
		Locale:                  s.getLocale(targetMember.Roles),
		IsFound:                 true,
	}, nil
}

func (s *DiscordSender) GetParticipantLocale(ctx context.Context, messengerID string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	member, err := s.session.GuildMember(s.params.guildID, messengerID)
	if err != nil {
		return "", fmt.Errorf("getParticipantLocale | failed to get Discord member %s: %w", messengerID, err)
	}
	return s.getLocale(member.Roles), nil
}
