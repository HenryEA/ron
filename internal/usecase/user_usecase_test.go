package usecase

import (
	"context"
	"testing"

	"ron/internal/domain"
)

// Mock repository
type mockUserRepo struct{}

func (m *mockUserRepo) Create(ctx context.Context, user *domain.User) error {
	return nil
}
func (m *mockUserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	return nil, nil
}
func (m *mockUserRepo) List(ctx context.Context) ([]*domain.User, error) {
	return nil, nil
}

func TestCreateUser_Success(t *testing.T) {
	repo := &mockUserRepo{}
	uc := NewUserUsecase(repo)

	user, err := uc.CreateUser(context.Background(), "Henry", "Doe", "080", "henry@test.com")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if user.Email != "henry@test.com" {
		t.Errorf("expected email to match")
	}
}

func TestCreateUser_NoEmail(t *testing.T) {
	repo := &mockUserRepo{}
	uc := NewUserUsecase(repo)

	_, err := uc.CreateUser(context.Background(), "Henry", "Doe", "080", "")

	if err == nil {
		t.Errorf("expected error for missing email")
	}
}