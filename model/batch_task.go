package model

import (
	"log"
	"time"

	"gorm.io/gorm"
)

// TaskStatus 任务状态
type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
)

// TaskType 任务类型
type TaskType string

const (
	TaskTypeEmail    TaskType = "email"
	TaskTypeReport   TaskType = "report"
	TaskTypeProcess  TaskType = "process"
	TaskTypeDownload TaskType = "download"
)

// BatchTask 批量任务模型
type BatchTask struct {
	ID             uint           `json:"id" gorm:"primaryKey"`
	Name           string         `json:"name" gorm:"not null"`
	Description    string         `json:"description"`
	TaskType       TaskType       `json:"task_type" gorm:"not null"`
	Status         TaskStatus     `json:"status" gorm:"default:'pending'"`
	TotalCount     int            `json:"total_count" gorm:"default:0"`
	CompletedCount int            `json:"completed_count" gorm:"default:0"`
	FailedCount    int            `json:"failed_count" gorm:"default:0"`
	Progress       float64        `json:"progress" gorm:"default:0.0"`
	StartedAt      *time.Time     `json:"started_at"`
	CompletedAt    *time.Time     `json:"completed_at"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// BatchTaskItem 批量任务项模型
type BatchTaskItem struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	BatchTaskID  uint           `json:"batch_task_id" gorm:"not null"`
	ItemData     string         `json:"item_data" gorm:"type:text"`
	Status       TaskStatus     `json:"status" gorm:"default:'pending'"`
	Result       string         `json:"result" gorm:"type:text"`
	ErrorMessage string         `json:"error_message"`
	StartedAt    *time.Time     `json:"started_at"`
	CompletedAt  *time.Time     `json:"completed_at"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// BatchTaskRepository 批量任务仓库
type BatchTaskRepository struct {
	db *gorm.DB
}

// NewBatchTaskRepository 创建新的批量任务仓库
func NewBatchTaskRepository(db *gorm.DB) *BatchTaskRepository {
	return &BatchTaskRepository{db: db}
}

// Create 创建批量任务
func (r *BatchTaskRepository) Create(task *BatchTask) error {
	return r.db.Create(task).Error
}

// GetByID 根据ID获取批量任务
func (r *BatchTaskRepository) GetByID(id uint) (*BatchTask, error) {
	var task BatchTask
	err := r.db.First(&task, id).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// GetAll 获取所有批量任务
func (r *BatchTaskRepository) GetAll() ([]BatchTask, error) {
	var tasks []BatchTask
	err := r.db.Order("created_at DESC").Find(&tasks).Error
	return tasks, err
}

// Update 更新批量任务
func (r *BatchTaskRepository) Update(task *BatchTask) error {
	return r.db.Save(task).Error
}

// Delete 删除批量任务
func (r *BatchTaskRepository) Delete(id uint) error {
	return r.db.Delete(&BatchTask{}, id).Error
}

// CreateItems 创建批量任务项
func (r *BatchTaskRepository) CreateItems(items []BatchTaskItem) error {
	return r.db.CreateInBatches(items, 100).Error
}

// GetItemsByBatchID 根据批量任务ID获取任务项
func (r *BatchTaskRepository) GetItemsByBatchID(batchTaskID uint) ([]BatchTaskItem, error) {
	var items []BatchTaskItem
	err := r.db.Where("batch_task_id = ?", batchTaskID).Find(&items).Error
	return items, err
}

// UpdateItem 更新任务项
func (r *BatchTaskRepository) UpdateItem(item *BatchTaskItem) error {
	return r.db.Save(item).Error
}

// GetItemByID 根据ID获取单个任务项
func (r *BatchTaskRepository) GetItemByID(itemID uint) (*BatchTaskItem, error) {
	var item BatchTaskItem
	err := r.db.First(&item, itemID).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// UpdateBatchProgress 更新批量任务进度
func (r *BatchTaskRepository) UpdateBatchProgress(batchTaskID uint, completed, failed int) error {
	var task BatchTask
	if err := r.db.First(&task, batchTaskID).Error; err != nil {
		return err
	}

	// 更新计数
	task.CompletedCount = completed
	task.FailedCount = failed

	// 计算进度百分比
	if task.TotalCount > 0 {
		task.Progress = float64(completed+failed) / float64(task.TotalCount) * 100
	} else {
		task.Progress = 0.0
	}

	// 检查是否完成
	if completed+failed == task.TotalCount {
		task.Status = TaskStatusCompleted
		now := time.Now()
		task.CompletedAt = &now
	} else if task.Status == TaskStatusPending {
		// 如果任务刚开始，更新状态为运行中
		task.Status = TaskStatusRunning
	}

	// 记录更新日志
	log.Printf("Updating batch task %d: completed=%d, failed=%d, progress=%.2f%%, status=%s",
		batchTaskID, completed, failed, task.Progress, task.Status)

	return r.db.Save(&task).Error
}
