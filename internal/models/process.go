package models

import "time"

type ProcessStatus string

const (
	StatusStopped  ProcessStatus = "stopped"
	StatusRunning  ProcessStatus = "running"
	StatusFailed   ProcessStatus = "failed"
	StatusStarting ProcessStatus = "starting"
)

type Process struct {
	ID           int64             `json:"id"`
	Name         string            `json:"name"`
	Command      string            `json:"command"`
	WorkingDir   string            `json:"working_dir"`
	AutoRestart  bool              `json:"autorestart"`
	MaxRestarts  int               `json:"max_restarts"`
	RestartDelay int               `json:"restart_delay"`
	Env          map[string]string `json:"env"`
	Group        string            `json:"group"`
	AppLogPath   string            `json:"app_log_path"`
	WebhookURL   string            `json:"webhook_url"`
	Status       ProcessStatus     `json:"status"`
	PID          int               `json:"pid"`
	RestartCount int               `json:"restart_count"`
	StartTime    *time.Time        `json:"start_time"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

type ProcessMetrics struct {
	ProcessID   int64     `json:"process_id"`
	CPUPercent  float64   `json:"cpu_percent"`
	MemoryMB    float64   `json:"memory_mb"`
	Uptime      int64     `json:"uptime"`
	LastChecked time.Time `json:"last_checked"`
}

type SystemMetrics struct {
	CPUPercent    float64   `json:"cpu_percent"`
	MemoryPercent float64   `json:"memory_percent"`
	MemoryUsedMB  float64   `json:"memory_used_mb"`
	MemoryTotalMB float64   `json:"memory_total_mb"`
	ProcessCount  int       `json:"process_count"`
	Timestamp     time.Time `json:"timestamp"`
}
