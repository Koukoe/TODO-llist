package model

import (
	"gorm.io/gorm"
)

type Task struct {
	gorm.Model
	UserID    uint   `gorm:"not null;index" json:"-"`
	Title     string `gorm:"size:100;not null" json:"title"`
	Content   string `gorm:"type:text" json:"content"`
	Status    int8   `gorm:"not null;default:0" json:"status"` // 0: 未完成, 1: 已完成
	StartTime int64  `gorm:"not null;default:0" json:"start_time"`
	EndTime   int64  `gorm:"not null;default:0" json:"end_time"`
}

const (
	StatusTodo int8 = 0 // 未完成
	StatusDone int8 = 1 // 已完成
)
