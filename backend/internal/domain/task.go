package domain

import (
	"time"

	"github.com/google/uuid"
)

type Priority string
type Status string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
)

const (
	StatusPending    Status = "pending"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type Task struct {
	ID          uuid.UUID  `json:"id"`
	UserID      *string    `json:"user_id,omitempty"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Priority    Priority   `json:"priority"`
	Status      Status     `json:"status"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	Category    string     `json:"category,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type TaskFilter struct {
	Status    *Status
	Priority  *Priority
	DueBefore *time.Time
	Search    string
	UserID    *string // nil = all tasks (superadmin), non-nil = filter by owner
}

type CreateTaskInput struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Priority    Priority   `json:"priority"`
	Status      Status     `json:"status"`
	DueDate     *time.Time `json:"due_date"`
	Category    string     `json:"category"`
}

type UpdateTaskInput struct {
	Title       *string    `json:"title,omitempty"`
	Description *string    `json:"description,omitempty"`
	Priority    *Priority  `json:"priority,omitempty"`
	Status      *Status    `json:"status,omitempty"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	Category    *string    `json:"category,omitempty"`
	ClearDueDate bool      `json:"clear_due_date,omitempty"`
}

// LLM result types

type CategorySuggestion struct {
	Category  string `json:"category"`
	Reasoning string `json:"reasoning"`
}

type DecomposeSuggestion struct {
	Subtasks  []string `json:"subtasks"`
	Reasoning string   `json:"reasoning"`
}

type PrioritySuggestion struct {
	Priority  Priority `json:"priority"`
	Reasoning string   `json:"reasoning"`
}
