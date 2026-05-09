package bookmark

import (
	"sync"
	"time"
)

// ScanTaskStatus 扫描任务状态
type ScanTaskStatus string

const (
	ScanTaskStatusPending   ScanTaskStatus = "pending"   // 等待中
	ScanTaskStatusRunning   ScanTaskStatus = "running"   // 运行中
	ScanTaskStatusCompleted ScanTaskStatus = "completed" // 已完成
	ScanTaskStatusCancelled ScanTaskStatus = "cancelled" // 已取消
	ScanTaskStatusFailed    ScanTaskStatus = "failed"    // 失败
)

// ScanTask 扫描任务
type ScanTask struct {
	TaskID        string         `json:"taskId"`
	UserID        int            `json:"userId"`
	Status        ScanTaskStatus `json:"status"`
	TotalCount    int            `json:"totalCount"`
	ScannedCount  int            `json:"scannedCount"`
	FailedCount   int            `json:"failedCount"`
	CurrentIndex  int            `json:"currentIndex"`
	CurrentURL    string         `json:"currentUrl"`
	StartTime     time.Time      `json:"startTime"`
	EndTime       *time.Time     `json:"endTime,omitempty"`
	Error         string         `json:"error,omitempty"`
	cancelChan    chan struct{}  `json:"-"`
}

// ScanTaskManager 扫描任务管理器
type ScanTaskManager struct {
	tasks map[int]*ScanTask // userID -> task
	mu    sync.RWMutex
}

var taskManager = &ScanTaskManager{
	tasks: make(map[int]*ScanTask),
}

// GetScanTaskManager 获取任务管理器实例
func GetScanTaskManager() *ScanTaskManager {
	return taskManager
}

// GetOrCreateTask 获取或创建任务
func (m *ScanTaskManager) GetOrCreateTask(userID int) (*ScanTask, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 检查是否已有进行中的任务
	if task, exists := m.tasks[userID]; exists {
		if task.Status == ScanTaskStatusRunning || task.Status == ScanTaskStatusPending {
			return task, false
		}
	}

	// 创建新任务
	taskID := generateTaskID()
	task := &ScanTask{
		TaskID:     taskID,
		UserID:     userID,
		Status:     ScanTaskStatusPending,
		cancelChan: make(chan struct{}),
		StartTime:  time.Now(),
	}
	m.tasks[userID] = task
	return task, true
}

// GetTask 获取用户任务
func (m *ScanTaskManager) GetTask(userID int) (*ScanTask, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	task, exists := m.tasks[userID]
	return task, exists
}

// UpdateTaskProgress 更新任务进度
func (m *ScanTaskManager) UpdateTaskProgress(userID int, currentIndex int, currentURL string, scannedCount int, failedCount int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if task, exists := m.tasks[userID]; exists {
		task.CurrentIndex = currentIndex
		task.CurrentURL = currentURL
		task.ScannedCount = scannedCount
		task.FailedCount = failedCount
	}
}

// UpdateTaskStatus 更新任务状态
func (m *ScanTaskManager) UpdateTaskStatus(userID int, status ScanTaskStatus, errMsg string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if task, exists := m.tasks[userID]; exists {
		task.Status = status
		if errMsg != "" {
			task.Error = errMsg
		}
		if status == ScanTaskStatusCompleted || status == ScanTaskStatusCancelled || status == ScanTaskStatusFailed {
			now := time.Now()
			task.EndTime = &now
		}
	}
}

// CancelTask 取消任务
func (m *ScanTaskManager) CancelTask(userID int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	if task, exists := m.tasks[userID]; exists {
		if task.Status == ScanTaskStatusRunning || task.Status == ScanTaskStatusPending {
			close(task.cancelChan)
			task.Status = ScanTaskStatusCancelled
			now := time.Now()
			task.EndTime = &now
			return true
		}
	}
	return false
}

// IsCancelled 检查任务是否被取消
func (m *ScanTaskManager) IsCancelled(userID int) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if task, exists := m.tasks[userID]; exists {
		select {
		case <-task.cancelChan:
			return true
		default:
			return false
		}
	}
	return true
}

// CleanupOldTasks 清理旧任务（超过1小时的已完成/取消/失败任务）
func (m *ScanTaskManager) CleanupOldTasks() {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	for userID, task := range m.tasks {
		if task.EndTime != nil && now.Sub(*task.EndTime) > time.Hour {
			delete(m.tasks, userID)
		}
	}
}

func generateTaskID() string {
	return time.Now().Format("20060102150405")
}
