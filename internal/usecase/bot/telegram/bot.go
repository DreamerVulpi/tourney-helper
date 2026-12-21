package telegram

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dreamervulpi/tourney-helper/config"
	"github.com/dreamervulpi/tourney-helper/internal/auth"
	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
	entityLocale "github.com/dreamervulpi/tourney-helper/internal/entity/locale/bot"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	entityRateLimiter "github.com/dreamervulpi/tourney-helper/internal/entity/rateLimiter"
	entityTelegram "github.com/dreamervulpi/tourney-helper/internal/entity/telegram"
	infraTelegram "github.com/dreamervulpi/tourney-helper/internal/infrastructure/telegram"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/dbManager"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
	usecaseMetrics "github.com/dreamervulpi/tourney-helper/internal/usecase/metrics"
	usecaseSender "github.com/dreamervulpi/tourney-helper/internal/usecase/sender"
)

type userStage int

const (
	stageNone userStage = iota
	stageNickname
	stageGameID
	stageTeamTag
)

type userState struct {
	stage     userStage
	nickname  string
	gameID    string
	updatedAt time.Time
}

const stateTTL = 15 * time.Minute

type Handler struct {
	Client  *infraTelegram.Client
	Ns      *usecaseSender.NotificationSystem
	Db      *dbManager.Database
	Runtime *usecaseSender.RuntimeConfig
	Metrics *usecaseMetrics.Collector
	Gate    *Gate

	// Announcement context, filled by the application before Start.
	TournamentName string
	DeepLinkCode   string
	DeepLinkSlug   string

	ReadyChan chan struct{}

	mtx           sync.Mutex
	cancel        context.CancelFunc
	wg            sync.WaitGroup
	cfgCache      config.ClientCredentials
	botUser       *entityTelegram.User
	defaultLocale entityLocale.Lang

	stateMu sync.Mutex
	states  map[int64]*userState
}

func (h *Handler) Ready() <-chan struct{} {
	return h.ReadyChan
}

func recognizeLocale(value string) entityLocale.Lang {
	switch localeCode(value) {
	case "ru":
		return entityLocale.Ru
	default:
		return entityLocale.En
	}
}

func localeCode(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "ru":
		return "ru"
	default:
		return "en"
	}
}

func (h *Handler) gameName() string {
	if h.Runtime != nil {
		return h.Runtime.Get().Game.Name
	}
	return ""
}

func (h *Handler) local(languageCode string) entityLocale.Lang {
	switch strings.ToLower(strings.TrimSpace(languageCode)) {
	case "ru":
		return entityLocale.Ru
	case "en":
		return entityLocale.En
	default:
		return h.defaultLocale
	}
}

func (h *Handler) getState(userID int64) *userState {
	h.stateMu.Lock()
	defer h.stateMu.Unlock()

	if h.states == nil {
		h.states = make(map[int64]*userState)
	}

	state, ok := h.states[userID]
	if !ok || time.Since(state.updatedAt) > stateTTL {
		state = &userState{stage: stageNone}
		h.states[userID] = state
	}
	state.updatedAt = time.Now()
	return state
}

func (h *Handler) resetState(userID int64) {
	h.stateMu.Lock()
	defer h.stateMu.Unlock()
	delete(h.states, userID)
}

func (h *Handler) sendControlMessage(ctx context.Context, chatID string, text string, keyboard *entityTelegram.InlineKeyboardMarkup) error {
	if h.Gate != nil {
		if err := h.Gate.WaitBackoff(ctx); err != nil {
			return err
		}
	}

	if h.Ns != nil && h.Ns.LimiterDeliveryMethod != nil {
		operation := entityRateLimiter.Operation{
			Type:     entityRateLimiter.OperationRequest,
			Priority: entityRateLimiter.PriorityHigh,
			Cost:     1,
		}
		if err := h.Ns.LimiterDeliveryMethod.Wait(ctx, operation); err != nil {
			return err
		}
		defer h.Ns.LimiterDeliveryMethod.Release(operation)
	}

	if h.Gate != nil {
		if err := h.Gate.WaitChat(ctx, chatID); err != nil {
			return err
		}
		if err := h.Gate.WaitBackoff(ctx); err != nil {
			return err
		}
	}

	start := time.Now()
	_, err := h.Client.SendMessage(ctx, chatID, text, keyboard)
	if h.Metrics != nil {
		h.Metrics.RecordAPIRequest(err, time.Since(start))
	}

	if err != nil {
		var apiErr *infraTelegram.APIError
		if errors.As(err, &apiErr) && apiErr.Code == 429 {
			retrySeconds := apiErr.RetryAfter
			if retrySeconds <= 0 {
				retrySeconds = defaultRetryAfterSeconds
			}
			if h.Gate != nil {
				h.Gate.SetBackoff(time.Duration(retrySeconds) * time.Second)
			}
			count := 0
			interval := time.Duration(0)
			debug := false
			if h.Gate != nil {
				count = h.Gate.ChatCount(chatID)
				interval = h.Gate.ChatInterval
				debug = h.Gate.DebugMode
			}
			logger.Log(entityLogger.Warning, fmt.Sprintf(
				"telegram | 429 for chat %s: retry_after=%ds count/min=%d interval=%v debug=%v (all Telegram sends paused)",
				chatID, retrySeconds, count, interval, debug,
			))
		}
	}

	return err
}
func (h *Handler) reply(ctx context.Context, chatID string, text string, keyboard *entityTelegram.InlineKeyboardMarkup) {
	if err := h.sendControlMessage(ctx, chatID, text, keyboard); err != nil {
		logger.Log(entityLogger.Error, fmt.Sprintf("telegram | send message to %s: %v", chatID, err))
	}
}

func announcementTarget(chatID, debugChannelID string, debug bool) string {
	if debug {
		return strings.TrimSpace(debugChannelID)
	}
	return strings.TrimSpace(chatID)
}

func buildAnnouncement(local entityLocale.Lang, name, username, code string, debug bool) (string, *entityTelegram.InlineKeyboardMarkup) {
	text := fmt.Sprintf(local.Telegram.AnnouncementTitle, name) + "\n\n" + local.Telegram.AnnouncementText
	if debug {
		if marker := strings.TrimSpace(local.Telegram.AnnouncementDebugLabel); marker != "" {
			text = marker + "\n\n" + text
		}
	}

	url := fmt.Sprintf("https://t.me/%s", username)
	if code = strings.TrimSpace(code); code != "" {
		url += "?start=" + code
	}

	keyboard := &entityTelegram.InlineKeyboardMarkup{
		InlineKeyboard: [][]entityTelegram.InlineKeyboardButton{
			{{Text: local.Telegram.OpenChatButton, URL: url}},
		},
	}
	return text, keyboard
}

func (h *Handler) sendAnnouncement(ctx context.Context, botCred config.ClientCredentials, debug bool) {
	if h.Client == nil || h.botUser == nil {
		return
	}
	target := announcementTarget(botCred.ChatID, botCred.DebugChannelID, debug)
	if target == "" {
		if debug {
			logger.Log(entityLogger.Info, "telegram | debug channel id is empty; debug announcement skipped")
		} else {
			logger.Log(entityLogger.Info, "telegram | group chat id is empty; announcement skipped")
		}
		return
	}
	username := strings.TrimSpace(h.botUser.Username)
	if username == "" {
		logger.Log(entityLogger.Error, "telegram | bot username is empty; cannot build deep link for announcement")
		return
	}

	local := h.defaultLocale
	name := tournamentDisplayName(h.TournamentName, h.DeepLinkSlug)

	text, keyboard := buildAnnouncement(local, name, username, h.DeepLinkCode, debug)
	if err := h.sendControlMessage(ctx, target, text, keyboard); err != nil {
		logger.Log(entityLogger.Error, fmt.Sprintf("telegram | announcement failed: %v", err))
		return
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("telegram | announcement sent to %s (debug=%v)", target, debug))
}

func tournamentDisplayName(name, slug string) string {
	name = strings.TrimSpace(name)
	if name != "" {
		return name
	}
	if slug = strings.TrimSpace(slug); slug != "" {
		return slug
	}
	return "Tournament"
}

func buildMailingStoppedAnnouncement(local entityLocale.Lang, name string, debug bool) string {
	text := fmt.Sprintf(local.Telegram.MailingStoppedText, name)
	if debug {
		if marker := strings.TrimSpace(local.Telegram.AnnouncementDebugLabel); marker != "" {
			text = marker + "\n\n" + text
		}
	}
	return text
}

func (h *Handler) NotifyMailingStopped(ctx context.Context) {
	if h == nil || h.Client == nil {
		return
	}

	h.mtx.Lock()
	botCred := h.cfgCache
	local := h.defaultLocale
	name := tournamentDisplayName(h.TournamentName, h.DeepLinkSlug)
	h.mtx.Unlock()

	debug := h.Gate != nil && h.Gate.DebugMode
	target := announcementTarget(botCred.ChatID, botCred.DebugChannelID, debug)
	if target == "" {
		if debug {
			logger.Log(entityLogger.Info, "telegram | debug channel id is empty; stop announcement skipped")
		} else {
			logger.Log(entityLogger.Info, "telegram | group chat id is empty; stop announcement skipped")
		}
		return
	}

	text := buildMailingStoppedAnnouncement(local, name, debug)
	if err := h.sendControlMessage(ctx, target, text, nil); err != nil {
		logger.Log(entityLogger.Error, fmt.Sprintf("telegram | stop announcement failed: %v", err))
		return
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("telegram | stop announcement sent to %s (debug=%v)", target, debug))
}

func (h *Handler) runUpdates(ctx context.Context) {
	var offset int64

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		updates, err := h.Client.GetUpdates(ctx, offset, 30)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			logger.Log(entityLogger.Error, fmt.Sprintf("telegram | getUpdates: %v", err))
			timer := time.NewTimer(time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
			continue
		}

		for _, update := range updates {
			if update.UpdateID >= offset {
				offset = update.UpdateID + 1
			}
			h.handleUpdate(ctx, update)
		}
	}
}

func (h *Handler) handleUpdate(ctx context.Context, update entityTelegram.Update) {
	if update.CallbackQuery != nil {
		h.syncParticipantLocale(ctx, &update.CallbackQuery.From)
		h.handleCallback(ctx, update.CallbackQuery)
		return
	}
	if update.Message != nil && update.Message.From != nil && !update.Message.From.IsBot {
		h.syncParticipantLocale(ctx, update.Message.From)
		h.handleMessage(ctx, update.Message)
	}
}

func (h *Handler) syncParticipantLocale(ctx context.Context, from *entityTelegram.User) {
	if h.Db == nil || from == nil || from.ID == 0 {
		return
	}
	if err := h.Db.UpdateTelegramLocale(ctx, from.ID, from.LanguageCode); err != nil {
		logger.Log(entityLogger.Debug, fmt.Sprintf("telegram | update participant locale: %v", err))
	}
}

func (h *Handler) telegramLogin(from *entityTelegram.User) string {
	login := strings.TrimSpace(from.Username)
	if login == "" {
		login = strings.TrimSpace(strings.Join([]string{from.FirstName, from.LastName}, " "))
	}
	if login == "" {
		login = strconv.FormatInt(from.ID, 10)
	}
	return login
}

func (h *Handler) registrationInput(from *entityTelegram.User) dbManager.TelegramRegistrationInput {
	return dbManager.TelegramRegistrationInput{
		TelegramUserID:  from.ID,
		TelegramLogin:   h.telegramLogin(from),
		TelegramName:    strings.TrimSpace(strings.Join([]string{from.FirstName, from.LastName}, " ")),
		LanguageCode:    from.LanguageCode,
		GameName:        h.gameName(),
		TournamentSlug:  h.DeepLinkSlug,
		TournamentTitle: h.TournamentName,
	}
}

func (h *Handler) chatID(m *entityTelegram.Message) string {
	return strconv.FormatInt(m.Chat.ID, 10)
}

func telegramCommand(text string) string {
	text = strings.TrimSpace(text)
	if text == "" || !strings.HasPrefix(text, "/") {
		return ""
	}
	if idx := strings.IndexAny(text, " \t\n"); idx >= 0 {
		text = text[:idx]
	}
	text = strings.ToLower(text)
	if at := strings.Index(text, "@"); at >= 0 {
		text = text[:at]
	}
	return text
}

func (h *Handler) handleMessage(ctx context.Context, message *entityTelegram.Message) {
	from := message.From
	chatID := h.chatID(message)
	text := strings.TrimSpace(message.Text)
	command := telegramCommand(text)
	local := h.local(from.LanguageCode)

	// /getId works in both private chats and groups. It is used to obtain the
	// group chat id for the Telegram integration configuration.
	if command == "/getid" {
		h.reply(ctx, chatID, fmt.Sprintf(local.Telegram.ChatIDMessage, message.Chat.ID), nil)
		return
	}

	if message.Chat.Type != "private" {
		return
	}

	if command == "/start" {
		h.handleStart(ctx, message)
		return
	}
	state := h.getState(from.ID)

	switch state.stage {
	case stageNickname:
		nickname := strings.TrimSpace(text)
		if nickname == "" {
			h.reply(ctx, chatID, local.Telegram.InvalidNickname, nil)
			return
		}
		state.nickname = nickname
		state.stage = stageGameID
		h.reply(ctx, chatID, local.Telegram.AskGameID, nil)

	case stageGameID:
		gameID := strings.TrimSpace(text)
		if gameID == "" {
			h.reply(ctx, chatID, local.Telegram.InvalidGameID, nil)
			return
		}
		state.gameID = gameID
		state.stage = stageTeamTag
		h.reply(ctx, chatID, local.Telegram.AskTeamTag+"\n"+local.Telegram.TeamTagHint, nil)

	case stageTeamTag:
		tag := strings.TrimSpace(text)
		if tag == "" {
			h.reply(ctx, chatID, local.Telegram.TeamTagHint, nil)
			return
		}
		teamID, err := h.resolveTeam(ctx, tag)
		if err != nil {
			h.reply(ctx, chatID, fmt.Sprintf(local.Telegram.TeamNotFound, tag), nil)
			return
		}
		h.completeRegistration(ctx, message, local, state, teamID)

	default:
		h.reply(ctx, chatID, local.Telegram.UnknownCommand, nil)
	}
}

func (h *Handler) resolveTeam(ctx context.Context, tag string) (*int, error) {
	if tag == "-" {
		return nil, nil
	}
	team, err := h.Db.Teams.GetTeamByTag(ctx, tag)
	if err != nil {
		return nil, err
	}
	id := team.Id
	return &id, nil
}

func teamTagKeyboard(local entityLocale.Lang) *entityTelegram.InlineKeyboardMarkup {
	return &entityTelegram.InlineKeyboardMarkup{
		InlineKeyboard: [][]entityTelegram.InlineKeyboardButton{
			{{Text: local.Telegram.ConfirmNo, CallbackData: "tg_team:none"}},
		},
	}
}

func (h *Handler) completeRegistration(ctx context.Context, message *entityTelegram.Message, local entityLocale.Lang, state *userState, teamID *int) {
	h.finishRegistration(ctx, message.From, h.chatID(message), local, state, teamID)
}

func (h *Handler) finishRegistration(ctx context.Context, from *entityTelegram.User, chatID string, local entityLocale.Lang, state *userState, teamID *int) {
	input := h.registrationInput(from)
	input.Nickname = state.nickname
	input.GameID = state.gameID
	input.TeamID = teamID

	card, err := h.Db.RegisterTelegramPlayer(ctx, input)
	h.resetState(from.ID)
	if err != nil {
		logger.Log(entityLogger.Error, fmt.Sprintf("telegram | registration failed: %v", err))
		if isAlreadyLinked(err) {
			h.reply(ctx, chatID, local.Telegram.AlreadyLinked, nil)
			return
		}
		h.reply(ctx, chatID, local.ErrorMessage.Respond, nil)
		return
	}

	h.reply(ctx, chatID, fmt.Sprintf(local.Telegram.RegistrationDone, card.Nickname, noData(card.GameID), noData(card.GameName)), nil)
}

func noData(value string) string {
	if strings.TrimSpace(value) == "" || value == "N/D" {
		return "N/D"
	}
	return value
}

func isAlreadyLinked(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "already linked")
}

func (h *Handler) handleStart(ctx context.Context, message *entityTelegram.Message) {
	from := message.From
	chatID := h.chatID(message)
	local := h.local(from.LanguageCode)

	h.resetState(from.ID)

	if h.Db == nil {
		h.reply(ctx, chatID, local.ErrorMessage.Respond, nil)
		return
	}

	game := h.gameName()

	card, err := h.Db.FindTelegramLinkedPlayer(ctx, from.ID, game)
	if err == nil {
		h.sendConfirm(ctx, chatID, local, card)
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		logger.Log(entityLogger.Error, fmt.Sprintf("telegram | find linked player: %v", err))
	}

	candidates := []string{
		strings.TrimSpace(from.Username),
		strings.TrimSpace(from.FirstName),
	}
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		card, err = h.Db.FindPlayerByNickname(ctx, candidate, game)
		if err == nil {
			h.sendConfirm(ctx, chatID, local, card)
			return
		}
		if !errors.Is(err, sql.ErrNoRows) {
			logger.Log(entityLogger.Error, fmt.Sprintf("telegram | find player by nickname: %v", err))
		}
	}

	state := h.getState(from.ID)
	state.stage = stageNickname
	h.reply(ctx, chatID, local.Telegram.Welcome+"\n\n"+local.Telegram.AskNickname, nil)
}

func (h *Handler) sendConfirm(ctx context.Context, chatID string, local entityLocale.Lang, card *dbManager.PlayerCard) {
	text := fmt.Sprintf(
		local.Telegram.ConfirmFound,
		card.Nickname,
		noData(card.GameID),
		noData(card.GameName),
	)

	keyboard := &entityTelegram.InlineKeyboardMarkup{
		InlineKeyboard: [][]entityTelegram.InlineKeyboardButton{
			{
				{Text: local.Telegram.ConfirmYes, CallbackData: fmt.Sprintf("tg_link:%d:y", card.ParticipantID)},
				{Text: local.Telegram.ConfirmNo, CallbackData: fmt.Sprintf("tg_link:%d:n", card.ParticipantID)},
			},
		},
	}

	h.reply(ctx, chatID, text, keyboard)
}

func (h *Handler) handleCallback(ctx context.Context, query *entityTelegram.CallbackQuery) {
	local := h.local(query.From.LanguageCode)

	if strings.HasPrefix(query.Data, "decline:") {
		token := strings.TrimPrefix(query.Data, "decline:")
		text := local.InviteMessage.DeclineAccepted
		nickname := strings.TrimSpace(strings.Join([]string{query.From.FirstName, query.From.LastName}, " "))
		if nickname == "" {
			nickname = query.From.Username
		}
		actor := entityDB.DeclineActor{
			Platform:   "Telegram",
			PlatformID: strconv.FormatInt(query.From.ID, 10),
			Nickname:   nickname,
		}
		if h.Ns == nil || h.Ns.Declines == nil {
			text = local.InviteMessage.DeclineFailed
		} else if _, isDebug, err := h.Ns.Declines.RecordToken(ctx, token, actor); err != nil {
			logger.Log(entityLogger.Error, fmt.Sprintf("telegram | decline: %v", err))
			text = local.InviteMessage.DeclineFailed
		} else if isDebug {
			text = local.InviteMessage.DeclineDebugAccepted
		}
		if h.Client != nil {
			_ = h.Client.AnswerCallbackQuery(ctx, query.ID, text)
		}
		return
	}

	if query.Data == "tg_team:none" {
		if h.Client != nil {
			_ = h.Client.AnswerCallbackQuery(ctx, query.ID, "")
		}
		state := h.getState(query.From.ID)
		if state.stage != stageTeamTag {
			return
		}
		chatID := strconv.FormatInt(query.From.ID, 10)
		if query.Message != nil {
			chatID = strconv.FormatInt(query.Message.Chat.ID, 10)
		}
		h.finishRegistration(ctx, &query.From, chatID, local, state, nil)
		return
	}

	if h.Client != nil {
		_ = h.Client.AnswerCallbackQuery(ctx, query.ID, "")
	}

	parts := strings.Split(query.Data, ":")
	if len(parts) != 3 || parts[0] != "tg_link" {
		return
	}

	participantID, err := strconv.Atoi(parts[1])
	if err != nil {
		return
	}

	chatID := strconv.FormatInt(query.From.ID, 10)
	if query.Message != nil {
		chatID = strconv.FormatInt(query.Message.Chat.ID, 10)
	}

	switch parts[2] {
	case "y":
		input := h.registrationInput(&query.From)
		if err := h.Db.LinkTelegramAccount(ctx, participantID, input); err != nil {
			logger.Log(entityLogger.Error, fmt.Sprintf("telegram | link account: %v", err))
			if isAlreadyLinked(err) {
				h.reply(ctx, chatID, local.Telegram.AlreadyLinked, nil)
				return
			}
			h.reply(ctx, chatID, local.ErrorMessage.Respond, nil)
			return
		}

		nickname := ""
		if card, cardErr := h.Db.FindTelegramLinkedPlayer(ctx, query.From.ID, h.gameName()); cardErr == nil {
			nickname = card.Nickname
		}
		h.resetState(query.From.ID)
		h.reply(ctx, chatID, fmt.Sprintf(local.Telegram.LinkSuccess, nickname), nil)

	case "n":
		state := h.getState(query.From.ID)
		state.stage = stageNickname
		h.reply(ctx, chatID, local.Telegram.AskNickname, nil)
	}
}

func (h *Handler) Start(
	ctx context.Context,
	_ *auth.AuthClient,
	_ *sql.DB,
	botCred config.ClientCredentials,
	_ config.ClientCredentials,
	tournament config.NotificationSystem,
	settings config.SettingsApplicationCfg,
) error {
	if botCred.Token == "" {
		return fmt.Errorf("telegram | bot token is empty")
	}

	h.mtx.Lock()
	if h.cancel != nil {
		h.mtx.Unlock()
		return fmt.Errorf("telegram bot is already running")
	}
	h.mtx.Unlock()

	client := infraTelegram.NewClient(botCred.Token)
	me, err := client.GetMe(ctx)
	if err != nil {
		return fmt.Errorf("telegram | getMe: %w", err)
	}

	if err := client.DeleteWebhook(ctx); err != nil {
		logger.Log(entityLogger.Warning, fmt.Sprintf("telegram | deleteWebhook: %v", err))
	}

	if botCred.ChatID != "" {
		if _, err := client.GetChat(ctx, botCred.ChatID); err != nil {
			return fmt.Errorf("telegram | group chat access (%s): %w", botCred.ChatID, err)
		}
	}

	h.mtx.Lock()
	h.Client = client
	h.botUser = me
	h.cfgCache = botCred
	h.defaultLocale = recognizeLocale(botCred.Roles.Default)
	h.states = make(map[int64]*userState)
	h.mtx.Unlock()

	if h.Db == nil && h.Ns != nil {
		h.Db = h.Ns.Db
	}
	if h.Runtime == nil {
		h.Runtime = usecaseSender.NewRuntimeConfig(tournament)
	}
	if h.Gate == nil {
		h.Gate = NewGate()
	}

	sender := &TelegramSender{
		client: client,
		params: senderParams{
			chatID:            botCred.ChatID,
			debugChannelID:    botCred.DebugChannelID,
			defaultLocale:     h.defaultLocale,
			defaultLocaleCode: localeCode(botCred.Roles.Default),
		},
		Runtime: h.Runtime,
		Metrics: h.Metrics,
		Gate:    h.Gate,
	}
	if h.Ns != nil {
		sender.Limiter = h.Ns.LimiterDeliveryMethod
		h.Ns.DeliveryMethod = sender
	}

	runCtx, cancel := context.WithCancel(ctx)
	h.mtx.Lock()
	h.cancel = cancel
	h.mtx.Unlock()

	h.sendAnnouncement(runCtx, botCred, settings.DebugMode)

	h.wg.Add(1)
	go func() {
		defer h.wg.Done()
		h.runUpdates(runCtx)
	}()

	if h.ReadyChan != nil {
		close(h.ReadyChan)
	}
	return nil
}

func (h *Handler) Stop() error {
	if h == nil {
		return nil
	}
	h.mtx.Lock()
	cancel := h.cancel
	h.cancel = nil
	h.mtx.Unlock()

	if cancel == nil {
		return nil
	}

	cancel()
	h.wg.Wait()
	return nil
}
