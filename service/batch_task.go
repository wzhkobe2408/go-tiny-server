package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"go-tiny-server/model"
)

// BatchTaskRepositoryInterface 定义批量任务仓库接口
type BatchTaskRepositoryInterface interface {
	Create(task *model.BatchTask) error
	GetByID(id uint) (*model.BatchTask, error)
	GetAll() ([]model.BatchTask, error)
	Update(task *model.BatchTask) error
	Delete(id uint) error
	CreateItems(items []model.BatchTaskItem) error
	GetItemsByBatchID(batchTaskID uint) ([]model.BatchTaskItem, error)
	GetItemByID(itemID uint) (*model.BatchTaskItem, error)
	UpdateItem(item *model.BatchTaskItem) error
	UpdateBatchProgress(batchTaskID uint, completed, failed int) error
}

// BatchTaskService 批量任务服务
type BatchTaskService struct {
	repo BatchTaskRepositoryInterface
}

// NewBatchTaskService 创建新的批量任务服务
func NewBatchTaskService(repo BatchTaskRepositoryInterface) *BatchTaskService {
	return &BatchTaskService{repo: repo}
}

// CreateBatchTask 创建批量任务
func (s *BatchTaskService) CreateBatchTask(name, description string, taskType model.TaskType, items []string) (*model.BatchTask, error) {
	// 创建批量任务
	batchTask := &model.BatchTask{
		Name:        name,
		Description: description,
		TaskType:    taskType,
		Status:      model.TaskStatusPending,
		TotalCount:  len(items),
		Progress:    0.0,
	}

	if err := s.repo.Create(batchTask); err != nil {
		return nil, err
	}

	// 创建任务项
	var taskItems []model.BatchTaskItem
	for _, itemData := range items {
		taskItem := model.BatchTaskItem{
			BatchTaskID: batchTask.ID,
			ItemData:    itemData,
			Status:      model.TaskStatusPending,
		}
		taskItems = append(taskItems, taskItem)
	}

	if err := s.repo.CreateItems(taskItems); err != nil {
		return nil, err
	}

	return batchTask, nil
}

// ExecuteBatchTask 执行批量任务
func (s *BatchTaskService) ExecuteBatchTask(ctx context.Context, batchTaskID uint, maxWorkers int) error {
	// 获取批量任务
	batchTask, err := s.repo.GetByID(batchTaskID)
	if err != nil {
		return err
	}

	// 获取任务项
	items, err := s.repo.GetItemsByBatchID(batchTaskID)
	if err != nil {
		return err
	}

	// 更新任务状态为运行中
	batchTask.Status = model.TaskStatusRunning
	now := time.Now()
	batchTask.StartedAt = &now
	if err := s.repo.Update(batchTask); err != nil {
		return err
	}

	// 使用独立的context，避免被外部context影响
	execCtx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// 执行任务
	return s.executeWithWorkerPool(execCtx, batchTask, items, maxWorkers)
}

// executeWithWorkerPool 使用 worker pool 模式执行任务
func (s *BatchTaskService) executeWithWorkerPool(ctx context.Context, batchTask *model.BatchTask, items []model.BatchTaskItem, maxWorkers int) error {
	log.Printf("Starting worker pool execution for batch task %d with %d items and %d workers",
		batchTask.ID, len(items), maxWorkers)

	// 创建任务通道
	taskChan := make(chan model.BatchTaskItem, len(items))
	resultChan := make(chan *TaskResult, len(items))

	// 启动 worker goroutines
	var wg sync.WaitGroup
	for i := 0; i < maxWorkers; i++ {
		wg.Add(1)
		go s.worker(ctx, i, taskChan, resultChan, &wg)
	}

	// 启动进度监控 goroutine
	progressDone := make(chan bool)
	go s.monitorProgress(ctx, batchTask.ID, resultChan, progressDone)

	// 发送任务到通道
	go func() {
		defer close(taskChan)
		for _, item := range items {
			select {
			case taskChan <- item:
			case <-ctx.Done():
				return
			}
		}
	}()

	// 等待所有 worker 完成
	wg.Wait()

	// 等待进度监控完成
	<-progressDone

	// 获取最终的完成和失败数量
	finalTask, err := s.repo.GetByID(batchTask.ID)
	if err != nil {
		return err
	}

	// 更新任务状态为完成
	finalTask.Status = model.TaskStatusCompleted
	now := time.Now()
	finalTask.CompletedAt = &now
	if err := s.repo.Update(finalTask); err != nil {
		return err
	}

	log.Printf("Worker pool execution completed for batch task %d", batchTask.ID)
	return nil
}

// worker 工作协程
func (s *BatchTaskService) worker(ctx context.Context, workerID int, taskChan <-chan model.BatchTaskItem, resultChan chan<- *TaskResult, wg *sync.WaitGroup) {
	defer wg.Done()

	log.Printf("Worker %d started", workerID)

	for item := range taskChan {
		select {
		case <-ctx.Done():
			log.Printf("Worker %d cancelled", workerID)
			return
		default:
			log.Printf("Worker %d processing item %d", workerID, item.ID)

			// 处理任务项
			result := s.processTaskItem(ctx, &item, workerID)

			// 发送结果到通道
			select {
			case resultChan <- result:
				log.Printf("Worker %d sent result for item %d: success=%v", workerID, item.ID, result.Success)
			case <-ctx.Done():
				log.Printf("Worker %d cancelled while sending result for item %d", workerID, item.ID)
				return
			}
		}
	}

	log.Printf("Worker %d finished", workerID)
}

// processTaskItem 处理单个任务项
func (s *BatchTaskService) processTaskItem(ctx context.Context, item *model.BatchTaskItem, workerID int) *TaskResult {
	log.Printf("Worker %d: Starting to process item %d", workerID, item.ID)

	// 从数据库获取最新的任务项
	dbItem, err := s.repo.GetItemByID(item.ID)
	if err != nil {
		log.Printf("Worker %d: Failed to get item %d from database: %v", workerID, item.ID, err)
		return &TaskResult{ItemID: item.ID, Success: false, Error: "Failed to get item from database"}
	}

	log.Printf("Worker %d: Got item %d from database, current status: %s", workerID, item.ID, dbItem.Status)

	// 更新任务项状态为运行中
	dbItem.Status = model.TaskStatusRunning
	now := time.Now()
	dbItem.StartedAt = &now

	log.Printf("Worker %d: Attempting to update item %d status to running", workerID, item.ID)
	if err := s.repo.UpdateItem(dbItem); err != nil {
		log.Printf("Worker %d: Failed to update item %d status to running: %v", workerID, item.ID, err)
		return &TaskResult{ItemID: item.ID, Success: false, Error: "Failed to update item status to running"}
	}

	log.Printf("Worker %d: Successfully updated item %d status to running", workerID, item.ID)

	// 根据任务类型模拟不同的处理逻辑
	var success bool
	var result string
	var errMsg string

	switch item.BatchTaskID % 4 { // 模拟不同的任务类型
	case 0: // Email 任务
		success, result, errMsg = s.simulateEmailTask(ctx, item.ItemData)
	case 1: // Report 任务
		success, result, errMsg = s.simulateReportTask(ctx, item.ItemData)
	case 2: // Process 任务
		success, result, errMsg = s.simulateProcessTask(ctx, item.ItemData)
	case 3: // Download 任务
		success, result, errMsg = s.simulateDownloadTask(ctx, item.ItemData)
	}

	// 检查是否被取消
	if ctx.Err() != nil {
		log.Printf("Worker %d: Context cancelled for item %d", workerID, item.ID)
		dbItem.Status = model.TaskStatusFailed
		dbItem.ErrorMessage = "Task cancelled"
		if err := s.repo.UpdateItem(dbItem); err != nil {
			log.Printf("Failed to update item %d status to failed: %v", item.ID, err)
		}
		return &TaskResult{ItemID: item.ID, Success: false, Error: "Task cancelled"}
	}

	log.Printf("Worker %d: Task processing result for item %d: success=%v, result=%s, error=%s", workerID, item.ID, success, result, errMsg)

	// 更新任务项状态
	if success {
		dbItem.Status = model.TaskStatusCompleted
		dbItem.Result = result
	} else {
		dbItem.Status = model.TaskStatusFailed
		dbItem.ErrorMessage = errMsg
	}

	completedTime := time.Now()
	dbItem.CompletedAt = &completedTime

	log.Printf("Worker %d: Attempting to update item %d final status to %s", workerID, item.ID, dbItem.Status)
	if err := s.repo.UpdateItem(dbItem); err != nil {
		log.Printf("Worker %d: Failed to update item %d final status: %v", workerID, item.ID, err)
		return &TaskResult{ItemID: item.ID, Success: false, Error: "Failed to update item final status"}
	}

	log.Printf("Worker %d: Successfully processed item %d with final status: %s", workerID, item.ID, dbItem.Status)

	return &TaskResult{
		ItemID:  item.ID,
		Success: success,
		Result:  result,
		Error:   errMsg,
	}
}

// monitorProgress 监控进度
func (s *BatchTaskService) monitorProgress(ctx context.Context, batchTaskID uint, resultChan <-chan *TaskResult, done chan<- bool) {
	log.Printf("Progress monitor started for batch task %d", batchTaskID)

	var completed, failed int

	for {
		select {
		case result, ok := <-resultChan:
			if !ok {
				// resultChan 已关闭，所有任务项都处理完成
				log.Printf("Progress monitor: resultChan closed, final update for batch task %d", batchTaskID)
				// 最终更新进度
				if completed+failed > 0 {
					if err := s.repo.UpdateBatchProgress(batchTaskID, completed, failed); err != nil {
						log.Printf("Failed to final update progress for batch task %d: %v", batchTaskID, err)
					} else {
						log.Printf("Final progress update for batch task %d: completed=%d, failed=%d", batchTaskID, completed, failed)
					}
				}
				done <- true
				return
			}

			log.Printf("Progress monitor: received result for item %d, success=%v", result.ItemID, result.Success)
			if result.Success {
				completed++
			} else {
				failed++
			}

			// 每次收到结果立即更新进度
			if err := s.repo.UpdateBatchProgress(batchTaskID, completed, failed); err != nil {
				log.Printf("Failed to update progress for batch task %d: %v", batchTaskID, err)
			} else {
				log.Printf("Progress update for batch task %d: completed=%d, failed=%d", batchTaskID, completed, failed)
			}
		case <-ctx.Done():
			log.Printf("Progress monitor: context cancelled for batch task %d", batchTaskID)
			// 最终更新进度
			if completed+failed > 0 {
				if err := s.repo.UpdateBatchProgress(batchTaskID, completed, failed); err != nil {
					log.Printf("Failed to final update progress for batch task %d: %v", batchTaskID, err)
				}
			}
			done <- true
			return
		}
	}
}

// TaskResult 任务执行结果
type TaskResult struct {
	ItemID  uint   `json:"item_id"`
	Success bool   `json:"success"`
	Result  string `json:"result,omitempty"`
	Error   string `json:"error,omitempty"`
}

// 模拟任务处理函数
func (s *BatchTaskService) simulateEmailTask(ctx context.Context, data string) (bool, string, string) {
	// 模拟邮件发送，支持取消
	select {
	case <-time.After(50 * time.Millisecond):
		// 正常处理逻辑
		if len(data) > 10 {
			return true, fmt.Sprintf("Email sent to: %s", data), ""
		}
		return false, "", "Invalid email address"
	case <-ctx.Done():
		// 任务被取消
		return false, "", "Task cancelled"
	}
}

func (s *BatchTaskService) simulateReportTask(ctx context.Context, data string) (bool, string, string) {
	// 模拟报告生成，支持取消
	select {
	case <-time.After(100 * time.Millisecond):
		// 正常处理逻辑
		report := map[string]interface{}{
			"data":      data,
			"generated": time.Now().Format(time.RFC3339),
			"status":    "completed",
		}

		reportJSON, _ := json.Marshal(report)
		return true, string(reportJSON), ""
	case <-ctx.Done():
		// 任务被取消
		return false, "", "Task cancelled"
	}
}

func (s *BatchTaskService) simulateProcessTask(ctx context.Context, data string) (bool, string, string) {
	// 模拟数据处理，支持取消
	select {
	case <-time.After(75 * time.Millisecond):
		// 正常处理逻辑
		if len(data) > 0 {
			processed := fmt.Sprintf("Processed: %s -> %d characters", data, len(data))
			return true, processed, ""
		}
		return false, "", "Empty data"
	case <-ctx.Done():
		// 任务被取消
		return false, "", "Task cancelled"
	}
}

func (s *BatchTaskService) simulateDownloadTask(ctx context.Context, data string) (bool, string, string) {
	// 模拟文件下载，支持取消
	select {
	case <-time.After(120 * time.Millisecond):
		// 正常处理逻辑
		if len(data) > 5 {
			return true, fmt.Sprintf("Downloaded: %s (size: %d bytes)", data, len(data)*100), ""
		}
		return false, "", "Invalid download URL"
	case <-ctx.Done():
		// 任务被取消
		return false, "", "Task cancelled"
	}
}

// GetBatchTask 获取批量任务
func (s *BatchTaskService) GetBatchTask(id uint) (*model.BatchTask, error) {
	return s.repo.GetByID(id)
}

// GetAllBatchTasks 获取所有批量任务
func (s *BatchTaskService) GetAllBatchTasks() ([]model.BatchTask, error) {
	return s.repo.GetAll()
}

// GetBatchTaskItems 获取批量任务项
func (s *BatchTaskService) GetBatchTaskItems(batchTaskID uint) ([]model.BatchTaskItem, error) {
	return s.repo.GetItemsByBatchID(batchTaskID)
}

// DeleteBatchTask 删除批量任务
func (s *BatchTaskService) DeleteBatchTask(id uint) error {
	return s.repo.Delete(id)
}
