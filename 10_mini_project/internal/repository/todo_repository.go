package repository

import (
	"todo_api/internal/models"

	"gorm.io/gorm"
)

type TodoRepository interface {
	Create(todo *models.Todo) error
	FindByID(id, userID uint) (*models.Todo, error)
	FindAll(userID uint, query models.TodoQuery) ([]models.Todo, int64, error)
	Update(todo *models.Todo) error
	Delete(id, userID uint) error
	DeleteCompleted(userID uint) (int64, error)
	CountOverdue() (int64, error)
}

type todoRepository struct {
	db *gorm.DB
}

func NewTodoRepository(db *gorm.DB) TodoRepository {
	return &todoRepository{db: db}
}

func (r *todoRepository) Create(todo *models.Todo) error {
	return r.db.Create(todo).Error
}

func (r *todoRepository) FindByID(id, userID uint) (*models.Todo, error) {
	var todo models.Todo
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&todo).Error
	return &todo, err
}

func (r *todoRepository) FindAll(userID uint, query models.TodoQuery) ([]models.Todo, int64, error) {
	var todos []models.Todo
	var total int64

	db := r.db.Model(&models.Todo{}).Where("user_id = ?", userID)

	// Filters
	if query.Completed != nil {
		db = db.Where("completed = ?", *query.Completed)
	}
	if query.Priority != "" {
		db = db.Where("priority = ?", query.Priority)
	}
	if query.Search != "" {
		db = db.Where("title LIKE ? OR description LIKE ?",
			"%"+query.Search+"%", "%"+query.Search+"%")
	}

	// Count
	db.Count(&total)

	// Pagination
	offset := (query.Page - 1) * query.PerPage
	err := db.Order(query.Sort + " " + query.Order).
		Offset(offset).
		Limit(query.PerPage).
		Find(&todos).Error

	return todos, total, err
}

func (r *todoRepository) Update(todo *models.Todo) error {
	return r.db.Save(todo).Error
}

func (r *todoRepository) Delete(id, userID uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Todo{}).Error
}

func (r *todoRepository) DeleteCompleted(userID uint) (int64, error) {
	result := r.db.Where("user_id = ? AND completed = ?", userID, true).Delete(&models.Todo{})
	return result.RowsAffected, result.Error
}

func (r *todoRepository) CountOverdue() (int64, error) {
	var count int64
	err := r.db.Model(&models.Todo{}).
		Where("due_date < NOW() AND completed = ?", false).
		Count(&count).Error
	return count, err
}
