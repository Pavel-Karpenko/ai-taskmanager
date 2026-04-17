// Package testutil provides shared test helpers. Not used in production.
package testutil

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/cto/ai-taskmanager/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// MockTaskRepo is an in-memory TaskRepository for unit tests.
type MockTaskRepo struct {
	mu      sync.Mutex
	tasks   map[uuid.UUID]*domain.Task
	NextErr error // if set, the next call returns this error (then clears it)
}

func NewMockTaskRepo() *MockTaskRepo {
	return &MockTaskRepo{tasks: make(map[uuid.UUID]*domain.Task)}
}

func (m *MockTaskRepo) popErr() error {
	if m.NextErr != nil {
		err := m.NextErr
		m.NextErr = nil
		return err
	}
	return nil
}

func (m *MockTaskRepo) Create(ctx context.Context, task *domain.Task) error {
	if err := m.popErr(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := *task
	m.tasks[task.ID] = &cp
	return nil
}

func (m *MockTaskRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	if err := m.popErr(); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tasks[id]
	if !ok {
		return nil, nil
	}
	cp := *t
	return &cp, nil
}

func (m *MockTaskRepo) List(ctx context.Context, filter domain.TaskFilter) ([]*domain.Task, error) {
	if err := m.popErr(); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var result []*domain.Task
	for _, t := range m.tasks {
		if filter.UserID != nil && (t.UserID == nil || *t.UserID != *filter.UserID) {
			continue
		}
		if filter.Status != nil && t.Status != *filter.Status {
			continue
		}
		if filter.Priority != nil && t.Priority != *filter.Priority {
			continue
		}
		if filter.Search != "" {
			lo := strings.ToLower(filter.Search)
			if !strings.Contains(strings.ToLower(t.Title), lo) &&
				!strings.Contains(strings.ToLower(t.Description), lo) {
				continue
			}
		}
		cp := *t
		result = append(result, &cp)
	}
	return result, nil
}

func (m *MockTaskRepo) Update(ctx context.Context, task *domain.Task) error {
	if err := m.popErr(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.tasks[task.ID]; !ok {
		return pgx.ErrNoRows
	}
	cp := *task
	m.tasks[task.ID] = &cp
	return nil
}

func (m *MockTaskRepo) Delete(ctx context.Context, id uuid.UUID) error {
	if err := m.popErr(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.tasks[id]; !ok {
		return pgx.ErrNoRows
	}
	delete(m.tasks, id)
	return nil
}

// Seed pre-populates the repo with tasks.
func (m *MockTaskRepo) Seed(tasks ...*domain.Task) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, t := range tasks {
		cp := *t
		m.tasks[t.ID] = &cp
	}
}

// Len returns the number of stored tasks.
func (m *MockTaskRepo) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.tasks)
}

// MakeTask builds a valid Task with sensible defaults for tests.
func MakeTask(title string, opts ...func(*domain.Task)) *domain.Task {
	t := &domain.Task{
		ID:          uuid.New(),
		Title:       title,
		Description: "test description",
		Priority:    domain.PriorityMedium,
		Status:      domain.StatusPending,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
	for _, opt := range opts {
		opt(t)
	}
	return t
}

// WithPriority is a MakeTask option.
func WithPriority(p domain.Priority) func(*domain.Task) {
	return func(t *domain.Task) { t.Priority = p }
}

// WithStatus is a MakeTask option.
func WithStatus(s domain.Status) func(*domain.Task) {
	return func(t *domain.Task) { t.Status = s }
}

// WithUserID is a MakeTask option.
func WithUserID(id string) func(*domain.Task) {
	return func(t *domain.Task) { t.UserID = &id }
}
