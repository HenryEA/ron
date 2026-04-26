package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"ron/internal/domain"
	"ron/internal/repository"
)

type UserUsecase struct {
	repo repository.UserRepository
}

func NewUserUsecase(r repository.UserRepository) *UserUsecase {
	return &UserUsecase{repo: r}
}

func (u *UserUsecase) CreateUser(ctx context.Context, firstName, lastName, phone, email string) (*domain.User, error) {
	if email == "" {
		return nil, errors.New("email is required")
	}

	user := &domain.User{
		ID:        uuid.NewString(),
		FirstName: firstName,
		LastName:  lastName,
		Phone:     phone,
		Email:     email,
	}

	if err := u.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (u *UserUsecase) GetUser(ctx context.Context, id string) (*domain.User, error) {
	return u.repo.GetByID(ctx, id)
}

func (u *UserUsecase) ListUsers(ctx context.Context) ([]*domain.User, error) {
	return u.repo.List(ctx)
}
