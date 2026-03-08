package database

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/Lucifer07/procman/internal/models"
	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	conn *sql.DB
}

func New(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		return nil, err
	}

	return db, nil
}

func (db *DB) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS processes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT UNIQUE NOT NULL,
		command TEXT NOT NULL,
		working_dir TEXT,
		autorestart BOOLEAN DEFAULT 1,
		max_restarts INTEGER DEFAULT 3,
		restart_delay INTEGER DEFAULT 5,
		env TEXT,
		process_group TEXT,
		app_log_path TEXT,
		webhook_url TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS process_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		process_id INTEGER NOT NULL,
		log_type TEXT NOT NULL,
		message TEXT NOT NULL,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (process_id) REFERENCES processes(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_logs_process_id ON process_logs(process_id);
	CREATE INDEX IF NOT EXISTS idx_logs_timestamp ON process_logs(timestamp);
	`

	if _, err := db.conn.Exec(schema); err != nil {
		return err
	}

	// Add app_log_path column if it doesn't exist (for existing databases)
	db.conn.Exec(`ALTER TABLE processes ADD COLUMN app_log_path TEXT`)

	// Add webhook_url column if it doesn't exist (for existing databases)
	db.conn.Exec(`ALTER TABLE processes ADD COLUMN webhook_url TEXT`)

	return nil
}

func (db *DB) CreateProcess(p *models.Process) error {
	envJSON, _ := json.Marshal(p.Env)

	result, err := db.conn.Exec(`
		INSERT INTO processes (name, command, working_dir, autorestart, max_restarts, restart_delay, env, process_group, app_log_path, webhook_url)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, p.Name, p.Command, p.WorkingDir, p.AutoRestart, p.MaxRestarts, p.RestartDelay, string(envJSON), p.Group, p.AppLogPath, p.WebhookURL)

	if err != nil {
		return err
	}

	id, _ := result.LastInsertId()
	p.ID = id
	return nil
}

func (db *DB) GetProcess(id int64) (*models.Process, error) {
	var p models.Process
	var envJSON string
	var appLogPath sql.NullString
	var webhookURL sql.NullString

	err := db.conn.QueryRow(`
		SELECT id, name, command, working_dir, autorestart, max_restarts, restart_delay, env, process_group, app_log_path, webhook_url, created_at, updated_at
		FROM processes WHERE id = ?
	`, id).Scan(&p.ID, &p.Name, &p.Command, &p.WorkingDir, &p.AutoRestart, &p.MaxRestarts, &p.RestartDelay, &envJSON, &p.Group, &appLogPath, &webhookURL, &p.CreatedAt, &p.UpdatedAt)

	if err != nil {
		return nil, err
	}

	json.Unmarshal([]byte(envJSON), &p.Env)
	if appLogPath.Valid {
		p.AppLogPath = appLogPath.String
	}
	if webhookURL.Valid {
		p.WebhookURL = webhookURL.String
	}
	return &p, nil
}

func (db *DB) GetAllProcesses() ([]*models.Process, error) {
	rows, err := db.conn.Query(`
		SELECT id, name, command, working_dir, autorestart, max_restarts, restart_delay, env, process_group, app_log_path, webhook_url, created_at, updated_at
		FROM processes ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var processes []*models.Process
	for rows.Next() {
		var p models.Process
		var envJSON string
		var appLogPath sql.NullString
		var webhookURL sql.NullString

		err := rows.Scan(&p.ID, &p.Name, &p.Command, &p.WorkingDir, &p.AutoRestart, &p.MaxRestarts, &p.RestartDelay, &envJSON, &p.Group, &appLogPath, &webhookURL, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			continue
		}

		json.Unmarshal([]byte(envJSON), &p.Env)
		if appLogPath.Valid {
			p.AppLogPath = appLogPath.String
		}
		if webhookURL.Valid {
			p.WebhookURL = webhookURL.String
		}
		processes = append(processes, &p)
	}

	return processes, nil
}

func (db *DB) UpdateProcess(p *models.Process) error {
	envJSON, _ := json.Marshal(p.Env)

	_, err := db.conn.Exec(`
		UPDATE processes
		SET name=?, command=?, working_dir=?, autorestart=?, max_restarts=?, restart_delay=?, env=?, process_group=?, app_log_path=?, webhook_url=?, updated_at=?
		WHERE id=?
	`, p.Name, p.Command, p.WorkingDir, p.AutoRestart, p.MaxRestarts, p.RestartDelay, string(envJSON), p.Group, p.AppLogPath, p.WebhookURL, time.Now(), p.ID)

	return err
}

func (db *DB) DeleteProcess(id int64) error {
	_, err := db.conn.Exec("DELETE FROM processes WHERE id = ?", id)
	return err
}

func (db *DB) AddLog(processID int64, logType, message string) error {
	_, err := db.conn.Exec(`
		INSERT INTO process_logs (process_id, log_type, message) VALUES (?, ?, ?)
	`, processID, logType, message)
	return err
}

func (db *DB) GetLogs(processID int64, limit int) ([]map[string]interface{}, error) {
	rows, err := db.conn.Query(`
		SELECT log_type, message, timestamp FROM process_logs 
		WHERE process_id = ? ORDER BY timestamp DESC LIMIT ?
	`, processID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []map[string]interface{}
	for rows.Next() {
		var logType, message, timestamp string
		rows.Scan(&logType, &message, &timestamp)
		logs = append(logs, map[string]interface{}{
			"type":      logType,
			"message":   message,
			"timestamp": timestamp,
		})
	}

	return logs, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}
