package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
)

var (
	emitHookMu sync.RWMutex
	emitHook   func(entityLogger.LogEntry)
)

// SetEmitHook registers a callback that receives every log entry.
func SetEmitHook(fn func(entityLogger.LogEntry)) {
	emitHookMu.Lock()
	emitHook = fn
	emitHookMu.Unlock()
}

func notify(entry entityLogger.LogEntry) {
	emitHookMu.RLock()
	hook := emitHook
	emitHookMu.RUnlock()
	if hook != nil {
		hook(entry)
	}
}

func now() time.Time {
	return time.Now()
}

func Log(logType, msg string) {
	_, file, line, ok := runtime.Caller(1)
	if !ok {
		file, line = "", 0
	}

	source := sourceForFile(file)

	mu.Lock()
	entry := emitLocked(source, logType, msg, file, line)
	mu.Unlock()

	notify(entry)
}

func emitLocked(source, logType, msg, file string, line int) entityLogger.LogEntry {
	if source == "" {
		source = entityLogger.SourceSystem
	}

	cleanMsg := strings.ReplaceAll(strings.TrimRight(msg, "\r\n"), "\r\n", " ")
	cleanMsg = strings.ReplaceAll(cleanMsg, "\n", " ")

	location := ""
	locationSuffix := ""
	if file != "" {
		location = fmt.Sprintf("%s:%d", filepath.Base(file), line)
		locationSuffix = " (" + location + ")"
	}

	timeStr := now().Format("2006/01/02 15:04:05")
	entry := fmt.Sprintf("%s [%s]: [%s] %s%s",
		timeStr, source, logType, cleanMsg, locationSuffix)

	if commonFile != nil {
		_, _ = commonFile.WriteString(entry + "\n")
	}

	if source != entityLogger.SourceSystem {
		if f := sourceFileLocked(source); f != nil {
			_, _ = f.WriteString(entry + "\n")
		}
	}

	if devMode {
		fmt.Fprintln(os.Stdout, entry)
	}

	return entityLogger.LogEntry{
		Time:     timeStr,
		Source:   source,
		Type:     logType,
		Msg:      cleanMsg,
		Location: location,
	}
}

func sourceFileLocked(source string) *os.File {
	if f, ok := sourceFiles[source]; ok {
		return f
	}

	path := filepath.Join(sessionDir, fmt.Sprintf("%s-%s.log", source, timestamp))
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil
	}
	sourceFiles[source] = f
	return f
}

type sourceWriter struct{}

func (sourceWriter) Write(p []byte) (int, error) {
	file, line := externalCaller()
	source := sourceForFile(file)

	mu.Lock()
	entry := emitLocked(source, entityLogger.Info, string(p), file, line)
	mu.Unlock()

	notify(entry)

	return len(p), nil
}

func externalCaller() (string, int) {
	pcs := make([]uintptr, 32)
	n := runtime.Callers(2, pcs)
	frames := runtime.CallersFrames(pcs[:n])

	for {
		frame, more := frames.Next()
		name := frame.Function
		normalizedFile := strings.ReplaceAll(frame.File, "\\", "/")
		isLogger := strings.Contains(name, "/internal/usecase/logger.")
		isStdLog := strings.HasPrefix(name, "log.") || strings.HasSuffix(normalizedFile, "/log/log.go")
		isRuntime := strings.HasPrefix(name, "runtime.")
		if !isLogger && !isStdLog && !isRuntime {
			return frame.File, frame.Line
		}
		if !more {
			break
		}
	}
	return "", 0
}
