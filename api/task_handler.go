package api

import (
	"fmt"
	"net/http"
	"time"

	"TODO-list/service"

	"github.com/gin-gonic/gin"
)

type CreateTaskRequest struct {
	Title     string `json:"title" binding:"required"`
	Content   string `json:"content"`
	StartTime int64  `json:"start_time"`
	EndTime   int64  `json:"end_time"`
}

type UpdateTaskStatusRequest struct {
	Status *int8 `json:"status" binding:"required,oneof=0 1"` // 0: 未完成, 1: 已完成
	// binding:"required"会导致无法传入0值，所以这里使用指针类型
}

type UpdateTasksStatusByScopeRequest struct {
	Scope  string `json:"scope" binding:"required"`            // all|todo|done
	Status *int8  `json:"status" binding:"required,oneof=0 1"` // 0: 未完成, 1: 已完成
}

type GetTasksRequest struct {
	Status   string `form:"status"`    // "all", "todo", "done" 默认为"all"
	Q        string `form:"q"`         // 关键词
	Page     int    `form:"page"`      // 页码, 默认1
	PageSize int    `form:"page_size"` // 每页数量，默认10，最大50
}

type TaskDTO struct {
	ID        uint      `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Status    int8      `json:"status"`
	StartTime int64     `json:"start_time"`
	EndTime   int64     `json:"end_time"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TaskListData struct {
	Tasks     []TaskDTO `json:"tasks"`
	Total     int64     `json:"total"`
	Page      int       `json:"page"`
	PageSize  int       `json:"page_size"`
	TotalPage int64     `json:"total_page"`
}

type TaskListResp struct {
	Status int          `json:"status"`
	Msg    string       `json:"msg"`
	Data   TaskListData `json:"data"`
}

// 创建任务
func CreateTask(c *gin.Context) {
	//获取user_id
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"status": 401, "msg": "未授权"})
		return
	}

	//解析请求体
	var req CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": 400, "msg": "请求参数错误: " + err.Error()})
		return
	}

	//调用service层创建任务
	task, err := service.CreateTask(userID.(uint), req.Title, req.Content, req.StartTime, req.EndTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": 500, "msg": "创建任务失败: " + err.Error()})
		return
	}

	//返回创建的任务
	c.JSON(http.StatusOK, gin.H{
		"status": 200,
		"msg":    "任务创建成功",
		"data": TaskDTO{
			ID:        task.ID,
			Title:     task.Title,
			Content:   task.Content,
			Status:    task.Status,
			StartTime: task.StartTime,
			EndTime:   task.EndTime,
			CreatedAt: task.CreatedAt,
			UpdatedAt: task.UpdatedAt,
		},
	})
}

// 设置任务状态(单个)
func UpdateTaskStatus(c *gin.Context) {
	//获取user_id
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"status": 401, "msg": "未授权"})
		return
	}

	//获取task_id
	taskIDParam := c.Param("id")
	var taskID uint
	if _, err := fmt.Sscanf(taskIDParam, "%d", &taskID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": 400, "msg": "无效的任务ID"})
		return
	}

	//解析请求体
	var req UpdateTaskStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": 400, "msg": "请求参数错误: " + err.Error()})
		return
	}

	//调用service层更新任务状态
	if err := service.SetTaskStatus(userID.(uint), taskID, *req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": 500, "msg": "更新任务状态失败: " + err.Error()})
		return
	}

	//返回成功响应
	c.JSON(http.StatusOK, gin.H{
		"status": 200,
		"msg":    "任务状态更新成功",
	})
}

// 批量设置任务状态
func UpdateTasksStatusByScope(c *gin.Context) {
	//获取user_id
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"status": 401, "msg": "未授权"})
		return
	}

	//解析请求体
	var req UpdateTasksStatusByScopeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": 400, "msg": "请求参数错误: " + err.Error()})
		return
	}

	//验证scope参数
	if req.Scope != "all" && req.Scope != "todo" && req.Scope != "done" {
		c.JSON(http.StatusBadRequest, gin.H{"status": 400, "msg": "无效的scope参数"})
		return
	}

	//调用service层批量更新任务状态
	updatedCount, err := service.SetTasksStatusByScope(userID.(uint), req.Scope, *req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": 500, "msg": "批量更新任务状态失败: " + err.Error()})
		return
	}

	//返回成功响应
	c.JSON(http.StatusOK, gin.H{
		"status": 200,
		"msg":    "任务状态批量更新成功",
		"data":   gin.H{"updated_count": updatedCount},
	})
}

// 获取任务列表
func GetTasks(c *gin.Context) {
	//获取user_id
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"status": 401, "msg": "未授权"})
		return
	}

	//解析查询参数
	var req GetTasksRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": 400, "msg": "请求参数错误: " + err.Error()})
		return
	}

	// 设置默认分页参数
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 10
	}

	//调用service层获取任务列表
	tasks, total, err := service.GetTasks(userID.(uint), req.Status, req.Q, req.Page, req.PageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": 500, "msg": "获取任务列表失败: " + err.Error()})
		return
	}
	totalPage := (total + int64(req.PageSize) - 1) / int64(req.PageSize)

	//转换为DTO格式
	dtos := make([]TaskDTO, 0, len(tasks))
	for _, t := range tasks {
		dtos = append(dtos, TaskDTO{
			ID:        t.ID,
			Title:     t.Title,
			Content:   t.Content,
			Status:    t.Status,
			StartTime: t.StartTime,
			EndTime:   t.EndTime,
			CreatedAt: t.CreatedAt,
			UpdatedAt: t.UpdatedAt,
		})
	}

	resp := TaskListResp{
		Status: 200,
		Msg:    "任务列表获取成功",
		Data: TaskListData{
			Tasks:     dtos,
			Total:     total,
			Page:      req.Page,
			PageSize:  req.PageSize,
			TotalPage: totalPage,
		},
	}

	c.JSON(http.StatusOK, resp)
}

// 删除单个任务
func DeleteTask(c *gin.Context) {
	//获取user_id
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"status": 401, "msg": "未授权"})
		return
	}

	var taskID uint
	if _, err := fmt.Sscanf(c.Param("id"), "%d", &taskID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": 400, "msg": "无效的任务ID"})
		return
	}

	//调用service层删除任务
	if err := service.DeleteTask(userID.(uint), taskID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": 500, "msg": "删除任务失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": 200,
		"msg":    "任务删除成功",
	})
}

// 批量删除任务
func DeleteTasksByScope(c *gin.Context) {
	//获取user_id
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"status": 401, "msg": "未授权"})
		return
	}
	scope := c.Query("scope")
	if scope != "all" && scope != "todo" && scope != "done" {
		c.JSON(http.StatusBadRequest, gin.H{"status": 400, "msg": "无效的scope参数"})
		return
	}

	//调用service层批量删除任务
	deletedCount, err := service.DeleteTasksByScope(userID.(uint), scope)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": 500, "msg": "批量删除任务失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": 200,
		"msg":    "任务批量删除成功",
		"data":   gin.H{"deleted_count": deletedCount},
	})
}
