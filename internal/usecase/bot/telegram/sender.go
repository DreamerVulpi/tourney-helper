package telegram

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode/utf8"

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

func escapeMarkdownV2(value string) string {
	replacer := strings.NewReplacer(
		"\\", "\\\\",
		"_", "\\_",
		"*", "\\*",
		"[", "\\[",
		"]", "\\]",
		"(", "\\(",
		")", "\\)",
		"~", "\\~",
		"`", "\\`",
		">", "\\>",
		"#", "\\#",
		"+", "\\+",
		"-", "\\-",
		"=", "\\=",
		"|", "\\|",
		"{", "\\{",
		"}", "\\}",
		".", "\\.",
		"!", "\\!",
	)
	return replacer.Replace(value)
}

func escapeMarkdownV2Code(value string) string {
	return strings.NewReplacer("\\", "\\\\", "`", "\\`").Replace(value)
}

func escapeMarkdownV2URL(value string) string {
	return strings.NewReplacer("\\", "\\\\", ")", "\\)").Replace(value)
}

func stripDiscordMarkdown(value string) string {
	return strings.NewReplacer("**", "", "*", "", "`", "").Replace(value)
}

func localizedText(value string) string {
	return escapeMarkdownV2(stripDiscordMarkdown(value))
}

func label(value string) string {
	return "*" + localizedText(value) + "*"
}

func italic(value string) string {
	return "_" + localizedText(value) + "_"
}

func codeValue(value string) string {
	return "`" + escapeMarkdownV2Code(value) + "`"
}

func linkText(text string, url string) string {
	return "[" + escapeMarkdownV2(text) + "](" + escapeMarkdownV2URL(url) + ")"
}

func linkValue(url string, fallback string) string {
	if strings.TrimSpace(url) == "" {
		return escapeMarkdownV2(fallback)
	}
	return linkText(url, url)
}

func telegramContactValue(opponent entitySender.Participant, noData string) string {
	login := strings.TrimSpace(opponent.MessengerLogin)
	if login != "" && login != "N/D" {
		if !strings.HasPrefix(login, "@") {
			login = "@" + login
		}
		return escapeMarkdownV2(login)
	}

	id := strings.TrimSpace(opponent.MessengerID)
	if id != "" && id != "N/D" {
		return escapeMarkdownV2(id)
	}

	return escapeMarkdownV2(noData)
}

const defaultTelegramLogo = "https://raw.githubusercontent.com/DreamerVulpi/tourney-helper/main/branding/icons/256.png"

func effectiveTelegramInvitationStructure(cfg config.NotificationSystem) config.InvitationStructure {
	structure := cfg.InvitationStructure
	structure.EnsureInvitationStructure()
	return structure
}

func telegramSectionHeader(sectionID string, stream bool, local entityLocale.Lang) string {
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

func buildTelegramField(
	id string,
	stream bool,
	opponent entitySender.Participant,
	set entitySender.SetData,
	cfg config.NotificationSystem,
	local entityLocale.Lang,
	format config.MatchFormat,
) (string, bool) {
	noData := local.ErrorMessage.NoData

	switch id {
	case "nickname":
		return label(local.InviteMessage.Nickname) + ": " + codeValue(noDataIfEmpty(opponent.GameNickname, noData)), true
	case "game_id":
		return label(local.InviteMessage.GameID) + ": " + codeValue(noDataIfEmpty(opponent.GameID, noData)), true
	case "messenger":
		return label(local.InviteMessage.Telegram) + ": " + telegramContactValue(opponent, noData), true
	case "checkin":
		name := local.InviteMessage.CheckIn
		if stream {
			name = local.StreamLobbyMessage.MessageHeader
		}
		return label(name) + ": " + linkValue(set.FullInviteLink, noData), true
	case "format":
		return label(local.InviteMessage.StandardFormat) + ": " + localizedText(common.FormatDisplay(local, string(format))), true
	case "stage":
		return label(local.InviteMessage.Stage) + ": " + localizedText(common.FieldStage(local, cfg.Rules.Stage)), true
	case "rounds":
		return label(local.InviteMessage.Rounds) + ": " + escapeMarkdownV2(fmt.Sprintf("%v", cfg.Rules.Rounds)), true
	case "duration":
		return label(local.InviteMessage.Duration) + ": " + localizedText(fmt.Sprintf(local.InviteMessage.DurationCount, cfg.Rules.Duration)), true
	case "crossplay":
		name := local.InviteMessage.Crossplatform
		if stream {
			name = local.StreamLobbyMessage.Crossplatform
		}
		return label(name) + ": " + localizedText(common.FieldCrossplay(local, cfg.Stream.Crossplatform)), true
	case "stream_link":
		var streamURL string
		if set.StreamSourse == "TWITCH" {
			streamURL = "https://www.twitch.tv/" + set.StreamName
		}
		if set.StreamSourse == "YOUTUBE" {
			streamURL = "https://www.youtube.com/@" + set.StreamName
		}
		return label(local.StreamLobbyMessage.StreamLink) + ": " + linkValue(streamURL, noData), true
	case "region":
		return label(local.StreamLobbyMessage.Area) + ": " + localizedText(common.FieldArea(local, cfg.Stream.Area)), true
	case "connection":
		return label(local.StreamLobbyMessage.TypeConnection) + ": " + localizedText(common.FieldConnection(local, cfg.Stream.Conn)), true
	case "crossplatform":
		return label(local.StreamLobbyMessage.Crossplatform) + ": " + localizedText(common.FieldCrossplay(local, cfg.Stream.Crossplatform)), true
	case "passcode":
		return label(local.StreamLobbyMessage.Passcode) + ": " + codeValue(cfg.Stream.Passcode), true
	case "lobby_link":
		if strings.TrimSpace(cfg.Stream.LinkToLobby) == "" {
			return "", false
		}
		return label(local.StreamLobbyMessage.LinkToLobby) + ": " + linkValue(cfg.Stream.LinkToLobby, noData), true
	default:
		return "", false
	}
}

func (s *TelegramSender) buildInvite(
	recipient, opponent entitySender.Participant,
	set entitySender.SetData,
	local entityLocale.Lang,
	sidePrefix string,
) (string, *entityTelegram.InlineKeyboardMarkup, string) {
	_ = recipient
	cfg := s.cfg()
	structure := effectiveTelegramInvitationStructure(cfg)
	stream := len(set.StreamSourse) > 0
	format := cfg.Rules.StandardFormat
	if set.IsFinals {
		format = cfg.Rules.FinalsFormat
	}

	lines := []string{}
	if sidePrefix != "" {
		lines = append(lines, escapeMarkdownV2(strings.TrimSpace(sidePrefix)))
	}

	title := local.InviteMessage.Title
	description := local.InviteMessage.Description
	if stream {
		title = local.StreamLobbyMessage.Title
		description = local.StreamLobbyMessage.Description
	}
	titleText := fmt.Sprintf(stripDiscordMarkdown(title), set.TournamentName)
	lines = append(lines, "*"+escapeMarkdownV2(titleText)+"*")
	if description != "" {
		lines = append(lines, italic(description))
	}
	lines = append(lines, "")

	for _, section := range structure.Sections {
		if !section.Visible {
			continue
		}
		variant := section.Normal
		if stream {
			variant = section.Stream
		}

		sectionLines := make([]string, 0, len(variant))
		for _, field := range variant {
			if !field.Visible {
				continue
			}
			if line, ok := buildTelegramField(field.ID, stream, opponent, set, cfg, local, format); ok {
				sectionLines = append(sectionLines, line)
			}
		}
		if len(sectionLines) == 0 {
			continue
		}
		if header := telegramSectionHeader(section.ID, stream, local); header != "" {
			lines = append(lines, label(header))
		}
		lines = append(lines, sectionLines...)
		lines = append(lines, "")
	}

	footer := "_" + escapeMarkdownV2("by DreamerVulpi | ") +
		linkText("Twitch", "https://www.twitch.tv/dreamervulpi") +
		escapeMarkdownV2(" | ") +
		linkText("TourneyHelper", "https://github.com/DreamerVulpi/tourney-helper") + "_"
	lines = append(lines, footer)

	buttons := []entityTelegram.InlineKeyboardButton{
		{Text: "💸 " + stripDiscordMarkdown(local.DonateField.Name), URL: local.DonateField.URL},
	}
	if set.DeclineToken != "" {
		buttons = append(buttons, entityTelegram.InlineKeyboardButton{
			Text:         stripDiscordMarkdown(local.InviteMessage.DeclineButton),
			CallbackData: "decline:" + set.DeclineToken,
		})
	}

	keyboard := &entityTelegram.InlineKeyboardMarkup{
		InlineKeyboard: [][]entityTelegram.InlineKeyboardButton{buttons},
	}

	photoURL := strings.TrimSpace(cfg.Logo.Img)
	if photoURL == "" {
		photoURL = defaultTelegramLogo
	}

	return strings.TrimSpace(strings.Join(lines, "\n")), keyboard, photoURL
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

	text, keyboard, photoURL := s.buildInvite(recipient, opponent, set, local, sidePrefix)

	usePhoto := photoURL != "" && utf8.RuneCountInString(text) <= 1024

	start := time.Now()
	var err error
	if usePhoto {
		_, err = s.client.SendPhotoMarkdown(ctx, targetID, photoURL, text, keyboard)
		if err != nil {
			var apiErr *infraTelegram.APIError
			if !errors.As(err, &apiErr) || apiErr.Code != 429 {
				log.Printf("telegram | sendPhoto failed for chat %s, falling back to text: %v", targetID, err)
				if s.Metrics != nil {
					s.Metrics.RecordAPIRequest(err, time.Since(start))
				}
				start = time.Now()
				_, err = s.client.SendMessageMarkdown(ctx, targetID, text, keyboard)
			}
		}
	} else {
		_, err = s.client.SendMessageMarkdown(ctx, targetID, text, keyboard)
	}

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
