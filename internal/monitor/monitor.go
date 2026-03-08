package monitor

import (
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/process"
	"github.com/Lucifer07/procman/internal/models"
)

type Monitor struct {
	metrics map[int64]*models.ProcessMetrics
	mu      sync.RWMutex
}

func New() *Monitor {
	return &Monitor{
		metrics: make(map[int64]*models.ProcessMetrics),
	}
}

func (m *Monitor) UpdateMetrics(processID int64, pid int) error {
	if pid == 0 {
		return nil
	}

	proc, err := process.NewProcess(int32(pid))
	if err != nil {
		return err
	}

	cpuPercent, _ := proc.CPUPercent()
	memInfo, _ := proc.MemoryInfo()
	createTime, _ := proc.CreateTime()

	uptime := int64(0)
	if createTime > 0 {
		uptime = time.Now().Unix() - (createTime / 1000)
	}

	metrics := &models.ProcessMetrics{
		ProcessID:   processID,
		CPUPercent:  cpuPercent,
		MemoryMB:    float64(memInfo.RSS) / 1024 / 1024,
		Uptime:      uptime,
		LastChecked: time.Now(),
	}

	m.mu.Lock()
	m.metrics[processID] = metrics
	m.mu.Unlock()

	return nil
}

func (m *Monitor) GetMetrics(processID int64) *models.ProcessMetrics {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.metrics[processID]
}

func (m *Monitor) GetSystemMetrics() (*models.SystemMetrics, error) {
	cpuPercent, _ := cpu.Percent(0, false)
	memStats, _ := mem.VirtualMemory()

	return &models.SystemMetrics{
		CPUPercent:    cpuPercent[0],
		MemoryPercent: memStats.UsedPercent,
		MemoryUsedMB:  float64(memStats.Used) / 1024 / 1024,
		MemoryTotalMB: float64(memStats.Total) / 1024 / 1024,
		Timestamp:     time.Now(),
	}, nil
}
