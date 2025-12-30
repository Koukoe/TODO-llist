package model

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Username       string `gorm:"size:50;not null;uniqueIndex" json:"username"`
	PasswordDigest string `gorm:"size:255;not null" json:"-"`
}
