package main

import (
	"embed"
	"fmt"
	"os"
	"runtime/debug"
	"strings"

	"github.com/dreamervulpi/tourney-helper/config"
	"github.com/dreamervulpi/tourney-helper/internal/auth"
	widget "github.com/dreamervulpi/tourney-helper/internal/widgets"

	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	application "github.com/dreamervulpi/tourney-helper/internal/usecase/app"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/locale"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/update"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/validator"
	"github.com/dreamervulpi/tourney-helper/internal/version"
	widgets "github.com/dreamervulpi/tourney-helper/internal/widgets"
	scoreboardRenderer "github.com/dreamervulpi/tourney-helper/internal/widgets/renderer/scoreboard"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Build: Realise -> false | Dev -> true
	if err := logger.Init(config.GetAbsPath("logs"), version.DebugMode == "true"); err != nil {
		fmt.Printf("Can't launch logging: %v\n", err)
		os.Exit(1)
	}
	defer logger.Close()

	defer func() {
		if r := recover(); r != nil {
			logger.Log(entityLogger.Error, fmt.Sprintf("Critical error\n Why? %v\n Stack:\n%s", r, debug.Stack()))
			logger.Log(entityLogger.Error, "Programm closed with error. More details in folder logs")
		}
	}()

	if err := config.Init(); err != nil {
		logger.Log(entityLogger.Error, err.Error())
	}

	provider := update.NewGithub(
		"DreamerVulpi",
		"tourney-helper",
	)
	updateService := update.NewService(
		provider,
		version.Current,
	)
	updateManager := update.NewManager(
		provider,
		update.NewDownloader(nil),
		update.NewInstaller(),
		update.NewLauncher(),
	)

	app := application.NewApp()
	app.UrlValidator = validator.NewValidator()
	app.UpdateService = updateService
	app.UpdateManager = updateManager
	if err := widgets.InitDirectories(); err != nil {
		logger.Log(entityLogger.Error, "widgets init: "+err.Error())
	}
	app.WidgetServer = widgets.NewServer()

	app.ThemeProvider = widget.NewThemeProvider("")
	if err := app.EnsureThemes(); err != nil {
		logger.Log(entityLogger.Debug, "themes init: "+err.Error())
	}

	if err := scoreboardRenderer.EnsureThemes(app.ScoreboardThemeProvider); err != nil {
		logger.Log(entityLogger.Debug, "scoreboard themes init: "+err.Error())
	}

	if errGetProfile := app.GetActiveProfile(); errGetProfile != nil {
		logger.Log(entityLogger.Error, errGetProfile.Error())
	}

	if errLoadProfile := app.LoadProfile(); errLoadProfile != nil {
		logger.Log(entityLogger.Error, errLoadProfile.Error())
	}
	app.WidgetServer.SetWidgetsConfigStore(widget.WidgetsConfigStore{
		Load: func() (config.WidgetsCfg, error) {
			return app.GetWidgets(), nil
		},
		Save: app.SaveWidgetsFromPanel,
		MatchFormatMode: func() string {
			return app.GetSettings().MatchFormatMode
		},
	})
	app.WidgetServer.SetParticipantSearch(func(search string, limit, offset int) (widget.PanelParticipantSearch, error) {
		result := widget.PanelParticipantSearch{Items: []widget.PanelParticipant{}}
		if app.Db == nil {
			return result, nil
		}
		response, err := app.GetParticipants("", "", "", limit, offset, search)
		if err != nil {
			return result, err
		}
		result.TotalCount = response.TotalCount
		for _, participant := range response.Items {
			name := strings.TrimSpace(participant.GameNickname)
			if name == "" {
				name = strings.TrimSpace(participant.MessengerLogin)
			}
			if name == "" {
				continue
			}
			result.Items = append(result.Items, widget.PanelParticipant{
				ID:       participant.Id,
				Name:     name,
				GameName: strings.TrimSpace(participant.GameName),
				GameID:   strings.TrimSpace(participant.GameID),
				TeamTag:  strings.TrimSpace(participant.TeamTag),
				Region:   strings.TrimSpace(participant.Region),
				Rating:   participant.Rating,
			})
		}
		return result, nil
	})

	app.OAuthServer = auth.NewOAuthCallbackServer(auth.Addr, locale.Lang(app.SettingsCfg.Language))
	if err := app.OAuthServer.Start(); err != nil {
		logger.Log(entityLogger.Error, "OAuth callback server: "+err.Error())
	}

	errWailsRun := wails.Run(&options.App{
		Title:     "TourneyHelper",
		Width:     1280,
		Height:    720,
		MinWidth:  1280,
		MinHeight: 720,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.Startup,
		OnShutdown:       app.Shutdown,
		Bind: []interface{}{
			app,
		},
		Frameless: true,
		Windows: &windows.Options{
			IsZoomControlEnabled: false,
			DisablePinchZoom:     true,
		},
	})

	if errWailsRun != nil {
		logger.Log(entityLogger.Error, errWailsRun.Error())
	}
}
