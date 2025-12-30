package dao

import (
	"TODO-list/internal/model"
	"TODO-list/pkg/database"
)

func CreateUser(user *model.User) error {
	return database.DB.Create(user).Error
}

func GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	err := database.DB.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
