package application

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"math/big"
	"strings"

	"github.com/dreamervulpi/tourney-helper/config"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
	"golang.org/x/crypto/bcrypt"
)

const (
	panelKindQueue      = "queue"
	panelKindScoreboard = "scoreboard"
	panelKindBracket    = "bracket"
)

type PanelSecurityStatus struct {
	Kind        string `json:"kind"`
	Enabled     bool   `json:"enabled"`
	HasPassword bool   `json:"hasPassword"`
}

type PanelPasswordReveal struct {
	Kind string `json:"kind"`
	Pin  string `json:"pin"`
}

func panelKinds() []string {
	return []string{panelKindQueue, panelKindScoreboard, panelKindBracket}
}

func panelEntry(cfg *config.PanelSecurityCfg, kind string) *config.PanelPasswordSettings {
	switch kind {
	case panelKindQueue:
		return &cfg.Queue
	case panelKindScoreboard:
		return &cfg.Scoreboard
	case panelKindBracket:
		return &cfg.Bracket
	default:
		return nil
	}
}

func generatePanelSecret() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func generatePanelPIN() (string, error) {
	max := big.NewInt(10000)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%04d", n.Int64()), nil
}

func hashPanelPIN(pin string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pin), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func (a *App) ensurePanelSecurity() error {
	cfg, err := config.LoadPanelSecurity(a.ActiveProfile)
	changed := false
	if err != nil {
		cfg = config.PanelSecurityCfg{}
		changed = true
	}

	if strings.TrimSpace(cfg.Secret) == "" {
		secret, genErr := generatePanelSecret()
		if genErr != nil {
			return genErr
		}
		cfg.Secret = secret
		changed = true
	}

	pending := map[string]string{}
	for _, kind := range panelKinds() {
		entry := panelEntry(&cfg, kind)
		if entry == nil || strings.TrimSpace(entry.Hash) != "" {
			continue
		}
		pin, genErr := generatePanelPIN()
		if genErr != nil {
			return genErr
		}
		hash, hashErr := hashPanelPIN(pin)
		if hashErr != nil {
			return hashErr
		}
		entry.Hash = hash
		entry.Enabled = true
		entry.Version++
		pending[kind] = pin
		changed = true
	}

	if changed {
		if err := config.SavePanelSecurity(a.ActiveProfile, cfg); err != nil {
			return err
		}
	}

	a.mu.Lock()
	a.PanelSecurityCfg = cfg
	a.PanelPasswordsPending = pending
	server := a.WidgetServer
	a.mu.Unlock()
	if server != nil {
		server.SetPanelSecurityConfig(cfg)
	}

	if len(pending) > 0 {
		logger.Log(entityLogger.Success, "Panel security initialized with new PIN codes")
	}
	return nil
}

func (a *App) pushPanelSecurityLocked() {
	if a.WidgetServer != nil {
		a.WidgetServer.SetPanelSecurityConfig(a.PanelSecurityCfg)
	}
}

func (a *App) GetPanelSecurityStatuses() []PanelSecurityStatus {
	a.mu.Lock()
	defer a.mu.Unlock()
	result := make([]PanelSecurityStatus, 0, len(panelKinds()))
	for _, kind := range panelKinds() {
		entry := panelEntry(&a.PanelSecurityCfg, kind)
		if entry == nil {
			continue
		}
		result = append(result, PanelSecurityStatus{
			Kind:        kind,
			Enabled:     entry.Enabled,
			HasPassword: strings.TrimSpace(entry.Hash) != "",
		})
	}
	return result
}

func (a *App) SetPanelPasswordEnabled(kind string, enabled bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	cfg := a.PanelSecurityCfg
	entry := panelEntry(&cfg, kind)
	if entry == nil {
		return fmt.Errorf("unknown panel kind %q", kind)
	}
	if enabled && strings.TrimSpace(entry.Hash) == "" {
		pin, err := generatePanelPIN()
		if err != nil {
			return err
		}
		hash, err := hashPanelPIN(pin)
		if err != nil {
			return err
		}
		entry.Hash = hash
		if a.PanelPasswordsPending == nil {
			a.PanelPasswordsPending = map[string]string{}
		}
		a.PanelPasswordsPending[kind] = pin
	}
	entry.Enabled = enabled
	entry.Version++
	if err := config.SavePanelSecurity(a.ActiveProfile, cfg); err != nil {
		return err
	}
	a.PanelSecurityCfg = cfg
	a.pushPanelSecurityLocked()
	return nil
}

func (a *App) RegeneratePanelPassword(kind string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	cfg := a.PanelSecurityCfg
	entry := panelEntry(&cfg, kind)
	if entry == nil {
		return "", fmt.Errorf("unknown panel kind %q", kind)
	}
	pin, err := generatePanelPIN()
	if err != nil {
		return "", err
	}
	hash, err := hashPanelPIN(pin)
	if err != nil {
		return "", err
	}
	entry.Hash = hash
	entry.Version++
	if err := config.SavePanelSecurity(a.ActiveProfile, cfg); err != nil {
		return "", err
	}
	a.PanelSecurityCfg = cfg
	a.pushPanelSecurityLocked()
	return pin, nil
}

func (a *App) GetPendingPanelPasswords() []PanelPasswordReveal {
	a.mu.Lock()
	defer a.mu.Unlock()
	result := make([]PanelPasswordReveal, 0, len(a.PanelPasswordsPending))
	for _, kind := range panelKinds() {
		if pin := a.PanelPasswordsPending[kind]; pin != "" {
			result = append(result, PanelPasswordReveal{Kind: kind, Pin: pin})
		}
	}
	return result
}

func (a *App) AcknowledgePendingPanelPasswords() {
	a.mu.Lock()
	a.PanelPasswordsPending = nil
	a.mu.Unlock()
}
