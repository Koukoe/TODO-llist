package service

import (
	"TODO-list/internal/dao"
	"TODO-list/internal/model"
	"fmt"
)

func CreateTask(userID uint, title, content string, startTime, endTime int64) (*model.Task, error) {
	task := &model.Task{
		UserID:    userID,
		Title:     title,
		Content:   content,
		StartTime: startTime,
		EndTime:   endTime,
		Status:    0, // 默认状态为未完成
	}
	err := dao.CreateTask(task)
	return task, err
}

// 设置任务状态(单个)
func SetTaskStatus(userID, taskID uint, status int8) error {
	if status != model.StatusTodo && status != model.StatusDone {
		return fmt.Errorf("无效的状态值")
	}
	return dao.UpdateTaskStatus(userID, taskID, status)
}

// 批量设置任务状态，scope: all|todo|done
func SetTasksStatusByScope(userID uint, scope string, toStatus int8) (int64, error) {
	if toStatus != model.StatusTodo && toStatus != model.StatusDone {
		return 0, fmt.Errorf("无效的状态值")
	}
	return dao.UpdateTasksStatusByScope(userID, scope, toStatus)
}

// 获取任务列表，status: "all", "todo", "done"; q: 关键词; 分页从1开始
func GetTasks(userID uint, status, q string, page, pageSize int) ([]*model.Task, int64, error) {
	return dao.GetTasks(userID, status, q, page, pageSize)
}

// 删除单个任务
func DeleteTask(userID, taskID uint) error {
	return dao.DeleteTask(userID, taskID)
}

// 批量删除任务，scope: all|todo|done
func DeleteTasksByScope(userID uint, scope string) (int64, error) {
	if scope != "all" && scope != "todo" && scope != "done" {
		return 0, fmt.Errorf("无效的scope值")
	}
	return dao.DeleteTasksByScope(userID, scope)
}
