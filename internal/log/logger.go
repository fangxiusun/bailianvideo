package log

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
)

var levelNames = map[Level]string{
	DEBUG: "DEBUG",
	INFO:  "INFO",
	WARN:  "WARN",
	ERROR: "ERROR",
}

type Logger struct {
	mu       sync.Mutex
	dir      string
	file     *os.File
	curDate  string
	minLevel Level
}

var defaultLogger *Logger

func Init(dataDir string) error {
	logDir := filepath.Join(dataDir, "logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("failed to create log dir: %w", err)
	}
	defaultLogger = &Logger{
		dir:      logDir,
		minLevel: DEBUG,
	}
	defaultLogger.rotate()
	Info("Application started, log dir: %s", logDir)
	return nil
}

func Close() {
	if defaultLogger != nil {
		Info("Application shutting down")
		defaultLogger.mu.Lock()
		if defaultLogger.file != nil {
			defaultLogger.file.Close()
		}
		defaultLogger.mu.Unlock()
	}
}

func SetMinLevel(level Level) {
	if defaultLogger != nil {
		defaultLogger.minLevel = level
	}
}

func (l *Logger) rotate() {
	today := time.Now().Format("2006-01-02")
	if l.curDate == today && l.file != nil {
		return
	}
	if l.file != nil {
		l.file.Close()
	}
	logPath := filepath.Join(l.dir, "bailianvideo-"+today+".log")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open log file: %v\n", err)
		return
	}
	l.file = f
	l.curDate = today
}

func (l *Logger) write(level Level, format string, args ...interface{}) {
	if level < l.minLevel {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	l.rotate()
	if l.file == nil {
		return
	}

	ts := time.Now().Format("2006-01-02 15:04:05.000")
	msg := fmt.Sprintf(format, args...)
	line := fmt.Sprintf("[%s] [%-5s] %s\n", ts, levelNames[level], msg)
	l.file.WriteString(line)
	l.file.Sync()
}

// Public API

func Debug(format string, args ...interface{}) {
	if defaultLogger != nil {
		defaultLogger.write(DEBUG, format, args...)
	}
}

func Info(format string, args ...interface{}) {
	if defaultLogger != nil {
		defaultLogger.write(INFO, format, args...)
	}
}

func Warn(format string, args ...interface{}) {
	if defaultLogger != nil {
		defaultLogger.write(WARN, format, args...)
	}
}

func Error(format string, args ...interface{}) {
	if defaultLogger != nil {
		defaultLogger.write(ERROR, format, args...)
	}
}

// GetLogDir returns the log directory path
func GetLogDir() string {
	if defaultLogger != nil {
		return defaultLogger.dir
	}
	return ""
}
