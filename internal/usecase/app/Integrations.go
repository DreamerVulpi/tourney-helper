package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"os/exec"

	"github.com/dreamervulpi/tourney-helper/config"
	"github.com/dreamervulpi/tourney-helper/internal/auth"
	loggerEntity "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	entityMetrics "github.com/dreamervulpi/tourney-helper/internal/entity/metrics"
	entityPlatformRules "github.com/dreamervulpi/tourney-helper/internal/entity/platformRules"
	"github.com/dreamervulpi/tourney-helper/internal/entity/update"
	telegramInfra "github.com/dreamervulpi/tourney-helper/internal/infrastructure/telegram"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/sender"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/oauth2"
)

// platformSpec описывает различия между платформами.
type platformSpec struct {
	ID           string // "discord" / "startgg" / "challonge"
	DisplayName  string // "Discord" / "Startgg" / "Challonge"
	CallbackPath string // "/discord/callback"
	RedirectPath string // "/discord/redirect"
	OAuthConfig  func(clientID, clientSecret, redirectURL string) *oauth2.Config
	AssignClient func(a *App, client *auth.AuthClient) // куда положить готовый клиент
	Verify       func(ctx context.Context, client *auth.AuthClient) error
}

var platformSpecs = map[string]platformSpec{
	"discord": {
		ID:           "discord",
		DisplayName:  "Discord",
		CallbackPath: "/discord/callback",
		RedirectPath: "/discord/redirect",
		OAuthConfig:  auth.GetDiscordOauth2,
		AssignClient: func(a *App, c *auth.AuthClient) { a.DeliveryMethodClient = c },
	},
	"startgg": {
		ID:           "startgg",
		DisplayName:  "Startgg",
		CallbackPath: "/startgg/callback",
		RedirectPath: "/startgg/redirect",
		OAuthConfig:  auth.GetStartggOauth2,
		AssignClient: func(a *App, c *auth.AuthClient) { a.TournamentClient = c },
	},
	"challonge": {
		ID:           "challonge",
		DisplayName:  "Challonge",
		CallbackPath: "/challonge/callback",
		RedirectPath: "/challonge/redirect",
		OAuthConfig:  auth.GetChallongeOauth2,
		AssignClient: func(a *App, c *auth.AuthClient) { a.TournamentClient = c },
		Verify: func(ctx context.Context, c *auth.AuthClient) error {
			_, err := c.GetChallongeMe(ctx)
			return err
		},
	},
}

func (a *App) CheckUpdate() (*update.UpdateInfo, error) {
	return a.UpdateService.Check(a.ctx)
}

func (a *App) currentSession() *sender.MailingSession {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.session
}

// GetMailingMonitorSnapshot returns the aggregated monitoring payload for all
// delivery channels and the shared tournament data source.
func (a *App) GetMailingMonitorSnapshot() entityMetrics.MailingSnapshot {
	session := a.currentSession()
	if session == nil {
		return entityMetrics.MailingSnapshot{}
	}
	return session.GetSnapshot()
}

func (a *App) IsNotificationSystemReady() bool {
	session := a.currentSession()
	if session == nil {
		return false
	}
	return session.IsReady()
}

func (a *App) GetNotificationMetrics() entityMetrics.Snapshot {
	snapshot := a.GetMailingMonitorSnapshot()
	if len(snapshot.Channels) == 0 {
		return entityMetrics.Snapshot{}
	}
	return snapshot.Channels[0].Metrics
}

func (a *App) GetGetDataMetrics() entityMetrics.Snapshot {
	return a.GetMailingMonitorSnapshot().DataSource.Metrics
}

func (a *App) GetNotificationLimits() entityPlatformRules.Limits {
	snapshot := a.GetMailingMonitorSnapshot()
	if len(snapshot.Channels) == 0 {
		return entityPlatformRules.Limits{}
	}
	return snapshot.Channels[0].Limits
}

func (a *App) GetMessengerMessageLimit() int64 {
	snapshot := a.GetMailingMonitorSnapshot()
	if len(snapshot.Channels) == 0 {
		return 0
	}

	channel := snapshot.Channels[0]
	if channel.LogChannel {
		return channel.Limits.MessagesPerMinute / 2
	}
	return channel.Limits.MessagesPerMinute
}

func (a *App) GetTournamentPlatformLimits() entityPlatformRules.Limits {
	return a.GetMailingMonitorSnapshot().DataSource.Limits
}

func (a *App) authorizeError(specID string, slotIndex int, typeErr string, err error) error {
	reason := ""
	if err != nil {
		reason = err.Error()
	}

	if statusErr := a.SetSlotStatus(specID, slotIndex, config.AuthStatusUnauthorized, reason); statusErr != nil {
		logger.Log(loggerEntity.Warning,
			fmt.Sprintf("failed to set unauthorized status for %s[%d]: %v", specID, slotIndex, statusErr))
	}

	runtime.EventsEmit(a.ctx, "auth:error", specID, slotIndex, reason)

	if err != nil {
		logger.Log(loggerEntity.Error,
			fmt.Sprintf("%s auth failed [%s]: %v", specID, typeErr, err))
	}

	if err == nil {
		return fmt.Errorf("%s auth failed [%s]", specID, typeErr)
	}
	return fmt.Errorf("%s auth failed [%s]: %w", specID, typeErr, err)
}

func (a *App) authorizeSuccess(specID string, slotIndex int) {
	if err := a.SetSlotStatus(specID, slotIndex, config.AuthStatusAuthorized, ""); err != nil {
		logger.Log(loggerEntity.Warning,
			fmt.Sprintf("failed to set authorized status for %s[%d]: %v", specID, slotIndex, err))
	}
	runtime.EventsEmit(a.ctx, "auth:success", specID, slotIndex)
}

func (a *App) authorizePlatform(platformID, clientID, clientSecret string, slotIndex int) error {
	spec, ok := platformSpecs[platformID]
	if !ok {
		return fmt.Errorf("unknown platform: %s", platformID)
	}

	if a.ActiveProfile == "" {
		return fmt.Errorf("no active profile")
	}
	if slotIndex < 0 || slotIndex >= config.SlotsPerPlatform {
		return fmt.Errorf("invalid slot index: %d", slotIndex)
	}
	if err := config.EnsureClientDir(a.ActiveProfile); err != nil {
		return fmt.Errorf("failed to ensure client dir: %w", err)
	}

	if err := a.SetSlotStatus(spec.ID, slotIndex, config.AuthStatusPending, ""); err != nil {
		logger.Log(loggerEntity.Warning, "failed to set pending status: "+err.Error())
	}
	runtime.EventsEmit(a.ctx, "auth:pending", spec.ID, slotIndex)

	tokenPath := config.GetClientTokenPath(a.ActiveProfile, spec.ID, slotIndex)
	baseURL := a.oauthBaseURL()
	if baseURL == "" {
		return a.authorizeError(spec.ID, slotIndex, "callback_server", fmt.Errorf("OAuth callback server is not running"))
	}
	client := &auth.AuthClient{
		Config:         spec.OAuthConfig(clientID, clientSecret, baseURL+spec.CallbackPath),
		TokenFile:      tokenPath,
		CallbackPath:   spec.CallbackPath,
		CallbackServer: a.OAuthServer,
	}
	client.NamePlatform = spec.DisplayName

	if err := client.TryRestore(a.ctx); err == nil {
		if spec.Verify != nil {
			if err := spec.Verify(a.ctx, client); err != nil {
				return a.authorizeError(spec.ID, slotIndex, "verify_token", err)
			}
		}
		spec.AssignClient(a, client)
		a.authorizeSuccess(spec.ID, slotIndex)
		return nil
	} else if !errors.Is(err, auth.ErrTokenMissing) {
		logger.Log(loggerEntity.Warning,
			fmt.Sprintf("%s token restore failed before OAuth: %v", spec.DisplayName, err))
	}

	authURL, codeChan, err := client.StartAuth(a.ctx)
	if err != nil {
		return a.authorizeError(spec.ID, slotIndex, "start_auth", err)
	}
	a.OAuthServer.RegisterRedirect(spec.RedirectPath, authURL)

	go func() {
		if err := client.FinishAuth(a.ctx, codeChan); err != nil {
			_ = a.authorizeError(spec.ID, slotIndex, "finish_auth", err)
			return
		}
		if spec.Verify != nil {
			if err := spec.Verify(a.ctx, client); err != nil {
				_ = a.authorizeError(spec.ID, slotIndex, "verify_token", err)
				return
			}
		}
		spec.AssignClient(a, client)
		logger.Log(loggerEntity.Info, spec.DisplayName+" auth successful")
		a.authorizeSuccess(spec.ID, slotIndex)
	}()

	redirectURL := baseURL + spec.RedirectPath
	if err := exec.Command("rundll32", "url.dll,FileProtocolHandler", redirectURL).Start(); err != nil {
		return a.authorizeError(spec.ID, slotIndex, "launch_browser", err)
	}

	return nil
}

const duplicateDeliveryTokenPrefix = "delivery duplicate token: "

func normalizeDeliveryToken(platform, value string) string {
	token := strings.TrimSpace(value)
	if platform == "discord" && strings.HasPrefix(strings.ToLower(token), "bot ") {
		token = strings.TrimSpace(token[4:])
	}
	return token
}

func (a *App) validateDeliveryTokenUnique(platformID string, slotIndex int, token string) error {
	token = normalizeDeliveryToken(platformID, token)
	if token == "" {
		return nil
	}

	cfg, err := config.LoadAuthorizations(a.ActiveProfile)
	if err != nil {
		cfg = a.AuthorizationsCfg
	}

	check := func(name string, platform config.PlatformAuthorizations) error {
		for index, slot := range platform.Slots {
			if name == platformID && index == slotIndex {
				continue
			}
			if normalizeDeliveryToken(name, slot.Token) == token {
				return fmt.Errorf("%sbot token already used by %s slot #%d", duplicateDeliveryTokenPrefix, name, index+1)
			}
		}
		return nil
	}

	if err := check("discord", cfg.Discord); err != nil {
		return err
	}
	return check("telegram", cfg.Telegram)
}

func (a *App) AuthorizeDiscord(clientID, clientSecret string, slotIndex int) error {
	if slotIndex >= 0 && slotIndex < len(a.AuthorizationsCfg.Discord.Slots) {
		token := a.AuthorizationsCfg.Discord.Slots[slotIndex].Token
		if err := a.validateDeliveryTokenUnique("discord", slotIndex, token); err != nil {
			return a.authorizeError("discord", slotIndex, "duplicate_token", err)
		}
	}
	return a.authorizePlatform("discord", clientID, clientSecret, slotIndex)
}

func (a *App) AuthorizeStartgg(clientID, clientSecret string, slotIndex int) error {
	return a.authorizePlatform("startgg", clientID, clientSecret, slotIndex)
}

func (a *App) AuthorizeChallonge(clientID, clientSecret string, slotIndex int) error {
	return a.authorizePlatform("challonge", clientID, clientSecret, slotIndex)
}

// AuthorizeTelegram validates a bot token via getMe. Telegram bots are
// authorized with a token only (no OAuth flow).
func (a *App) AuthorizeTelegram(token string, slotIndex int) error {
	if slotIndex < 0 || slotIndex >= config.SlotsPerPlatform {
		return a.authorizeError("telegram", slotIndex, "invalid_slot", fmt.Errorf("invalid slot index: %d", slotIndex))
	}
	if token == "" {
		return a.authorizeError("telegram", slotIndex, "empty_token", fmt.Errorf("bot token is empty"))
	}
	if err := a.validateDeliveryTokenUnique("telegram", slotIndex, token); err != nil {
		return a.authorizeError("telegram", slotIndex, "duplicate_token", err)
	}

	if err := a.SetSlotStatus("telegram", slotIndex, config.AuthStatusPending, ""); err != nil {
		logger.Log(loggerEntity.Warning, "failed to set pending status: "+err.Error())
	}
	runtime.EventsEmit(a.ctx, "auth:pending", "telegram", slotIndex)

	client := telegramInfra.NewClient(token)
	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()

	if _, err := client.GetMe(ctx); err != nil {
		return a.authorizeError("telegram", slotIndex, "get_me", err)
	}

	logger.Log(loggerEntity.Info, fmt.Sprintf("Telegram bot slot #%d authorized", slotIndex+1))
	a.authorizeSuccess("telegram", slotIndex)
	return nil
}

// SendTelegramDebugTest sends a test message to the configured Debug User ID.
func (a *App) SendTelegramDebugTest(slotIndex int) error {
	if slotIndex < 0 || slotIndex >= len(a.AuthorizationsCfg.Telegram.Slots) {
		return fmt.Errorf("invalid telegram slot index: %d", slotIndex)
	}

	slot := a.AuthorizationsCfg.Telegram.Slots[slotIndex]
	if slot.Token == "" {
		return fmt.Errorf("telegram slot #%d has no bot token", slotIndex+1)
	}
	if slot.DebugUserID == "" {
		return fmt.Errorf("telegram slot #%d has no debug user id", slotIndex+1)
	}

	client := telegramInfra.NewClient(slot.Token)
	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()

	if _, err := client.SendMessage(ctx, slot.DebugUserID, "TourneyHelper: test message (Debug Mode).", nil); err != nil {
		logger.Log(loggerEntity.Error, fmt.Sprintf("telegram debug test failed: %v", err))
		return err
	}

	logger.Log(loggerEntity.Success, fmt.Sprintf("Telegram debug test sent to %s", slot.DebugUserID))
	return nil
}
