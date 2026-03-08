package api

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/Lucifer07/procman/internal/config"
	"github.com/Lucifer07/procman/internal/database"
	"github.com/Lucifer07/procman/internal/models"
	"github.com/Lucifer07/procman/internal/monitor"
	"github.com/Lucifer07/procman/internal/process"
)

type Handler struct {
	manager  *process.Manager
	monitor  *monitor.Monitor
	db       *database.DB
	templates *template.Template
}

func NewHandler(mgr *process.Manager, mon *monitor.Monitor, db *database.DB) *Handler {
	// Create template with functions first
	tmpl := template.New("").Funcs(template.FuncMap{
		"jsonEncode": func(v interface{}) string {
			if v == nil {
				return "{}"
			}
			b, err := json.Marshal(v)
			if err != nil {
				return "{}"
			}
			return string(b)
		},
	})
	
	// Parse all templates
	tmpl = template.Must(tmpl.ParseGlob("web/templates/*.html"))
	
	return &Handler{
		manager:  mgr,
		monitor:  mon,
		db:       db,
		templates: tmpl,
	}
}

func (h *Handler) GetProcesses(w http.ResponseWriter, r *http.Request) {
	processes, err := h.manager.GetAllStatus()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	for _, p := range processes {
		if p.PID > 0 {
			h.monitor.UpdateMetrics(p.ID, p.PID)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(processes)
}

func (h *Handler) StartProcess(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID int64 `json:"id"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.manager.Start(req.ID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "started"})
}

func (h *Handler) StopProcess(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID int64 `json:"id"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.manager.Stop(req.ID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "stopped"})
}

func (h *Handler) RestartProcess(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID int64 `json:"id"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.manager.Restart(req.ID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "restarted"})
}

func (h *Handler) GetProcessLogs(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	limit := 100
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		limit, _ = strconv.Atoi(limitStr)
	}

	logs, err := h.db.GetLogs(id, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logs)
}

func (h *Handler) StreamProcessLogs(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	lastCount := 0

	for {
		select {
		case <-ticker.C:
			logs, err := h.db.GetLogs(id, 50)
			if err != nil {
				continue
			}

			// Only send if there are new logs
			if len(logs) > lastCount {
				data, _ := json.Marshal(logs)
				fmt.Fprintf(w, "data: %s\n\n", data)
				w.(http.Flusher).Flush()
				lastCount = len(logs)
			}

		case <-r.Context().Done():
			return
		}
	}
}

func (h *Handler) GetSystemMetrics(w http.ResponseWriter, r *http.Request) {
	metrics, err := h.monitor.GetSystemMetrics()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	processes, _ := h.manager.GetAllStatus()
	metrics.ProcessCount = len(processes)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

func (h *Handler) CreateProcess(w http.ResponseWriter, r *http.Request) {
	var p models.Process
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()

	if err := h.manager.AddProcess(&p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(p)
}

func (h *Handler) UpdateProcess(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var p models.Process
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	p.ID = id
	p.UpdatedAt = time.Now()

	if err := h.db.UpdateProcess(&p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Reload process in manager
	h.manager.ReloadProcess(id)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(p)
}

func (h *Handler) DeleteProcess(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if err := h.manager.DeleteProcess(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})
}

func (h *Handler) DashboardPage(w http.ResponseWriter, r *http.Request) {
	if err := h.templates.ExecuteTemplate(w, "dashboard.html", nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) ProcessesPage(w http.ResponseWriter, r *http.Request) {
	processes, _ := h.manager.GetAllStatus()
	
	for _, p := range processes {
		if p.PID > 0 {
			h.monitor.UpdateMetrics(p.ID, p.PID)
		}
	}

	data := map[string]interface{}{
		"Processes": processes,
		"Monitor":   h.monitor,
	}
	
	if err := h.templates.ExecuteTemplate(w, "processes.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) ProcessDetailPage(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, _ := strconv.ParseInt(idStr, 10, 64)
	
	p, err := h.manager.GetStatus(id)
	if err != nil {
		http.Error(w, "Process not found", http.StatusNotFound)
		return
	}

	if p.PID > 0 {
		h.monitor.UpdateMetrics(p.ID, p.PID)
	}

	logs, _ := h.db.GetLogs(id, 50)
	metrics := h.monitor.GetMetrics(id)

	data := map[string]interface{}{
		"Process": p,
		"Logs":    logs,
		"Metrics": metrics,
	}
	
	if err := h.templates.ExecuteTemplate(w, "process-detail.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) SSEProcesses(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			processes, _ := h.manager.GetAllStatus()
			for _, p := range processes {
				if p.PID > 0 {
					h.monitor.UpdateMetrics(p.ID, p.PID)
				}
			}

			data, _ := json.Marshal(processes)
			fmt.Fprintf(w, "data: %s\n\n", data)
			w.(http.Flusher).Flush()

		case <-r.Context().Done():
			return
		}
	}
}

func (h *Handler) LoadEnvFile(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FilePath string `json:"file_path"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Load .env file
	env, err := config.LoadEnvFile(req.FilePath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to load .env file: %v", err), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"env":   env,
		"count": len(env),
	})
}

func (h *Handler) GetAppLogs(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	// Get process to find app_log_path
	p, err := h.db.GetProcess(id)
	if err != nil {
		http.Error(w, "Process not found", http.StatusNotFound)
		return
	}

	if p.AppLogPath == "" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": "No app log path configured",
		})
		return
	}

	// Read last 100 lines from the log file
	lines, err := readLastLines(p.AppLogPath, 100)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": fmt.Sprintf("Failed to read log file: %v", err),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"lines": lines,
	})
}

// readLastLines reads the last n lines from a file
func readLastLines(filePath string, n int) ([]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Get file size
	stat, err := file.Stat()
	if err != nil {
		return nil, err
	}

	// If file is empty
	if stat.Size() == 0 {
		return []string{}, nil
	}

	// Read file in chunks from the end
	const chunkSize = 8192
	var lines []string
	var buffer []byte
	
	// Start from the end
	offset := stat.Size()
	
	for len(lines) < n && offset > 0 {
		// Calculate how much to read
		readSize := chunkSize
		if offset < int64(chunkSize) {
			readSize = int(offset)
		}
		
		offset -= int64(readSize)
		
		// Read chunk
		chunk := make([]byte, readSize)
		_, err := file.ReadAt(chunk, offset)
		if err != nil {
			return nil, err
		}
		
		// Prepend to buffer
		buffer = append(chunk, buffer...)
		
		// Split into lines
		allLines := []string{}
		currentLine := ""
		for i := len(buffer) - 1; i >= 0; i-- {
			if buffer[i] == '\n' {
				if currentLine != "" {
					allLines = append([]string{currentLine}, allLines...)
					currentLine = ""
				}
			} else {
				currentLine = string(buffer[i]) + currentLine
			}
		}
		
		// Add remaining
		if currentLine != "" {
			allLines = append([]string{currentLine}, allLines...)
		}
		
		lines = allLines
	}
	
	// Return last n lines
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	
	return lines, nil
}
