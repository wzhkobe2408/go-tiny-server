package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"go-tiny-server/model"
	"go-tiny-server/service"

	"github.com/gorilla/mux"
)

// BatchTaskHandler 批量任务处理器
type BatchTaskHandler struct {
	batchTaskService *service.BatchTaskService
}

// NewBatchTaskHandler 创建新的批量任务处理器
func NewBatchTaskHandler(batchTaskService *service.BatchTaskService) *BatchTaskHandler {
	return &BatchTaskHandler{
		batchTaskService: batchTaskService,
	}
}

// CreateBatchTaskRequest 创建批量任务请求
type CreateBatchTaskRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	TaskType    string   `json:"task_type"`
	Items       []string `json:"items"`
}

// ExecuteBatchTaskRequest 执行批量任务请求
type ExecuteBatchTaskRequest struct {
	MaxWorkers int `json:"max_workers"`
}

// CreateBatchTask 创建批量任务
func (h *BatchTaskHandler) CreateBatchTask(w http.ResponseWriter, r *http.Request) {
	var req CreateBatchTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// 验证请求参数
	if req.Name == "" || req.TaskType == "" || len(req.Items) == 0 {
		http.Error(w, "Name, task_type and items are required", http.StatusBadRequest)
		return
	}

	// 验证任务类型
	var taskType model.TaskType
	switch req.TaskType {
	case "email", "report", "process", "download":
		taskType = model.TaskType(req.TaskType)
	default:
		http.Error(w, "Invalid task type. Must be one of: email, report, process, download", http.StatusBadRequest)
		return
	}

	// 创建批量任务
	batchTask, err := h.batchTaskService.CreateBatchTask(req.Name, req.Description, taskType, req.Items)
	if err != nil {
		http.Error(w, "Failed to create batch task: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(batchTask)
}

// ExecuteBatchTask 执行批量任务
func (h *BatchTaskHandler) ExecuteBatchTask(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	var req ExecuteBatchTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// 如果没有提供请求体，使用默认值
		req.MaxWorkers = 5
	}

	// 验证 worker 数量
	if req.MaxWorkers <= 0 || req.MaxWorkers > 20 {
		req.MaxWorkers = 5
	}

	// 异步执行任务
	go func() {
		if err := h.batchTaskService.ExecuteBatchTask(r.Context(), uint(id), req.MaxWorkers); err != nil {
			// 记录错误日志，因为这是异步执行，无法直接返回给客户端
			log.Printf("Failed to execute batch task %d: %v", id, err)
		} else {
			log.Printf("Batch task %d executed successfully", id)
		}
	}()

	// 立即返回响应
	response := map[string]interface{}{
		"message":     "Batch task execution started",
		"task_id":     id,
		"max_workers": req.MaxWorkers,
		"status":      "executing",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(response)
}

// GetBatchTask 获取批量任务
func (h *BatchTaskHandler) GetBatchTask(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	batchTask, err := h.batchTaskService.GetBatchTask(uint(id))
	if err != nil {
		http.Error(w, "Batch task not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(batchTask)
}

// GetAllBatchTasks 获取所有批量任务
func (h *BatchTaskHandler) GetAllBatchTasks(w http.ResponseWriter, r *http.Request) {
	batchTasks, err := h.batchTaskService.GetAllBatchTasks()
	if err != nil {
		http.Error(w, "Failed to get batch tasks: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(batchTasks)
}

// GetBatchTaskItems 获取批量任务项
func (h *BatchTaskHandler) GetBatchTaskItems(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	items, err := h.batchTaskService.GetBatchTaskItems(uint(id))
	if err != nil {
		http.Error(w, "Failed to get task items: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

// DeleteBatchTask 删除批量任务
func (h *BatchTaskHandler) DeleteBatchTask(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	if err := h.batchTaskService.DeleteBatchTask(uint(id)); err != nil {
		http.Error(w, "Failed to delete batch task: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
