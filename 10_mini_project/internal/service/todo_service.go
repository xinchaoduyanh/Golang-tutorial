package service

import (
	"fmt"

	"todo_api/internal/models"
	"todo_api/internal/repository"
)

type TodoService interface {
	Create(userID uint, req models.CreateTodoRequest) (*models.Todo, error)
	GetByID(id, userID uint) (*models.Todo, error)
	GetAll(userID uint, query models.TodoQuery) ([]models.Todo, models.PaginationMeta, error)
	Update(id, userID uint, req models.UpdateTodoRequest) (*models.Todo, error)
	Delete(id, userID uint) error
	Toggle(id, userID uint) (*models.Todo, error)
	DeleteCompleted(userID uint) (int64, error)
}

type todoService struct {
	repo repository.TodoRepository
}

func NewTodoService(repo repository.TodoRepository) TodoService {
	return &todoService{repo: repo}
}

func (s *todoService) Create(userID uint, req models.CreateTodoRequest) (*models.Todo, error) {
	priority := req.Priority
	if priority == "" {
		priority = "medium"
	}

	todo := &models.Todo{
		Title:       req.Title,
		Description: req.Description,
		Priority:    priority,
		DueDate:     req.DueDate,
		UserID:      userID,
		Completed:   false,
	}

	if err := s.repo.Create(todo); err != nil {
		return nil, err
	}

	return todo, nil
}

func (s *todoService) GetByID(id, userID uint) (*models.Todo, error) {
	todo, err := s.repo.FindByID(id, userID)
	if err != nil {
		return nil, fmt.Errorf("todo not found")
	}
	return todo, nil
}

func (s *todoService) GetAll(userID uint, query models.TodoQuery) ([]models.Todo, models.PaginationMeta, error) {
	// Defaults
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PerPage < 1 {
		query.PerPage = 20
	}
	if query.Sort == "" {
		query.Sort = "created_at"
	}
	if query.Order == "" {
		query.Order = "desc"
	}

	todos, total, err := s.repo.FindAll(userID, query)
	if err != nil {
		return nil, models.PaginationMeta{}, err
	}

	totalPages := int(total) / query.PerPage
	if int(total)%query.PerPage > 0 {
		totalPages++
	}

	meta := models.PaginationMeta{
		Page:       query.Page,
		PerPage:    query.PerPage,
		Total:      total,
		TotalPages: totalPages,
	}

	return todos, meta, nil
}

func (s *todoService) Update(id, userID uint, req models.UpdateTodoRequest) (*models.Todo, error) {
	todo, err := s.repo.FindByID(id, userID)
	if err != nil {
		return nil, fmt.Errorf("todo not found")
	}

	if req.Title != nil {
		todo.Title = *req.Title
	}
	if req.Description != nil {
		todo.Description = *req.Description
	}
	if req.Completed != nil {
		todo.Completed = *req.Completed
	}
	if req.Priority != nil {
		todo.Priority = *req.Priority
	}
	if req.DueDate != nil {
		todo.DueDate = req.DueDate
	}

	if err := s.repo.Update(todo); err != nil {
		return nil, err
	}

	return todo, nil
}

func (s *todoService) Delete(id, userID uint) error {
	_, err := s.repo.FindByID(id, userID)
	if err != nil {
		return fmt.Errorf("todo not found")
	}
	return s.repo.Delete(id, userID)
}

func (s *todoService) Toggle(id, userID uint) (*models.Todo, error) {
	todo, err := s.repo.FindByID(id, userID)
	if err != nil {
		return nil, fmt.Errorf("todo not found")
	}

	todo.Completed = !todo.Completed
	if err := s.repo.Update(todo); err != nil {
		return nil, err
	}

	return todo, nil
}

func (s *todoService) DeleteCompleted(userID uint) (int64, error) {
	return s.repo.DeleteCompleted(userID)
}
