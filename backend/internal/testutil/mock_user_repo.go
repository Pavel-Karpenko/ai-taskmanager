package testutil

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/cto/ai-taskmanager/internal/domain"
)

// MockUserRepo is an in-memory UserRepository for unit tests.
type MockUserRepo struct {
	mu      sync.Mutex
	users   map[string]*domain.User
	NextErr error
}

func NewMockUserRepo() *MockUserRepo {
	return &MockUserRepo{users: make(map[string]*domain.User)}
}

func (r *MockUserRepo) popErr() error {
	if r.NextErr != nil {
		err := r.NextErr
		r.NextErr = nil
		return err
	}
	return nil
}

func (r *MockUserRepo) Create(ctx context.Context, u *domain.User) error {
	if err := r.popErr(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.users {
		if existing.Email == u.Email || existing.Username == u.Username {
			return fmt.Errorf("duplicate key: unique constraint violation")
		}
	}
	cp := *u
	r.users[u.ID] = &cp
	return nil
}

func (r *MockUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	if err := r.popErr(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.users {
		if strings.EqualFold(u.Email, email) {
			cp := *u
			return &cp, nil
		}
	}
	return nil, nil
}

func (r *MockUserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	if err := r.popErr(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[id]
	if !ok {
		return nil, nil
	}
	cp := *u
	return &cp, nil
}

func (r *MockUserRepo) GetSuperAdmin(ctx context.Context) (*domain.User, error) {
	if err := r.popErr(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.users {
		if u.Role == domain.RoleSuperAdmin {
			cp := *u
			return &cp, nil
		}
	}
	return nil, nil
}

func (r *MockUserRepo) CountSuperAdmins(ctx context.Context) (int, error) {
	if err := r.popErr(); err != nil {
		return 0, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, u := range r.users {
		if u.Role == domain.RoleSuperAdmin {
			n++
		}
	}
	return n, nil
}

func (r *MockUserRepo) ResetPassword(ctx context.Context, userID, newHash string) error {
	if err := r.popErr(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[userID]
	if !ok {
		return fmt.Errorf("user not found: %s", userID)
	}
	u.PasswordHash = newHash
	return nil
}

// SeedUser pre-populates the repo without uniqueness checks.
func (r *MockUserRepo) SeedUser(u *domain.User) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *u
	r.users[u.ID] = &cp
}

// Len returns the number of stored users.
func (r *MockUserRepo) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.users)
}
