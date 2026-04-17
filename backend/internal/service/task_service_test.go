package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cto/ai-taskmanager/internal/domain"
	"github.com/cto/ai-taskmanager/internal/service"
	"github.com/cto/ai-taskmanager/internal/testutil"
	"github.com/google/uuid"
)

func newSvc() (*service.TaskService, *testutil.MockTaskRepo) {
	repo := testutil.NewMockTaskRepo()
	return service.NewTaskService(repo), repo
}

// --- Create ---

func TestCreate_Success(t *testing.T) {
	svc, repo := newSvc()
	task, err := svc.Create(context.Background(), domain.CreateTaskInput{
		Title:    "Buy milk",
		Priority: domain.PriorityHigh,
		Status:   domain.StatusPending,
	}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.Title != "Buy milk" {
		t.Errorf("title = %q, want %q", task.Title, "Buy milk")
	}
	if task.ID == uuid.Nil {
		t.Error("expected non-nil UUID")
	}
	if repo.Len() != 1 {
		t.Errorf("repo len = %d, want 1", repo.Len())
	}
}

func TestCreate_DefaultsApplied(t *testing.T) {
	svc, _ := newSvc()
	task, err := svc.Create(context.Background(), domain.CreateTaskInput{Title: "Do stuff"}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.Priority != domain.PriorityMedium {
		t.Errorf("default priority = %q, want medium", task.Priority)
	}
	if task.Status != domain.StatusPending {
		t.Errorf("default status = %q, want pending", task.Status)
	}
}

func TestCreate_EmptyTitle_ReturnsError(t *testing.T) {
	svc, _ := newSvc()
	_, err := svc.Create(context.Background(), domain.CreateTaskInput{Title: ""}, nil)
	if !errors.Is(err, service.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

func TestCreate_RepoError_Propagates(t *testing.T) {
	svc, repo := newSvc()
	repo.NextErr = errors.New("db down")
	_, err := svc.Create(context.Background(), domain.CreateTaskInput{Title: "X"}, nil)
	if err == nil {
		t.Error("expected error from repo, got nil")
	}
}

// --- GetByID ---

func TestGetByID_Found(t *testing.T) {
	svc, repo := newSvc()
	seeded := testutil.MakeTask("Task A")
	repo.Seed(seeded)

	task, err := svc.GetByID(context.Background(), seeded.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.ID != seeded.ID {
		t.Errorf("id = %v, want %v", task.ID, seeded.ID)
	}
}

func TestGetByID_NotFound_ReturnsErrNotFound(t *testing.T) {
	svc, _ := newSvc()
	_, err := svc.GetByID(context.Background(), uuid.New())
	if !errors.Is(err, service.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// --- List ---

func TestList_ReturnsAllTasks(t *testing.T) {
	svc, repo := newSvc()
	repo.Seed(testutil.MakeTask("A"), testutil.MakeTask("B"), testutil.MakeTask("C"))

	tasks, err := svc.List(context.Background(), domain.TaskFilter{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 3 {
		t.Errorf("len = %d, want 3", len(tasks))
	}
}

func TestList_FilterByStatus(t *testing.T) {
	svc, repo := newSvc()
	done := domain.StatusDone
	repo.Seed(
		testutil.MakeTask("done task", testutil.WithStatus(domain.StatusDone)),
		testutil.MakeTask("pending task"),
	)

	tasks, err := svc.List(context.Background(), domain.TaskFilter{Status: &done})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 1 {
		t.Errorf("filtered len = %d, want 1", len(tasks))
	}
	if tasks[0].Status != domain.StatusDone {
		t.Errorf("status = %q, want done", tasks[0].Status)
	}
}

func TestList_FilterByPriority(t *testing.T) {
	svc, repo := newSvc()
	high := domain.PriorityHigh
	repo.Seed(
		testutil.MakeTask("urgent", testutil.WithPriority(domain.PriorityHigh)),
		testutil.MakeTask("normal"),
	)

	tasks, err := svc.List(context.Background(), domain.TaskFilter{Priority: &high})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 1 || tasks[0].Priority != domain.PriorityHigh {
		t.Errorf("expected 1 high-priority task, got %d", len(tasks))
	}
}

func TestList_SearchByTitle(t *testing.T) {
	svc, repo := newSvc()
	repo.Seed(testutil.MakeTask("Buy groceries"), testutil.MakeTask("Call doctor"))

	// "grocer" is a common prefix of both "groceries" and "grocery"
	tasks, err := svc.List(context.Background(), domain.TaskFilter{Search: "grocer"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 1 || tasks[0].Title != "Buy groceries" {
		t.Errorf("search result unexpected: %v", tasks)
	}
}

func TestList_EmptyRepo_ReturnsNil(t *testing.T) {
	svc, _ := newSvc()
	tasks, err := svc.List(context.Background(), domain.TaskFilter{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("expected empty list, got %d items", len(tasks))
	}
}

// --- Update ---

func TestUpdate_Success(t *testing.T) {
	svc, repo := newSvc()
	seeded := testutil.MakeTask("Old title")
	repo.Seed(seeded)

	newTitle := "New title"
	updated, err := svc.Update(context.Background(), seeded.ID, domain.UpdateTaskInput{
		Title: &newTitle,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Title != "New title" {
		t.Errorf("title = %q, want %q", updated.Title, "New title")
	}
}

func TestUpdate_NotFound(t *testing.T) {
	svc, _ := newSvc()
	title := "x"
	_, err := svc.Update(context.Background(), uuid.New(), domain.UpdateTaskInput{Title: &title})
	if !errors.Is(err, service.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestUpdate_ClearDueDate(t *testing.T) {
	svc, repo := newSvc()
	seeded := testutil.MakeTask("Task with due date")
	repo.Seed(seeded)

	updated, err := svc.Update(context.Background(), seeded.ID, domain.UpdateTaskInput{
		ClearDueDate: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.DueDate != nil {
		t.Error("expected DueDate to be nil after clearing")
	}
}

// --- Delete ---

func TestDelete_Success(t *testing.T) {
	svc, repo := newSvc()
	seeded := testutil.MakeTask("To delete")
	repo.Seed(seeded)

	if err := svc.Delete(context.Background(), seeded.ID); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.Len() != 0 {
		t.Errorf("repo len = %d, want 0", repo.Len())
	}
}

func TestDelete_NotFound(t *testing.T) {
	svc, _ := newSvc()
	err := svc.Delete(context.Background(), uuid.New())
	if !errors.Is(err, service.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
