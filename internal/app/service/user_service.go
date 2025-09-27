package service

import (
	"go-ms-template/internal/domain/user"
	"log/slog"
)

type UserService interface {
	FindAllUsers() ([]user.User, error)
}

type service struct {
	userRepository user.Repository
}

func NewUserService(userRepo user.Repository) UserService {
	return &service{
		userRepository: userRepo,
	}
}

func (s *service) FindAllUsers() ([]user.User, error) {
	users, err := s.userRepository.FindAll()
	if err != nil {
		slog.Error("UserService:FindAllUsers", "error", err)
		return nil, user.ErrNone
	}

	return users, nil
}
