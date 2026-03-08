package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gopkg.in/yaml.v3"
	
	"github.com/Lucifer07/procman/internal/api"
	"github.com/Lucifer07/procman/internal/database"
	"github.com/Lucifer07/procman/internal/models"
	"github.com/Lucifer07/procman/internal/monitor"
	"github.com/Lucifer07/procman/internal/process"
)

type Config struct {
	Processes []struct {
		Name         string            `yaml:"name"`
		Command      string            `yaml:"command"`
		WorkingDir   string            `yaml:"working_dir"`
		AutoRestart  bool              `yaml:"autorestart"`
		MaxRestarts  int               `yaml:"max_restarts"`
		RestartDelay int               `yaml:"restart_delay"`
		Env          map[string]string `yaml:"env"`
		Group        string            `yaml:"group"`
	} `yaml:"processes"`
}

func main() {
	db, err := database.New("procman.db")
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	mgr := process.NewManager(db)
	mon := monitor.New()

	if err := mgr.LoadProcesses(); err != nil {
		log.Fatal("Failed to load processes:", err)
	}

	if _, err := os.Stat("config.yaml"); err == nil {
		loadConfigFile(db, mgr, "config.yaml")
	}

	handler := api.NewHandler(mgr, mon, db)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	r.Group(func(r chi.Router) {
		r.Use(api.BasicAuth("admin", "admin"))

		r.Get("/", handler.DashboardPage)
		r.Get("/processes", handler.ProcessesPage)
		r.Get("/process/{id}", handler.ProcessDetailPage)

		r.Route("/api", func(r chi.Router) {
			r.Get("/processes", handler.GetProcesses)
			r.Post("/process/start", handler.StartProcess)
			r.Post("/process/stop", handler.StopProcess)
			r.Post("/process/restart", handler.RestartProcess)
			r.Post("/process", handler.CreateProcess)
			r.Put("/process/{id}", handler.UpdateProcess)
			r.Delete("/process/{id}", handler.DeleteProcess)
			r.Get("/process/{id}/logs", handler.GetProcessLogs)
			r.Get("/process/{id}/logs/stream", handler.StreamProcessLogs)
			r.Get("/process/{id}/applogs", handler.GetAppLogs)
			r.Get("/system/metrics", handler.GetSystemMetrics)
			r.Get("/sse/processes", handler.SSEProcesses)
			r.Post("/load-env", handler.LoadEnvFile)
		})
	})

	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	fmt.Println("🚀 ProcMan starting on http://localhost:8080")
	fmt.Println("📝 Default credentials: admin / admin")
	
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}
}

func loadConfigFile(db *database.DB, mgr *process.Manager, filename string) {
	data, err := os.ReadFile(filename)
	if err != nil {
		log.Printf("Warning: Could not read config file: %v", err)
		return
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		log.Printf("Warning: Could not parse config file: %v", err)
		return
	}

	for _, pc := range config.Processes {
		existing, _ := db.GetAllProcesses()
		found := false
		for _, p := range existing {
			if p.Name == pc.Name {
				found = true
				break
			}
		}

		if !found {
			p := &models.Process{
				Name:         pc.Name,
				Command:      pc.Command,
				WorkingDir:   pc.WorkingDir,
				AutoRestart:  pc.AutoRestart,
				MaxRestarts:  pc.MaxRestarts,
				RestartDelay: pc.RestartDelay,
				Env:          pc.Env,
				Group:        pc.Group,
			}
			mgr.AddProcess(p)
			log.Printf("Loaded process from config: %s", pc.Name)
		}
	}
}
