package application

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"runtime/debug"
	"strings"
	"time"

	"github.com/dreamervulpi/tourney-helper/config"
	entityApp "github.com/dreamervulpi/tourney-helper/internal/entity/app"
	entityBot "github.com/dreamervulpi/tourney-helper/internal/entity/bot"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/bot/discord"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/bot/telegram"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/metrics"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/rateLimiter"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/sender"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	notificationReminderInterval = 5 * time.Minute
	discordParallelism           = 12
	telegramParallelism          = 10
)

type readyBot interface {
	entityBot.BotHandler
	Ready() <-chan struct{}
}

type startedChannel struct {
	handler     readyBot
	botCred     config.ClientCredentials
	tourneyCred config.ClientCredentials
}

func deliveryRefString(platform string, slot int) string {
	return fmt.Sprintf("%s:%d", strings.ToLower(platform), slot)
}

func newDeepLinkCode() string {
	buf := make([]byte, 9)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return base64.RawURLEncoding.EncodeToString(buf)
}

func (a *App) resolveDeliveryCredentials(
	platform string,
	slot int,
	cfgAuthorizations config.AuthorizationsCfg,
) (config.ClientCredentials, error) {
	switch strings.ToLower(platform) {
	case "discord":
		if slot < 0 || slot >= len(cfgAuthorizations.Discord.Slots) {
			return config.ClientCredentials{}, fmt.Errorf("no active discord client slot")
		}
		return cfgAuthorizations.Discord.Slots[slot], nil
	case "telegram":
		if slot < 0 || slot >= len(cfgAuthorizations.Telegram.Slots) {
			return config.ClientCredentials{}, fmt.Errorf("no active telegram client slot")
		}
		return cfgAuthorizations.Telegram.Slots[slot], nil
	default:
		return config.ClientCredentials{}, fmt.Errorf("unknown messenger: %s", platform)
	}
}

func (a *App) resolveTournamentCredentials(
	platform string,
	slot int,
	cfgAuthorizations config.AuthorizationsCfg,
) (config.ClientCredentials, error) {
	switch strings.ToLower(platform) {
	case "startgg":
		if slot < 0 || slot >= len(cfgAuthorizations.Startgg.Slots) {
			return config.ClientCredentials{}, fmt.Errorf("no active client slot for startgg")
		}
		return cfgAuthorizations.Startgg.Slots[slot], nil
	case "challonge":
		if slot < 0 || slot >= len(cfgAuthorizations.Challonge.Slots) {
			return config.ClientCredentials{}, fmt.Errorf("no active client slot for challonge")
		}
		return cfgAuthorizations.Challonge.Slots[slot], nil
	default:
		return config.ClientCredentials{}, fmt.Errorf("unknown tournament platform: %s", platform)
	}
}

func (a *App) authorizeTournamentPlatform(platform string, cred config.ClientCredentials, slot int) error {
	switch strings.ToLower(platform) {
	case "startgg":
		if cred.ClientID == "" {
			return fmt.Errorf("no clientID in startgg slot #%d", slot+1)
		}
		if cred.SecretClient == "" {
			return fmt.Errorf("no secretClient in startgg slot #%d", slot+1)
		}
		if err := a.AuthorizeStartgg(cred.ClientID, cred.SecretClient, slot); err != nil {
			return err
		}
		logger.Log(entityLogger.Success, fmt.Sprintf("Start.gg slot #%d authorized", slot+1))
		return nil
	case "challonge":
		if cred.ClientID == "" || cred.SecretClient == "" {
			return fmt.Errorf("challonge slot #%d has empty credentials", slot+1)
		}
		if err := a.AuthorizeChallonge(cred.ClientID, cred.SecretClient, slot); err != nil {
			return err
		}
		logger.Log(entityLogger.Success, fmt.Sprintf("Challonge slot #%d authorized", slot+1))
		return nil
	default:
		return fmt.Errorf("unknown tournament platform: %s", platform)
	}
}

func newTournamentLimiter(platform string, collector *metrics.Collector) *rateLimiter.RateLimiter {
	switch strings.ToLower(platform) {
	case "challonge":
		return rateLimiter.NewChallongeLimiter(collector)
	default:
		return rateLimiter.NewStartggLimiter(collector)
	}
}

func (a *App) newDiscordChannel(
	ref entityApp.DeliveryRef,
	cred config.ClientCredentials,
	tourneyCred config.ClientCredentials,
	adapter entitySender.NotificationData,
	tourneyLimiter *rateLimiter.RateLimiter,
	tourneyMetrics *metrics.Collector,
	runtime *sender.RuntimeConfig,
	settings config.SettingsApplicationCfg,
) (*discord.Handler, *sender.NotificationSystem, error) {
	if cred.Token == "" {
		return nil, nil, fmt.Errorf("no token in discord slot #%d", ref.Slot+1)
	}
	if cred.ClientID == "" {
		return nil, nil, fmt.Errorf("no clientID in discord slot #%d", ref.Slot+1)
	}
	if cred.SecretClient == "" {
		return nil, nil, fmt.Errorf("no secretClient in discord slot #%d", ref.Slot+1)
	}

	if err := a.AuthorizeDiscord(cred.ClientID, cred.SecretClient, ref.Slot); err != nil {
		return nil, nil, err
	}

	deliveryAuth := a.DeliveryMethodClient
	if deliveryAuth == nil {
		return nil, nil, fmt.Errorf("discord slot #%d authorization did not produce a client", ref.Slot+1)
	}

	collectorDiscord := metrics.NewCollector()
	limiterDiscord := rateLimiter.NewDiscordLimiter(collectorDiscord)

	dh := &discord.Handler{
		Auth:    deliveryAuth,
		Metrics: collectorDiscord,
		Runtime: runtime,
	}

	me, err := dh.Auth.GetDiscordMe(a.ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("InitDiscordHandler | Failed to get debug user: %v", err)
	}

	ns := sender.NewNotificationSystem(
		nil,
		adapter,
		a.Db,
		settings.DebugMode,
		entitySender.Participant{
			MessengerID:    me.ID,
			MessengerLogin: me.Username,
			Locale:         strings.ToLower(cred.Roles.Default),
			GameName:       runtime.Get().Game.Name,
		},
		limiterDiscord,
		tourneyLimiter,
		collectorDiscord,
		tourneyMetrics,
		notificationReminderInterval,
	)
	ns.DeliveryRef = deliveryRefString(ref.Platform, ref.Slot)
	ns.Parallelism = discordParallelism

	dh.Ns = ns
	dh.ReadyChan = make(chan struct{})

	logger.Log(entityLogger.Success, fmt.Sprintf("Discord slot #%d authorized", ref.Slot+1))
	return dh, ns, nil
}

func (a *App) newTelegramChannel(
	ref entityApp.DeliveryRef,
	cred config.ClientCredentials,
	adapter entitySender.NotificationData,
	tourneyLimiter *rateLimiter.RateLimiter,
	tourneyMetrics *metrics.Collector,
	runtime *sender.RuntimeConfig,
	settings config.SettingsApplicationCfg,
) (*telegram.Handler, *sender.NotificationSystem, error) {
	if cred.Token == "" {
		return nil, nil, fmt.Errorf("no token in telegram slot #%d", ref.Slot+1)
	}
	// Older Telegram slots used the shared GuildID field for the target chat.
	// An empty chat id is allowed: Telegram direct messages still work, and the
	// group announcement is skipped until the id is configured.
	if cred.ChatID == "" {
		cred.ChatID = cred.GuildID
	}

	debugUserID := strings.TrimSpace(cred.DebugUserID)
	if settings.DebugMode && debugUserID == "" {
		return nil, nil, fmt.Errorf("no debug user id in telegram slot #%d (required in Debug Mode)", ref.Slot+1)
	}
	if debugUserID == "" {
		debugUserID = cred.ChatID
	}

	collectorTelegram := metrics.NewCollector()
	limiterTelegram := rateLimiter.NewTelegramLimiter(collectorTelegram)

	th := &telegram.Handler{
		Metrics:   collectorTelegram,
		Runtime:   runtime,
		Db:        a.Db,
		ReadyChan: make(chan struct{}),
	}

	ns := sender.NewNotificationSystem(
		nil,
		adapter,
		a.Db,
		settings.DebugMode,
		entitySender.Participant{
			MessengerID:    debugUserID,
			MessengerLogin: debugUserID,
			Locale:         strings.ToLower(cred.Roles.Default),
			GameName:       runtime.Get().Game.Name,
		},
		limiterTelegram,
		tourneyLimiter,
		collectorTelegram,
		tourneyMetrics,
		notificationReminderInterval,
	)
	ns.DeliveryRef = deliveryRefString(ref.Platform, ref.Slot)
	ns.Parallelism = telegramParallelism
	ns.PerChatInterval = telegram.DefaultChatInterval
	th.Ns = ns

	logger.Log(entityLogger.Debug, fmt.Sprintf("Telegram slot #%d prepared", ref.Slot+1))
	return th, ns, nil
}

func (a *App) StartSendNotifications(
	deliveryRefs []entityApp.DeliveryRef,
	tournamentPlatform string,
	tournamentPlatformSlot int,
	cfgAuthorizations config.AuthorizationsCfg,
	cfgTournament config.NotificationSystem,
	settings config.SettingsApplicationCfg,
) error {
	a.mu.Lock()
	if a.session != nil {
		a.mu.Unlock()
		err := fmt.Errorf("Mailing system is already running")
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	a.mu.Unlock()

	if len(deliveryRefs) == 0 {
		err := fmt.Errorf("no delivery methods selected")
		logger.Log(entityLogger.Error, err.Error())
		return err
	}

	logger.Log(entityLogger.Debug, fmt.Sprintf(
		"[StartSendNotifications] INPUT | deliveries=%d | tourney=%s slot=%d | settings.DebugMode=%v | tourney.game.name=%s | tourney.url=%s",
		len(deliveryRefs),
		tournamentPlatform, tournamentPlatformSlot,
		settings.DebugMode,
		cfgTournament.Game.Name,
		cfgTournament.UrlToTournament,
	))

	// --- Tournament credentials & authorization ---
	tourneyCred, err := a.resolveTournamentCredentials(tournamentPlatform, tournamentPlatformSlot, cfgAuthorizations)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}

	if len(cfgTournament.UrlToTournament) == 0 {
		err := fmt.Errorf("no tournament url/slug for get data tournament")
		logger.Log(entityLogger.Error, err.Error())
		return err
	}

	defaultLocale := strings.ToLower(strings.TrimSpace(cfgTournament.DefaultLocale))
	if defaultLocale == "" {
		defaultLocale = "en"
	}

	if err := a.authorizeTournamentPlatform(tournamentPlatform, tourneyCred, tournamentPlatformSlot); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}

	tourneyAuth := a.TournamentClient
	if tourneyAuth == nil {
		err := fmt.Errorf("tournament platform %s is not authorized", tournamentPlatform)
		logger.Log(entityLogger.Error, err.Error())
		return err
	}

	slug, err := a.ParseTournamentURLForNotification(tournamentPlatform, cfgTournament.UrlToTournament)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	cfgTournament.UrlToTournament = slug

	// --- Shared live configuration & tournament data source ---
	runtime := sender.NewRuntimeConfig(cfgTournament)

	collectorTournament := metrics.NewCollector()
	limiterTournament := newTournamentLimiter(tournamentPlatform, collectorTournament)

	adapter, err := sender.GetTournamentAdapter(
		collectorTournament,
		tourneyAuth,
		"Discord",
		cfgTournament.UrlToTournament,
		settings.DebugMode,
		cfgTournament.Game.Name,
		nil,
		func() string { return runtime.Get().Game.Name },
		limiterTournament,
	)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}

	tournamentName := cfgTournament.UrlToTournament
	if namer, ok := adapter.(entitySender.TournamentNamer); ok {
		if name, nameErr := namer.GetTournamentName(a.ctx, cfgTournament.UrlToTournament); nameErr == nil && strings.TrimSpace(name) != "" {
			tournamentName = name
		} else if nameErr != nil {
			logger.Log(entityLogger.Debug, fmt.Sprintf("tournament name lookup failed: %v", nameErr))
		}
	}
	deepLinkCode := newDeepLinkCode()

	// --- Delivery channels ---
	channels := make([]*sender.NotificationSystem, 0, len(deliveryRefs))
	started := make([]startedChannel, 0, len(deliveryRefs))

	seen := make(map[string]struct{}, len(deliveryRefs))
	telegramGates := make(map[string]*telegram.Gate)
	for _, ref := range deliveryRefs {
		key := deliveryRefString(ref.Platform, ref.Slot)
		if _, ok := seen[key]; ok {
			err := fmt.Errorf("duplicate delivery channel: %s", key)
			logger.Log(entityLogger.Error, err.Error())
			return err
		}
		seen[key] = struct{}{}

		cred, err := a.resolveDeliveryCredentials(ref.Platform, ref.Slot, cfgAuthorizations)
		if err != nil {
			logger.Log(entityLogger.Error, err.Error())
			return err
		}
		cred.Roles.Default = defaultLocale

		switch strings.ToLower(ref.Platform) {
		case "discord":
			dh, ns, err := a.newDiscordChannel(
				ref,
				cred,
				tourneyCred,
				adapter,
				limiterTournament,
				collectorTournament,
				runtime,
				settings,
			)
			if err != nil {
				logger.Log(entityLogger.Error, err.Error())
				return err
			}
			channels = append(channels, ns)
			started = append(started, startedChannel{handler: dh, botCred: cred, tourneyCred: tourneyCred})
		case "telegram":
			th, ns, err := a.newTelegramChannel(
				ref,
				cred,
				adapter,
				limiterTournament,
				collectorTournament,
				runtime,
				settings,
			)
			if err != nil {
				logger.Log(entityLogger.Error, err.Error())
				return err
			}
			gate, ok := telegramGates[cred.Token]
			if !ok {
				gate = telegram.NewGate()
				telegramGates[cred.Token] = gate
			}
			gate.DebugMode = settings.DebugMode
			th.Gate = gate
			th.TournamentName = tournamentName
			th.DeepLinkCode = deepLinkCode
			th.DeepLinkSlug = cfgTournament.UrlToTournament
			channels = append(channels, ns)
			started = append(started, startedChannel{handler: th, botCred: cred, tourneyCred: tourneyCred})
		default:
			err := fmt.Errorf("delivery platform %q is not supported yet", ref.Platform)
			logger.Log(entityLogger.Error, err.Error())
			return err
		}
	}

	session := sender.NewMailingSession(
		adapter,
		limiterTournament,
		collectorTournament,
		channels,
		runtime,
		a.Db,
		settings.DebugMode,
		notificationReminderInterval,
	)

	declines := sender.NewDeclineService(a.Db)
	declines.SetOnChange(func(count int) {
		wailsRuntime.EventsEmit(a.ctx, "mailing:declines", count)
	})
	if err := declines.StartSession(a.ctx, adapter.GetPlatformTournamentName(), slug, settings.DebugMode); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	session.Declines = declines
	for _, channel := range channels {
		if channel != nil {
			channel.Declines = declines
		}
	}
	a.Declines = declines

	ctx, cancel := context.WithCancel(context.Background())

	a.mu.Lock()
	a.session = session
	a.runtime = runtime
	a.nsCancel = cancel
	a.activeBots = make([]entityBot.BotHandler, 0, len(started))
	for _, ch := range started {
		a.activeBots = append(a.activeBots, ch.handler)
	}
	a.mu.Unlock()

	// --- Start bots (slash commands, roles) ---
	errCh := make(chan error, len(started))
	for _, ch := range started {
		ch := ch
		go func() {
			if err := ch.handler.Start(
				ctx,
				a.TournamentClient,
				a.Db.Conn,
				ch.botCred,
				ch.tourneyCred,
				runtime.Get(),
				settings,
			); err != nil {
				errCh <- err
			}
		}()
	}

	// --- Wait until every bot is ready ---
	for _, ch := range started {
		select {
		case <-ch.handler.Ready():
		case err := <-errCh:
			cancel()
			for _, ch := range started {
				_ = ch.handler.Stop()
			}
			a.resetNotificationSystem()
			logger.Log(entityLogger.Error, err.Error())
			return err
		case <-ctx.Done():
			for _, ch := range started {
				_ = ch.handler.Stop()
			}
			a.resetNotificationSystem()
			return ctx.Err()
		}
	}

	session.MarkReady()
	logger.Log(entityLogger.Info,
		"The bot has been launched. Starting to send out notifications...")

	go func() {
		if err := session.Run(ctx); err != nil && ctx.Err() == nil {
			logger.Log(entityLogger.Error, err.Error())
		}
	}()

	return nil
}

func (a *App) resetNotificationSystem() {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.session = nil
	a.runtime = nil
	a.nsCancel = nil
	a.activeBots = nil
	if a.Declines != nil {
		a.Declines.StopSession()
		a.Declines = nil
	}
}

func safeStopBot(b entityBot.BotHandler) (err error) {
	defer func() {
		if r := recover(); r != nil {
			logger.Log(entityLogger.Error, fmt.Sprintf(
				"panic while stopping bot: %v\n%s",
				r, debug.Stack(),
			))
			err = fmt.Errorf("bot stop panic: %v", r)
		}
	}()
	return b.Stop()
}

func (a *App) StopSendNotifications() (err error) {
	defer func() {
		if r := recover(); r != nil {
			logger.Log(entityLogger.Error, fmt.Sprintf(
				"panic in StopSendNotifications: %v\n%s",
				r, debug.Stack(),
			))
			err = fmt.Errorf("stop notifications panic: %v", r)
		}
	}()

	a.mu.Lock()
	session := a.session
	cancel := a.nsCancel
	bots := append([]entityBot.BotHandler(nil), a.activeBots...)
	a.session = nil
	a.runtime = nil
	a.nsCancel = nil
	a.activeBots = nil
	a.mu.Unlock()

	if session == nil && len(bots) == 0 {
		err := fmt.Errorf("Mailing system isn't running")
		logger.Log(entityLogger.Error, err.Error())
		return err
	}

	logger.Log(entityLogger.Info, "Stopping the notifications...")

	if cancel != nil {
		cancel()
	}

	if session != nil {
		if done := session.Done(); done != nil {
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				logger.Log(entityLogger.Warning, "Notification session stop timed out; forcing shutdown")
			}
		}
	}

	notifyCtx, notifyCancel := context.WithTimeout(a.ctx, 5*time.Second)
	for _, b := range bots {
		if b == nil {
			continue
		}
		if notifier, ok := b.(entityBot.MailingStopNotifier); ok {
			notifier.NotifyMailingStopped(notifyCtx)
		}
	}
	notifyCancel()

	for _, b := range bots {
		if b == nil {
			continue
		}
		if err := safeStopBot(b); err != nil {
			logger.Log(entityLogger.Error, fmt.Sprintf("Couldn't stop the bot from running: %v\n", err))
		}
	}

	if a.Declines != nil {
		if err := a.Declines.Materialize(a.ctx); err != nil {
			logger.Log(entityLogger.Error, "failed to materialize decline records: "+err.Error())
		}
		a.Declines.StopSession()
		a.Declines = nil
	}

	a.saveMonitoringSnapshot(session, time.Now())

	logger.Log(entityLogger.Success, "The notification system was successfully stopped")
	return nil
}

// UpdateMailingConfig applies live-editable settings to a running session.
func (a *App) UpdateMailingConfig(cfg config.NotificationSystem) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.session == nil || a.session.Runtime == nil {
		return fmt.Errorf("mailing system isn't running")
	}

	a.session.Runtime.ApplyLive(cfg)
	if a.NotificationSystemCfg != nil {
		a.NotificationSystemCfg.Rules = cfg.Rules
		a.NotificationSystemCfg.Stream = cfg.Stream
		a.NotificationSystemCfg.Logo = cfg.Logo
		a.NotificationSystemCfg.Game = cfg.Game
	}

	return nil
}
