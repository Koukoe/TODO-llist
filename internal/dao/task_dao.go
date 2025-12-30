package dao

import (
	"TODO-list/internal/model"
	"TODO-list/pkg/database"
	"fmt"
)

// 创建任务
func CreateTask(task *model.Task) error {
	return database.DB.Create(task).Error
}

// 更新任务状态(单个)
func UpdateTaskStatus(userID, taskID uint, status int8) error {
	res := database.DB.Model(&model.Task{}).
		Where("id = ? AND user_id = ?", taskID, userID).
		Update("status", status)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("任务未找到或无权限")
	}
	return nil
}

// 批量更新，scope: all|todo|done
func UpdateTasksStatusByScope(userID uint, scope string, toStatus int8) (int64, error) {
	q := database.DB.Model(&model.Task{}).Where("user_id = ?", userID)
	switch scope {
	case "todo":
		q = q.Where("status = ?", model.StatusTodo)
	case "done":
		q = q.Where("status = ?", model.StatusDone)
	case "all":
	default:
		return 0, fmt.Errorf("无效的scope值")
	}
	res := q.Update("status", toStatus)
	return res.RowsAffected, res.Error
}

// 查询并统计任务 staus: "all", "todo", "done"; q: 关键词; 分页从1开始
func GetTasks(userID uint, status, q string, page, pageSize int) ([]*model.Task, int64, error) {
	var tasks []*model.Task
	db := database.DB.Model(&model.Task{}).Where("user_id = ?", userID)

	// 按状态过滤
	switch status {
	case "todo":
		db = db.Where("status = ?", model.StatusTodo)
	case "done":
		db = db.Where("status = ?", model.StatusDone)
	case "", "all":
	default:
		return nil, 0, fmt.Errorf("无效的status值")
	}

	// 关键词搜索
	if q != "" {
		likePattern := fmt.Sprintf("%%%s%%", q)
		db = db.Where("title LIKE ? OR content LIKE ?", likePattern, likePattern)
	}

	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	} else if pageSize > 50 {
		pageSize = 50
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := db.Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&tasks).Error; err != nil {
		return nil, 0, err
	}
	return tasks, total, nil
}

// 删除单个任务
func DeleteTask(userID, taskID uint) error {
	res := database.DB.Where("id = ? AND user_id = ?", taskID, userID).Delete(&model.Task{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("任务未找到或无权限")
	}
	return nil
}

// 批量删除任务，scope: all|todo|done
func DeleteTasksByScope(userID uint, scope string) (int64, error) {
	q := database.DB.Where("user_id = ?", userID)
	switch scope {
	case "todo":
		q = q.Where("status = ?", model.StatusTodo)
	case "done":
		q = q.Where("status = ?", model.StatusDone)
	case "all":
	default:
		return 0, fmt.Errorf("无效的scope值")
	}
	res := q.Delete(&model.Task{})
	return res.RowsAffected, res.Error
}
