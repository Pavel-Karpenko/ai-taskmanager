package repository

import (
	"context"

	"github.com/cto/ai-taskmanager/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, u *domain.User) error
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetSuperAdmin(ctx context.Context) (*domain.User, error)
	CountSuperAdmins(ctx context.Context) (int, error)
	ResetPassword(ctx context.Context, userID, newHash string) error
}
