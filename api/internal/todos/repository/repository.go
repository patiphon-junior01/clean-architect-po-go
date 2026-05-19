package repository

import (
	"intern-api/models"

	"gorm.io/gorm"
)

type Repository interface {
	ListByUser(userID uint, limit int, offset int) ([]models.Todo, error)
	CountByUser(userID uint) (int64, error)
	FindByID(todoID uint) (*models.Todo, error)
	Create(todo *models.Todo) error
	Update(todo *models.Todo) error
	Delete(todo *models.Todo) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) ListByUser(userID uint, limit int, offset int) ([]models.Todo, error) {
	var todos []models.Todo
	err := r.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&todos).Error
	return todos, err
}

func (r *repository) CountByUser(userID uint) (int64, error) {
	var total int64
	err := r.db.Model(&models.Todo{}).Where("user_id = ?", userID).Count(&total).Error
	return total, err
}

func (r *repository) FindByID(todoID uint) (*models.Todo, error) {
	var todo models.Todo
	if err := r.db.First(&todo, todoID).Error; err != nil {
		return nil, err
	}
	return &todo, nil
}

func (r *repository) Create(todo *models.Todo) error {
	return r.db.Create(todo).Error
}

func (r *repository) Update(todo *models.Todo) error {
	return r.db.Save(todo).Error
}

func (r *repository) Delete(todo *models.Todo) error {
	return r.db.Delete(todo).Error
}
