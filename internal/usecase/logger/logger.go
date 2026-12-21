package logger

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"

	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
)

var (
	mu sync.Mutex

	sourceFiles = make(map[string]*os.File)

	commonFile *os.File
	commonPath string
	sessionDir string
	timestamp  string
	devMode    bool
)

func CommonLogPath() string {
	mu.Lock()
	defer mu.Unlock()
	return commonPath
}

func SessionDir() string {
	mu.Lock()
	defer mu.Unlock()
	return sessionDir
}

func SourceLogPath(source string) string {
	mu.Lock()
	defer mu.Unlock()
	if sessionDir == "" {
		return ""
	}
	return filepath.Join(sessionDir, fmt.Sprintf("%s-%s.log", source, timestamp))
}

func Init(logDir string, isDev bool) error {
	mu.Lock()
	defer mu.Unlock()

	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("could not create log directory: %w", err)
	}

	timestamp = now().Format("2006-01-02_15-04-05")
	devMode = isDev

	sessionDir = filepath.Join(logDir, timestamp)
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		return fmt.Errorf("could not create session log directory: %w", err)
	}

	commonPath = filepath.Join(sessionDir, fmt.Sprintf("all-logs-%s.log", timestamp))
	var err error
	commonFile, err = os.OpenFile(commonPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("could not open common log file: %w", err)
	}

	log.SetFlags(0)
	log.SetOutput(sourceWriter{})

	for _, source := range []string{
		entityLogger.SourceNotifications,
		entityLogger.SourceDataStorage,
		entityLogger.SourceBracket,
		entityLogger.SourceScoreboard,
		entityLogger.SourceElectronicQueue,
	} {
		sourceFileLocked(source)
	}

	emitLocked(entityLogger.SourceSystem, entityLogger.Info, "The logger has been initialized", "", 0)
	return nil
}

func Close() error {
	mu.Lock()
	defer mu.Unlock()

	var err error
	if commonFile != nil {
		if e := commonFile.Close(); e != nil {
			err = e
		}
		commonFile = nil
	}
	for name, f := range sourceFiles {
		if e := f.Close(); e != nil && err == nil {
			err = e
		}
		delete(sourceFiles, name)
	}
	return err
}
