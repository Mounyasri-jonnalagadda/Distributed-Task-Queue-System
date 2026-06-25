package logger

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

// Level represents log level
type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
)

// Logger provides structured logging
type Logger struct {
	level Level
}

// New creates a new logger instance
func New(levelStr string) *Logger {
	level := INFO
	switch strings.ToLower(levelStr) {
	case "debug":
		level = DEBUG
	case "info":
		level = INFO
	case "warn":
		level = WARN
	case "error":
		level = ERROR
	}
	return &Logger{level: level}
}

// Debug logs debug message
func (l *Logger) Debug(msg string, fields ...interface{}) {
	if l.level <= DEBUG {
		l.log("DEBUG", msg, fields...)
	}
}

// Info logs info message
func (l *Logger) Info(msg string, fields ...interface{}) {
	if l.level <= INFO {
		l.log("INFO", msg, fields...)
	}
}

// Warn logs warning message
func (l *Logger) Warn(msg string, fields ...interface{}) {
	if l.level <= WARN {
		l.log("WARN", msg, fields...)
	}
}

// Error logs error message
func (l *Logger) Error(msg string, fields ...interface{}) {
	if l.level <= ERROR {
		l.log("ERROR", msg, fields...)
	}
}

func (l *Logger) log(level, msg string, fields ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05.000")
	prefix := fmt.Sprintf("[%s] %s", timestamp, level)
	
	logMsg := msg
	if len(fields) > 0 {
		logMsg = fmt.Sprintf("%s %v", msg, fields)
	}
	
	log.Printf("%s %s", prefix, logMsg)
}
