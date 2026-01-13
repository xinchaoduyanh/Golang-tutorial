package service

import (
	"clean_architecture/internal/dto"
	"clean_architecture/internal/models"
	"clean_architecture/internal/repository"
	"clean_architecture/pkg/errors"
)

type UserService interface {
	GetByID(id uint) (*dto.UserResponse, error)
	GetAll(query dto.PaginationQuery) (*dto.PaginatedResponse, error)
	Update(id uint, req dto.UpdateUserRequest) (*dto.UserResponse, error)
	Delete(id uint) error
	GetProfile(userID uint) (*dto.UserResponse, error)
	UpdateProfile(userID uint, req dto.UpdateProfileRequest) (*dto.UserResponse, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) GetByID(id uint) (*dto.UserResponse, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	return toUserResponse(user), nil
}

func (s *userService) GetAll(query dto.PaginationQuery) (*dto.PaginatedResponse, error) {
	users, total, err := s.repo.FindAll(query)
	if err != nil {
		return nil, errors.ErrInternal
	}

	var responses []dto.UserResponse
	for _, user := range users {
		responses = append(responses, *toUserResponse(&user))
	}

	totalPages := int(total) / query.PerPage
	if int(total)%query.PerPage > 0 {
		totalPages++
	}

	return &dto.PaginatedResponse{
		Data: responses,
		Meta: dto.PaginationMeta{
			Page:       query.Page,
			PerPage:    query.PerPage,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (s *userService) Update(id uint, req dto.UpdateUserRequest) (*dto.UserResponse, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.ErrNotFound
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	if err := s.repo.Update(user); err != nil {
		return nil, errors.ErrInternal
	}

	return toUserResponse(user), nil
}

func (s *userService) Delete(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		return errors.ErrNotFound
	}
	return s.repo.Delete(id)
}

func (s *userService) GetProfile(userID uint) (*dto.UserResponse, error) {
	return s.GetByID(userID)
}

func (s *userService) UpdateProfile(userID uint, req dto.UpdateProfileRequest) (*dto.UserResponse, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, errors.ErrNotFound
	}

	if req.Name != "" {
		user.Name = req.Name
	}

	if err := s.repo.Update(user); err != nil {
		return nil, errors.ErrInternal
	}

	return toUserResponse(user), nil
}

func toUserResponse(user *models.User) *dto.UserResponse {
	return &dto.UserResponse{
		ID:       user.ID,
		Email:    user.Email,
		Name:     user.Name,
		Role:     user.Role,
		IsActive: user.IsActive,
	}
}
