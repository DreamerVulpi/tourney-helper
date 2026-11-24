package application

import (
	"github.com/dreamervulpi/tourney-helper/config"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// SaveWidgetsFromPanel persists settings changed from the LAN settings panel
// and notifies the Wails UI so its in-memory config stays in sync.
func (a *App) SaveWidgetsFromPanel(cfg config.WidgetsCfg) error {
	if err := a.SaveWidgetsCfg(cfg); err != nil {
		return err
	}
	if a.ctx != nil {
		wruntime.EventsEmit(a.ctx, "widgets:config-changed", a.GetWidgets())
	}
	return nil
}
