package telegram

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	config "github.com/dreamervulpi/tourney-helper/config"
	entityLocale "github.com/dreamervulpi/tourney-helper/internal/entity/locale/bot"
	entityRateLimiter "github.com/dreamervulpi/tourney-helper/internal/entity/rateLimiter"
	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
	entityTelegram "github.com/dreamervulpi/tourney-helper/internal/entity/telegram"
	infraTelegram "github.com/dreamervulpi/tourney-helper/internal/infrastructure/telegram"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/bot/common"
	usecaseMetrics "github.com/dreamervulpi/tourney-helper/internal/usecase/metrics"
	usecaseRateLimiter "github.com/dreamervulpi/tourney-helper/internal/usecase/rateLimiter"
	usecaseSender "github.com/dreamervulpi/tourney-helper/internal/usecase/sender"
)

type senderParams struct {
	chatID            string
	debugChannelID    string
	defaultLocale     entityLocale.Lang
	defaultLocaleCode string
}

type TelegramSender struct {
	client  *infraTelegram.Client
	params  senderParams
	Runtime *usecaseSender.RuntimeConfig
	Metrics *usecaseMetrics.Collector
	Limiter *usecaseRateLimiter.RateLimiter
	Gate    *Gate
}

func (s *TelegramSender) GetPlatformMessengerName() string {
	return "Telegram"
}

func (s *TelegramSender) IsLogChannelEnabled() bool {
	return s.params.debugChannelID != ""
}

func (s *TelegramSender) cfg() config.NotificationSystem {
	if s.Runtime != nil {
		return s.Runtime.Get()
	}
	return config.NotificationSystem{}
}

func (s *TelegramSender) locale(lang string) entityLocale.Lang {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "ru":
		return entityLocale.Ru
	case "en":
		return entityLocale.En
	default:
		return s.params.defaultLocale
	}
}

func (s *TelegramSender) CreateDMChannel(ctx context.Context, platformID string) (*string, error) {
	id := platformID
	return &id, nil
}

func (s *TelegramSender) GetParticipantLocale(ctx context.Context, messengerID string) (string, error) {
	if s.params.defaultLocaleCode != "" {
		return s.params.defaultLocaleCode, nil
	}
	return "en", nil
}

func (s *TelegramSender) FindContactOfParticipant(ctx context.Context, p entitySender.Participant) (entitySender.Participant, error) {
	p.MessengerName = s.GetPlatformMessengerName()
	if p.MessengerID == "" || p.MessengerID == "N/D" {
		return p, fmt.Errorf("telegram | participant is not linked to Telegram")
	}
	return p, nil
}

func (s *TelegramSender) pickParticipants(set entitySender.SetData, targetID string) (entitySender.Participant, entitySender.Participant) {
	switch targetID {
	case set.ContactPlayer1.MessengerID:
		return set.ContactPlayer1, set.ContactPlayer2
	case set.ContactPlayer2.MessengerID:
		return set.ContactPlayer2, set.ContactPlayer1
	default:
		return set.ContactPlayer1, set.ContactPlayer2
	}
}

func escapeHTML(value string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&#39;",
	)
	return replacer.Replace(value)
}

func stripMarkdown(value string) string {
	return strings.NewReplacer("**", "", "*", "", "`", "").Replace(value)
}

func cleanText(value string) string {
	return escapeHTML(stripMarkdown(value))
}

func label(value string) string {
	return "<b>" + cleanText(value) + "</b>"
}

func codeValue(value string) string {
	return "<code>" + escapeHTML(value) + "</code>"
}

func linkValue(url string, fallback string) string {
	if strings.TrimSpace(url) == "" {
		return escapeHTML(fallback)
	}
	return `<a href="` + escapeHTML(url) + `">` + escapeHTML(url) + `</a>`
}

func telegramContactValue(opponent entitySender.Participant, noData string) string {
	login := strings.TrimSpace(opponent.MessengerLogin)
	if login != "" && login != "N/D" {
		if !strings.HasPrefix(login, "@") {
			login = "@" + login
		}
		return escapeHTML(login)
	}

	id := strings.TrimSpace(opponent.MessengerID)
	if id != "" && id != "N/D" {
		return escapeHTML(id)
	}

	return escapeHTML(noData)
}

func (s *TelegramSender) buildInvite(
	recipient, opponent entitySender.Participant,
	set entitySender.SetData,
	local entityLocale.Lang,
	sidePrefix string,
) (string, *entityTelegram.InlineKeyboardMarkup) {
	_ = recipient
	cfg := s.cfg()
	noData := local.ErrorMessage.NoData

	format := cfg.Rules.StandardFormat
	if set.IsFinals {
		format = cfg.Rules.FinalsFormat
	}

	title := fmt.Sprintf(local.InviteMessage.Title, set.TournamentName)
	description := local.InviteMessage.Description

	lines := []string{}
	if sidePrefix != "" {
		lines = append(lines, escapeHTML(strings.TrimSpace(sidePrefix)))
	}
	lines = append(lines, "<b>"+cleanText(title)+"</b>")
	if description != "" {
		lines = append(lines, "<i>"+cleanText(description)+"</i>")
	}
	lines = append(lines, "")

	if len(set.StreamSourse) == 0 {
		lines = append(lines,
			label(local.InviteMessage.MessageHeader),
			label(local.InviteMessage.Nickname)+": "+codeValue(noDataIfEmpty(opponent.GameNickname, noData)),
			label(local.InviteMessage.GameID)+": "+codeValue(noDataIfEmpty(opponent.GameID, noData)),
			label(local.InviteMessage.Telegram)+": "+telegramContactValue(opponent, noData),
			label(local.InviteMessage.CheckIn)+": "+linkValue(set.FullInviteLink, noData),
			"",
			label(local.InviteMessage.SettingsHeader),
			label(local.InviteMessage.StandardFormat)+": "+cleanText(common.FormatDisplay(local, string(format))),
			label(local.InviteMessage.Stage)+": "+cleanText(common.FieldStage(local, cfg.Rules.Stage)),
			label(local.InviteMessage.Rounds)+": "+escapeHTML(fmt.Sprintf("%v", cfg.Rules.Rounds)),
			label(local.InviteMessage.Duration)+": "+cleanText(fmt.Sprintf(local.InviteMessage.DurationCount, cfg.Rules.Duration)),
			label(local.InviteMessage.Crossplatform)+": "+cleanText(common.FieldCrossplay(local, cfg.Stream.Crossplatform)),
		)
	} else {
		var stream string
		if set.StreamSourse == "TWITCH" {
			stream = "https://www.twitch.tv/" + set.StreamName
		}
		if set.StreamSourse == "YOUTUBE" {
			stream = "https://www.youtube.com/@" + set.StreamName
		}

		lines = append(lines,
			label(local.StreamLobbyMessage.YourOpponent)+": "+escapeHTML(noDataIfEmpty(opponent.GameNickname, noData)),
			label(local.StreamLobbyMessage.StreamLink)+": "+linkValue(stream, noData),
			label(local.StreamLobbyMessage.MessageHeader)+": "+linkValue(set.FullInviteLink, noData),
			"",
			label(local.StreamLobbyMessage.ParamsHeader),
			label(local.InviteMessage.StandardFormat)+": "+cleanText(common.FormatDisplay(local, string(format))),
			label(local.StreamLobbyMessage.Area)+": "+cleanText(common.FieldArea(local, cfg.Stream.Area)),
			label(local.StreamLobbyMessage.Language)+": "+cleanText(common.FieldLanguage(local, cfg.Stream.Language)),
			label(local.StreamLobbyMessage.TypeConnection)+": "+cleanText(common.FieldConnection(local, cfg.Stream.Conn)),
			label(local.StreamLobbyMessage.Crossplatform)+": "+cleanText(common.FieldCrossplay(local, cfg.Stream.Crossplatform)),
			label(local.StreamLobbyMessage.Passcode)+": "+cleanText(fmt.Sprintf(local.StreamLobbyMessage.PasscodeTemplate, cfg.Stream.Passcode)),
		)

		if strings.TrimSpace(cfg.Stream.LinkToLobby) != "" {
			lines = append(lines, label(local.StreamLobbyMessage.LinkToLobby)+": "+linkValue(cfg.Stream.LinkToLobby, noData))
		}
	}

	lines = append(lines, "", `<i>by DreamerVulpi | <a href="https://www.twitch.tv/dreamervulpi">Twitch</a> | <a href="https://github.com/DreamerVulpi/tourney-helper">TourneyHelper</a></i>`)

	buttons := []entityTelegram.InlineKeyboardButton{
		{Text: "📦 GitHub", URL: "https://github.com/DreamerVulpi/tourney-helper"},
		{Text: "💸 " + stripMarkdown(local.DonateField.Name), URL: local.DonateField.URL},
	}

	keyboard := &entityTelegram.InlineKeyboardMarkup{
		InlineKeyboard: [][]entityTelegram.InlineKeyboardButton{buttons},
	}

	return strings.Join(lines, "\n"), keyboard
}

func noDataIfEmpty(value string, fallback string) string {
	if strings.TrimSpace(value) == "" || value == "N/D" {
		return fallback
	}
	return value
}

func (s *TelegramSender) SendMessage(
	ctx context.Context,
	targetID string,
	dmChannelID *string,
	set entitySender.SetData,
) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if targetID == "" || targetID == "N/D" || targetID == "0" {
		return "", fmt.Errorf("telegram | target chat id is empty")
	}

	if s.Gate != nil {
		if err := s.Gate.WaitBackoff(ctx); err != nil {
			return "", err
		}
	}

	if s.Limiter != nil {
		operation := entityRateLimiter.Operation{
			Type:     entityRateLimiter.OperationRequest,
			Priority: entityRateLimiter.PriorityHigh,
			Cost:     1,
		}
		if err := s.Limiter.Wait(ctx, operation); err != nil {
			return "", err
		}
		// The request is accounted in metrics after it completes; release the
		// reservation so the limiter does not count it twice.
		defer s.Limiter.Release(operation)
	}

	// Reserve the per-chat slot after the global limiter, so a limiter wait
	// cannot accidentally create a burst of messages in the same chat.
	if s.Gate != nil {
		if err := s.Gate.WaitChat(ctx, targetID); err != nil {
			return "", err
		}
		// A 429 may have arrived while we were waiting on the global limiter.
		if err := s.Gate.WaitBackoff(ctx); err != nil {
			return "", err
		}
	}

	recipient, opponent := s.pickParticipants(set, targetID)
	local := s.locale(recipient.Locale)

	sidePrefix := ""
	if set.IsTest {
		switch targetID {
		case set.ContactPlayer1.MessengerID:
			sidePrefix = "[P1] "
		case set.ContactPlayer2.MessengerID:
			sidePrefix = "[P2] "
		default:
			sidePrefix = "[DEBUG] "
		}
	}

	text, keyboard := s.buildInvite(recipient, opponent, set, local, sidePrefix)

	start := time.Now()
	_, err := s.client.SendMessageHTML(ctx, targetID, text, keyboard)
	if s.Metrics != nil {
		s.Metrics.RecordAPIRequest(err, time.Since(start))
		s.Metrics.RecordMessageSend(err, time.Since(start))
	}
	if err == nil {
		return targetID, nil
	}

	var apiErr *infraTelegram.APIError
	if errors.As(err, &apiErr) && apiErr.Code == 429 {
		retrySeconds := apiErr.RetryAfter
		if retrySeconds <= 0 {
			retrySeconds = defaultRetryAfterSeconds
		}
		if s.Gate != nil {
			s.Gate.SetBackoff(time.Duration(retrySeconds) * time.Second)
		}
		count := 0
		interval := time.Duration(0)
		debug := false
		if s.Gate != nil {
			count = s.Gate.ChatCount(targetID)
			interval = s.Gate.ChatInterval
			debug = s.Gate.DebugMode
		}
		log.Printf("telegram | 429 for chat %s: retry_after=%ds count/min=%d interval=%v debug=%v (all Telegram sends paused)", targetID, retrySeconds, count, interval, debug)
	}

	return "", fmt.Errorf("telegram | send message to %s: %w", targetID, err)
}
