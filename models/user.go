package models

import "bubble/dao"

type User struct {
	ID       uint   `json:"id" gorm:"primaryKey"`
	Username string `json:"username" gorm:"unique"`
	Password string `json:"password"`
}

func CreateUser(user *User) error {
	return dao.DB.Create(user).Error
}

func GetUserByUsername(username string) (*User, error) {
	var user User
	err := dao.DB.Where("username = ?", username).First(&user).Error
	return &user, err
}
