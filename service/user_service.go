package service

import (
	"TODO-list/internal/dao"
	"TODO-list/internal/model"
	"TODO-list/pkg/util"
	"errors"
)

func RegisterUser(username, password string) error {
	// 检查用户名是否已存在
	if _, err := dao.GetUserByUsername(username); err == nil {
		return errors.New("用户名已存在")
	}

	// 哈希密码
	hashedPassword, err := util.HashPassword(password)
	if err != nil {
		return err
	}

	// 创建用户
	user := &model.User{
		Username:       username,
		PasswordDigest: hashedPassword,
	}

	return dao.CreateUser(user)
}

func LoginUser(username, password string) (*model.User, error) {
	// 根据用户名获取用户
	user, err := dao.GetUserByUsername(username)
	if err != nil {
		return nil, errors.New("用户不存在")
	}

	// 比较密码
	if !util.CheckPasswordHash(password, user.PasswordDigest) {
		return nil, errors.New("密码错误")
	}
	// 突发奇想之“用户名或密码错误”是为了安全性吗但是这样对用户来说有点烦

	return user, nil
}
