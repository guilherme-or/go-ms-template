package repository

import (
	"go-ms-template/internal/domain/user"
	"time"

	"github.com/google/uuid"
)

type inMemoryUserRepository struct {
	users []user.User
}

func InMemoryUserRepository() user.Repository {
	return &inMemoryUserRepository{
		users: []user.User{
			{
				UUID:      uuid.New().String(),
				Name:      "Alice",
				Email:     "alice@email.com",
				Phone:     "123-456",
				BirthDate: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			{
				UUID:      uuid.New().String(),
				Name:      "Bob",
				Email:     "bob@email.com",
				Phone:     "987-654",
				BirthDate: time.Date(1985, 5, 15, 0, 0, 0, 0, time.UTC),
			},
			{
				UUID:      uuid.New().String(),
				Name:      "Charlie",
				Email:     "charlie@email.com",
				Phone:     "555-555",
				BirthDate: time.Date(2000, 12, 31, 0, 0, 0, 0, time.UTC),
			},
		},
	}
}

func (r *inMemoryUserRepository) FindAll() ([]user.User, error) {
	return r.users, nil
}
