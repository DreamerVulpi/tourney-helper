package sender

import (
	"sync"

	"github.com/dreamervulpi/tourney-helper/config"
)

// RuntimeConfig holds the notification settings that can be changed while a
// mailing session is running. Structural settings (tournament URL/platform) are
// intentionally not applied live: they are fixed when the session starts.
type RuntimeConfig struct {
	mu  sync.RWMutex
	cfg config.NotificationSystem
}

func NewRuntimeConfig(cfg config.NotificationSystem) *RuntimeConfig {
	return &RuntimeConfig{cfg: cfg}
}

func (r *RuntimeConfig) Get() config.NotificationSystem {
	if r == nil {
		return config.NotificationSystem{}
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.cfg
}

// ApplyLive replaces only the live-editable parts of the configuration.
func (r *RuntimeConfig) ApplyLive(cfg config.NotificationSystem) config.NotificationSystem {
	if r == nil {
		return config.NotificationSystem{}
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.cfg.Rules = cfg.Rules
	r.cfg.Stream = cfg.Stream
	r.cfg.Logo = cfg.Logo
	r.cfg.Game = cfg.Game
	r.cfg.InvitationStructure = cfg.InvitationStructure

	return r.cfg
}
