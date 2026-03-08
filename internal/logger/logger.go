package logger

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

type Logger struct {
	logDir string
}

func New(logDir string) (*Logger, error) {
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, err
	}

	return &Logger{logDir: logDir}, nil
}

func (l *Logger) WriteLog(processName, logType, message string) error {
	filename := filepath.Join(l.logDir, fmt.Sprintf("%s.log", processName))
	
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logLine := fmt.Sprintf("[%s] [%s] %s\n", timestamp, logType, message)
	
	_, err = f.WriteString(logLine)
	return err
}

func (l *Logger) RotateLogs(processName string, maxSize int64) error {
	filename := filepath.Join(l.logDir, fmt.Sprintf("%s.log", processName))
	
	info, err := os.Stat(filename)
	if err != nil {
		return nil
	}

	if info.Size() > maxSize {
		backupName := filepath.Join(l.logDir, fmt.Sprintf("%s.%s.log", processName, time.Now().Format("20060102-150405")))
		if err := os.Rename(filename, backupName); err != nil {
			log.Printf("Failed to rotate log: %v", err)
		}
	}

	return nil
}

func (l *Logger) GetLogPath(processName string) string {
	return filepath.Join(l.logDir, fmt.Sprintf("%s.log", processName))
}
