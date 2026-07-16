package domain

import "time"

// Task is the core aggregate. JSON tags are camelCase to match the frontend
// contract; the store maps snake_case columns explicitly.
type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	Priority    Priority  `json:"priority"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// CreateTaskInput is validated, normalized input for creating a task. Status is
// never accepted from the client — a new task always starts at Todo.
type CreateTaskInput struct {
	Title       string
	Description string
	Priority    Priority
}

// UpdateTaskInput is a partial update. Nil pointers mean "leave unchanged".
// Status is intentionally absent: status changes go through the dedicated
// transition path so the state machine is always enforced.
type UpdateTaskInput struct {
	Title       *string
	Description *string
	Priority    *Priority
}

// TaskFilter narrows a list query. Zero values mean "no constraint".
type TaskFilter struct {
	Status   *Status
	Priority *Priority
	Search   string
}
