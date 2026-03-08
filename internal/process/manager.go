package process

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/Lucifer07/procman/internal/config"
	"github.com/Lucifer07/procman/internal/database"
	"github.com/Lucifer07/procman/internal/models"
	"github.com/Lucifer07/procman/internal/webhook"
)

type Manager struct {
	db        *database.DB
	processes map[int64]*ManagedProcess
	mu        sync.RWMutex
	webhook   *webhook.WebhookClient
}

type ManagedProcess struct {
	Config       *models.Process
	Cmd          *exec.Cmd
	Status       models.ProcessStatus
	PID          int
	StartTime    *time.Time
	RestartCount int
	stopChan     chan struct{}
	stopped      bool
	mu           sync.RWMutex
}

func NewManager(db *database.DB) *Manager {
	return &Manager{
		db:        db,
		processes: make(map[int64]*ManagedProcess),
		webhook:   webhook.NewClient(),
	}
}

func (m *Manager) LoadProcesses() error {
	processes, err := m.db.GetAllProcesses()
	if err != nil {
		return err
	}

	for _, p := range processes {
		mp := &ManagedProcess{
			Config:   p,
			Status:   models.StatusStopped,
			stopChan: make(chan struct{}),
		}
		m.mu.Lock()
		m.processes[p.ID] = mp
		m.mu.Unlock()
	}

	return nil
}

func (m *Manager) Start(processID int64) error {
	m.mu.RLock()
	mp, exists := m.processes[processID]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("process not found")
	}

	mp.mu.Lock()
	defer mp.mu.Unlock()

	if mp.Status == models.StatusRunning {
		return fmt.Errorf("process already running")
	}

	return m.startProcess(mp)
}

func (m *Manager) startProcess(mp *ManagedProcess) error {
	if mp.stopped {
		mp.stopChan = make(chan struct{})
		mp.stopped = false
	}

	mp.Status = models.StatusStarting

	// Log command yang akan dijalankan
	m.db.AddLog(mp.Config.ID, "info", fmt.Sprintf("Starting process: %s", mp.Config.Command))
	if mp.Config.WorkingDir != "" {
		m.db.AddLog(mp.Config.ID, "info", fmt.Sprintf("Working directory: %s", mp.Config.WorkingDir))
	}

	cmd := exec.Command(getShellCommand(), append(getShellArgs(), mp.Config.Command)...)

	// Set process group to allow killing entire process tree (platform-specific)
	m.setProcessGroup(cmd)

	if mp.Config.WorkingDir != "" {
		cmd.Dir = mp.Config.WorkingDir
		// Validasi working directory exists
		if _, err := os.Stat(mp.Config.WorkingDir); os.IsNotExist(err) {
			mp.Status = models.StatusFailed
			errMsg := fmt.Sprintf("Working directory does not exist: %s", mp.Config.WorkingDir)
			m.db.AddLog(mp.Config.ID, "error", errMsg)
			return fmt.Errorf("working directory does not exist: %s", mp.Config.WorkingDir)
		}

		// Auto-load .env file if exists in working directory
		envFilePath := filepath.Join(mp.Config.WorkingDir, ".env")
		if _, err := os.Stat(envFilePath); err == nil {
			m.db.AddLog(mp.Config.ID, "info", fmt.Sprintf("Found .env file: %s", envFilePath))
			envFromFile, err := config.LoadEnvFile(envFilePath)
			if err != nil {
				m.db.AddLog(mp.Config.ID, "warn", fmt.Sprintf("Failed to load .env file: %v", err))
			} else {
				m.db.AddLog(mp.Config.ID, "info", fmt.Sprintf("Loaded %d variables from .env file", len(envFromFile)))
				// Merge with existing env (config env takes precedence)
				mp.Config.Env = config.MergeEnv(envFromFile, mp.Config.Env)
			}
		}
	}

	cmd.Env = os.Environ()
	for k, v := range mp.Config.Env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
		m.db.AddLog(mp.Config.ID, "debug", fmt.Sprintf("ENV: %s=%s", k, v))
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		mp.Status = models.StatusFailed
		m.db.AddLog(mp.Config.ID, "error", fmt.Sprintf("Failed to create stdout pipe: %v", err))
		return err
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		mp.Status = models.StatusFailed
		m.db.AddLog(mp.Config.ID, "error", fmt.Sprintf("Failed to create stderr pipe: %v", err))
		return err
	}

	if err := cmd.Start(); err != nil {
		mp.Status = models.StatusFailed
		errMsg := fmt.Sprintf("Failed to start process: %v", err)
		m.db.AddLog(mp.Config.ID, "error", errMsg)
		m.db.AddLog(mp.Config.ID, "error", fmt.Sprintf("Command: %s", mp.Config.Command))
		return fmt.Errorf("failed to start process: %v", err)
	}

	mp.Cmd = cmd
	mp.PID = cmd.Process.Pid
	now := time.Now()
	mp.StartTime = &now
	mp.Status = models.StatusRunning

	m.db.AddLog(mp.Config.ID, "info", fmt.Sprintf("✅ Process started successfully with PID %d", mp.PID))

	go m.captureOutput(mp, stdout, "stdout")
	go m.captureOutput(mp, stderr, "stderr")
	go m.monitorProcess(mp)

	go func() {
		if mp.Config.WebhookURL != "" {
			event := webhook.CreateEvent("process.started", mp.Config, map[string]interface{}{
				"pid": mp.PID,
			})
			if err := m.webhook.SendWebhook(mp.Config.WebhookURL, event); err != nil {
				m.db.AddLog(mp.Config.ID, "warn", fmt.Sprintf("Failed to send webhook: %v", err))
			}
		}
	}()

	return nil
}

func (m *Manager) captureOutput(mp *ManagedProcess, reader io.Reader, logType string) {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()
		m.db.AddLog(mp.Config.ID, logType, line)
	}
}

func (m *Manager) monitorProcess(mp *ManagedProcess) {
	err := mp.Cmd.Wait()

	mp.mu.Lock()
	defer mp.mu.Unlock()

	if mp.stopped {
		mp.Status = models.StatusStopped
		m.db.AddLog(mp.Config.ID, "info", "Process stopped gracefully")
		return
	}

	// Get exit code
	exitCode := 0
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			exitCode = exitError.ExitCode()
		}
	}

	mp.Status = models.StatusFailed

	// Log detail error
	if err != nil {
		m.db.AddLog(mp.Config.ID, "error", fmt.Sprintf("❌ Process exited with error: %v", err))
		m.db.AddLog(mp.Config.ID, "error", fmt.Sprintf("Exit code: %d", exitCode))
	} else {
		m.db.AddLog(mp.Config.ID, "warn", fmt.Sprintf("Process exited normally with code: %d", exitCode))
	}

	go func() {
		if mp.Config.WebhookURL != "" {
			event := webhook.CreateEvent("process.crashed", mp.Config, map[string]interface{}{
				"exit_code": exitCode,
				"error":     err.Error(),
			})
			if err := m.webhook.SendWebhook(mp.Config.WebhookURL, event); err != nil {
				m.db.AddLog(mp.Config.ID, "warn", fmt.Sprintf("Failed to send webhook: %v", err))
			}
		}
	}()

	if mp.Config.AutoRestart && mp.RestartCount < mp.Config.MaxRestarts {
		mp.RestartCount++
		m.db.AddLog(mp.Config.ID, "info", fmt.Sprintf("🔄 Auto-restarting (attempt %d/%d) in %d seconds...",
			mp.RestartCount, mp.Config.MaxRestarts, mp.Config.RestartDelay))

		go func() {
			if mp.Config.WebhookURL != "" {
				event := webhook.CreateEvent("process.restart_attempt", mp.Config, map[string]interface{}{
					"attempt":       mp.RestartCount,
					"max_attempts":  mp.Config.MaxRestarts,
					"delay_seconds": mp.Config.RestartDelay,
				})
				if err := m.webhook.SendWebhook(mp.Config.WebhookURL, event); err != nil {
					m.db.AddLog(mp.Config.ID, "warn", fmt.Sprintf("Failed to send webhook: %v", err))
				}
			}
		}()

		time.Sleep(time.Duration(mp.Config.RestartDelay) * time.Second)

		if err := m.startProcess(mp); err != nil {
			m.db.AddLog(mp.Config.ID, "error", fmt.Sprintf("Failed to restart: %v", err))
		}
	} else if mp.Config.AutoRestart {
		m.db.AddLog(mp.Config.ID, "error",
			fmt.Sprintf("❌ Max restart limit reached (%d/%d). Process will not restart.",
				mp.RestartCount, mp.Config.MaxRestarts))

		go func() {
			if mp.Config.WebhookURL != "" {
				event := webhook.CreateEvent("process.restart_limit_reached", mp.Config, map[string]interface{}{
					"restart_count": mp.RestartCount,
					"max_restarts":  mp.Config.MaxRestarts,
				})
				if err := m.webhook.SendWebhook(mp.Config.WebhookURL, event); err != nil {
					m.db.AddLog(mp.Config.ID, "warn", fmt.Sprintf("Failed to send webhook: %v", err))
				}
			}
		}()
	}
}

func (m *Manager) Stop(processID int64) error {
	m.mu.RLock()
	mp, exists := m.processes[processID]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("process not found")
	}

	mp.mu.Lock()
	defer mp.mu.Unlock()

	if mp.Status != models.StatusRunning {
		return fmt.Errorf("process not running")
	}

	m.db.AddLog(mp.Config.ID, "info", fmt.Sprintf("Stopping process (PID: %d)...", mp.PID))

	mp.stopped = true
	close(mp.stopChan)

	if mp.Cmd != nil && mp.Cmd.Process != nil {
		// Send termination signal (platform-specific: SIGTERM on Unix, Ctrl+Break on Windows)
		m.db.AddLog(mp.Config.ID, "info", "Sending termination signal...")
		m.terminateProcess(mp)

		// Wait a bit for graceful shutdown (platform-specific delay)
		time.Sleep(m.getGracefulShutdownDelay())

		done := make(chan error, 1)
		go func() {
			done <- mp.Cmd.Wait()
		}()

		select {
		case <-time.After(10 * time.Second):
			m.db.AddLog(mp.Config.ID, "warn", "Process did not stop gracefully, sending kill signal...")
			pid := mp.Cmd.Process.Pid

			// Kill the entire process group (platform-specific)
			m.killProcessGroup(mp)

			// Also kill the main process directly
			mp.Cmd.Process.Kill()

			// Wait for the process to actually die after kill
			<-done
			m.db.AddLog(mp.Config.ID, "info", "Process killed with kill signal")

			// Verify process is actually dead
			if !m.verifyProcessDead(pid) {
				m.db.AddLog(mp.Config.ID, "warn", "Process still running after kill signal, forcing termination")
				mp.Cmd.Process.Kill()
				time.Sleep(500 * time.Millisecond)
			}
		case err := <-done:
			if err != nil {
				m.db.AddLog(mp.Config.ID, "info", fmt.Sprintf("Process stopped (exit code: %d)", m.getExitCode(err)))
			} else {
				m.db.AddLog(mp.Config.ID, "info", "Process stopped gracefully (exit code: 0)")
			}
		}
	}

	mp.Status = models.StatusStopped
	pid := mp.PID
	mp.PID = 0
	mp.StartTime = nil

	go func() {
		if mp.Config.WebhookURL != "" {
			event := webhook.CreateEvent("process.stopped", mp.Config, map[string]interface{}{
				"pid": pid,
			})
			if err := m.webhook.SendWebhook(mp.Config.WebhookURL, event); err != nil {
				m.db.AddLog(mp.Config.ID, "warn", fmt.Sprintf("Failed to send webhook: %v", err))
			}
		}
	}()

	return nil
}

func (m *Manager) Restart(processID int64) error {
	if err := m.Stop(processID); err != nil && err.Error() != "process not running" {
		return err
	}
	time.Sleep(1 * time.Second)
	return m.Start(processID)
}

func (m *Manager) GetStatus(processID int64) (*models.Process, error) {
	m.mu.RLock()
	mp, exists := m.processes[processID]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("process not found")
	}

	mp.mu.RLock()
	defer mp.mu.RUnlock()

	p := *mp.Config
	p.Status = mp.Status
	p.PID = mp.PID
	p.StartTime = mp.StartTime
	p.RestartCount = mp.RestartCount

	return &p, nil
}

func (m *Manager) GetAllStatus() ([]*models.Process, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var processes []*models.Process
	for _, mp := range m.processes {
		mp.mu.RLock()
		p := *mp.Config
		p.Status = mp.Status
		p.PID = mp.PID
		p.StartTime = mp.StartTime
		p.RestartCount = mp.RestartCount
		mp.mu.RUnlock()

		processes = append(processes, &p)
	}

	return processes, nil
}

func (m *Manager) AddProcess(p *models.Process) error {
	if err := m.db.CreateProcess(p); err != nil {
		return err
	}

	mp := &ManagedProcess{
		Config:   p,
		Status:   models.StatusStopped,
		stopChan: make(chan struct{}),
	}

	m.mu.Lock()
	m.processes[p.ID] = mp
	m.mu.Unlock()

	return nil
}

func (m *Manager) ReloadProcess(processID int64) error {
	// Get updated config from database
	p, err := m.db.GetProcess(processID)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if mp, exists := m.processes[processID]; exists {
		// Update config but keep runtime state
		oldStatus := mp.Status
		oldPID := mp.PID
		oldStartTime := mp.StartTime
		oldRestartCount := mp.RestartCount

		mp.Config = p
		mp.Status = oldStatus
		mp.PID = oldPID
		mp.StartTime = oldStartTime
		mp.RestartCount = oldRestartCount
	}

	return nil
}

func (m *Manager) DeleteProcess(processID int64) error {
	m.Stop(processID)

	m.mu.Lock()
	delete(m.processes, processID)
	m.mu.Unlock()

	return m.db.DeleteProcess(processID)
}
