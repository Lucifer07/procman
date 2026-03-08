package process

import (
	"os"
	"testing"
	"time"

	"github.com/Lucifer07/procman/internal/database"
	"github.com/Lucifer07/procman/internal/models"
)

func TestManager(t *testing.T) {
	// Setup test database
	dbPath := "test.db"
	defer os.Remove(dbPath)

	db, err := database.New(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mgr := NewManager(db)

	// Test adding a process
	p := &models.Process{
		Name:         "test-process",
		Command:      "sleep 10",
		AutoRestart:  false,
		MaxRestarts:  3,
		RestartDelay: 5,
		Env:          map[string]string{"TEST": "value"},
	}

	if err := mgr.AddProcess(p); err != nil {
		t.Fatalf("Failed to add process: %v", err)
	}

	// Test starting process
	if err := mgr.Start(p.ID); err != nil {
		t.Fatalf("Failed to start process: %v", err)
	}

	time.Sleep(1 * time.Second)

	// Test getting status
	status, err := mgr.GetStatus(p.ID)
	if err != nil {
		t.Fatalf("Failed to get status: %v", err)
	}

	if status.Status != models.StatusRunning {
		t.Errorf("Expected status running, got %s", status.Status)
	}

	if status.PID == 0 {
		t.Error("Expected non-zero PID")
	}

	// Test stopping process
	if err := mgr.Stop(p.ID); err != nil {
		t.Fatalf("Failed to stop process: %v", err)
	}

	time.Sleep(1 * time.Second)

	status, _ = mgr.GetStatus(p.ID)
	if status.Status != models.StatusStopped {
		t.Errorf("Expected status stopped, got %s", status.Status)
	}
}
