package models

import "bubble/dao"

type Todo struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Status bool   `json:"status"`
	UserID uint   `json:"user_id"`
}

func CreateATodo(todo *Todo) error {
	return dao.DB.Create(todo).Error
}

func GetTodoList(page int, size int, keyword string, userID uint) ([]*Todo, int64, error) {
	var todoList []*Todo
	var total int64

	query := dao.DB.Model(&Todo{}).Where("user_id = ? AND title LIKE ?", userID, "%"+keyword+"%")
	query.Count(&total)
	err := query.Limit(size).Offset((page - 1) * size).Order("id desc").Find(&todoList).Error

	return todoList, total, err
}

func GetATodo(id string) (*Todo, error) {
	var todo Todo
	err := dao.DB.Where("id = ?", id).First(&todo).Error
	return &todo, err
}

func UpdateATodo(todo *Todo) error {
	return dao.DB.Save(todo).Error
}

func DeleteATodo(id string) error {
	return dao.DB.Where("id = ?", id).Delete(&Todo{}).Error
}
