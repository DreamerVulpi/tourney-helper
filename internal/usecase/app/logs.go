package application

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/dreamervulpi/tourney-helper/config"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

var logLineRe = regexp.MustCompile(`^(\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}) \[([^\]]+)\]: \[([^\]]+)\] (.*)$`)

func (a *App) Log(logType string, msg string) {
	logger.Log(logType, msg)
}

func parseLogLine(line string) (entityLogger.LogEntry, bool) {
	entry := entityLogger.LogEntry{
		Msg: line,
	}

	m := logLineRe.FindStringSubmatch(line)
	if m == nil {
		return entityLogger.LogEntry{}, false
	}

	entry.Time = m[1]
	entry.Source = m[2]
	entry.Type = m[3]
	entry.Msg = m[4]

	if i := strings.LastIndex(entry.Msg, " ("); i != -1 && strings.HasSuffix(entry.Msg, ")") {
		candidate := entry.Msg[i+2 : len(entry.Msg)-1]
		if strings.Contains(candidate, ":") {
			entry.Location = candidate
			entry.Msg = strings.TrimSpace(entry.Msg[:i])
		}
	}

	switch entry.Type {
	case entityLogger.Info,
		entityLogger.Success,
		entityLogger.Warning,
		entityLogger.Debug,
		entityLogger.Error:

		if strings.Contains(strings.ToLower(entry.Msg), "context canceled") {
			return entityLogger.LogEntry{}, false
		}

		return entry, true
	default:
		return entityLogger.LogEntry{}, false
	}
}

func (a *App) GetLogs() ([]entityLogger.LogEntry, error) {
	path := logger.CommonLogPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var logs []entityLogger.LogEntry

	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}

		entry, ok := parseLogLine(line)
		if !ok {
			continue
		}
		logs = append(logs, entry)
	}
	return logs, nil
}

func (a *App) OpenLogsFolder() error {
	logDir := logger.SessionDir()
	if logDir == "" {
		logDir = config.GetAbsPath("logs")
	}
	if err := os.MkdirAll(logDir, 0755); err != nil {
		logger.Log(entityLogger.Error, fmt.Sprintf("Open logs folder: %v", err))
		return fmt.Errorf("open logs folder: %w", err)
	}

	if err := exec.Command("explorer", logDir).Start(); err != nil {
		logger.Log(entityLogger.Error, fmt.Sprintf("Open logs folder: %v", err))
		return fmt.Errorf("open logs folder: %w", err)
	}

	return nil
}

func (a *App) ExportCurrentLog() (string, error) {
	return a.exportLogFile(logger.CommonLogPath(), "Export current general log")
}

func (a *App) HasSourceLogs(source string) bool {
	path := logger.SourceLogPath(source)
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.Size() > 0
}

func (a *App) ExportSourceLog(source string) (string, error) {
	if strings.TrimSpace(source) == "" {
		err := fmt.Errorf("log source is not specified")
		logger.Log(entityLogger.Error, "Export source log: "+err.Error())
		return "", err
	}

	path := logger.SourceLogPath(source)
	if path == "" {
		err := fmt.Errorf("log session is not available")
		logger.Log(entityLogger.Error, "Export source log: "+err.Error())
		return "", err
	}

	return a.exportLogFile(path, "Export logs: "+source)
}

func (a *App) exportLogFile(srcPath, title string) (string, error) {
	if srcPath == "" {
		err := fmt.Errorf("current log file is not available")
		logger.Log(entityLogger.Error, title+": "+err.Error())
		return "", err
	}

	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           title,
		DefaultFilename: filepath.Base(srcPath),
		Filters: []runtime.FileFilter{
			{DisplayName: "Log files (*.log)", Pattern: "*.log"},
		},
	})
	if err != nil {
		logger.Log(entityLogger.Error, fmt.Sprintf("%s: save dialog: %v", title, err))
		return "", err
	}
	if savePath == "" {
		return "", nil
	}

	data, err := os.ReadFile(srcPath)
	if err != nil {
		logger.Log(entityLogger.Error, fmt.Sprintf("%s: read: %v", title, err))
		return "", fmt.Errorf("read log: %w", err)
	}
	if err := os.WriteFile(savePath, data, 0644); err != nil {
		logger.Log(entityLogger.Error, fmt.Sprintf("%s: write: %v", title, err))
		return "", fmt.Errorf("write exported log: %w", err)
	}

	logger.Log(entityLogger.Success, "Log exported to "+savePath)

	return savePath, nil
}
