package utils

import (
	"log"
	"os"
)

const (
	LevelError = "error"
	LevelWarn  = "warn"
	LevelInfo  = "info"
	LevelDebug = "debug"
)

type Logger struct {
	level string
	log   *log.Logger
}

func NewLogger(level string) *Logger {
	return &Logger{
		level: level,
		log:   log.New(os.Stdout, "", log.LstdFlags|log.Lshortfile),
	}
}

func (l *Logger) Info(msg string, keyvals ...interface{}) {
	if l.shouldLog(LevelInfo) {
		l.log.Printf("[INFO] %s %v", msg, keyvals)
	}
}

func (l *Logger) Warn(msg string, keyvals ...interface{}) {
	if l.shouldLog(LevelWarn) {
		l.log.Printf("[WARN] %s %v", msg, keyvals)
	}
}

func (l *Logger) Error(msg string, err error, keyvals ...interface{}) {
	if l.shouldLog(LevelError) {
		l.log.Printf("[ERROR] %s: %v %v", msg, err, keyvals)
	}
}

func (l *Logger) Debug(msg string, keyvals ...interface{}) {
	if l.shouldLog(LevelDebug) {
		l.log.Printf("[DEBUG] %s %v", msg, keyvals)
	}
}

func (l *Logger) shouldLog(messageLevel string) bool {
	levels := map[string]int{
		LevelError: 1,
		LevelWarn:  2,
		LevelInfo:  3,
		LevelDebug: 4,
	}
	currentLevel := levels[l.level]
	if currentLevel == 0 {
		currentLevel = 3
	}
	return levels[messageLevel] <= currentLevel
}
