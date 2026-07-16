package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"taskapp/internal/domain"
)

// List returns tasks matching the filter, newest first. Filters are applied as
// parameterized predicates so user input never reaches SQL as text.
func (s *Store) List(ctx context.Context, f domain.TaskFilter) ([]domain.Task, error) {
	var sb strings.Builder
	sb.WriteString("SELECT " + taskColumns + " FROM tasks WHERE 1=1")

	args := make([]any, 0, 3)
	next := func() string {
		args = append(args, nil)
		return fmt.Sprintf("$%d", len(args))
	}

	if f.Status != nil {
		p := next()
		args[len(args)-1] = string(*f.Status)
		sb.WriteString(" AND status = " + p)
	}
	if f.Priority != nil {
		p := next()
		args[len(args)-1] = string(*f.Priority)
		sb.WriteString(" AND priority = " + p)
	}
	if f.Search != "" {
		p := next()
		args[len(args)-1] = "%" + escapeLike(f.Search) + "%"
		sb.WriteString(" AND title ILIKE " + p + " ESCAPE '\\'")
	}
	sb.WriteString(" ORDER BY created_at DESC")

	rows, err := s.pool.Query(ctx, sb.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("query tasks: %w", err)
	}
	defer rows.Close()

	tasks := make([]domain.Task, 0)
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tasks: %w", err)
	}
	return tasks, nil
}

// Get returns a single task or domain.NotFound.
func (s *Store) Get(ctx context.Context, id string) (domain.Task, error) {
	row := s.pool.QueryRow(ctx, "SELECT "+taskColumns+" FROM tasks WHERE id = $1", id)
	t, err := scanTask(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, domain.NotFound()
	}
	if err != nil {
		return domain.Task{}, fmt.Errorf("get task: %w", err)
	}
	return t, nil
}

// Create inserts a task. Status is not accepted here; the column default ('todo')
// enforces the "new tasks start at Todo" rule at the database level.
func (s *Store) Create(ctx context.Context, in domain.CreateTaskInput) (domain.Task, error) {
	row := s.pool.QueryRow(ctx,
		`INSERT INTO tasks (title, description, priority)
		 VALUES ($1, $2, $3)
		 RETURNING `+taskColumns,
		in.Title, in.Description, string(in.Priority),
	)
	t, err := scanTask(row)
	if err != nil {
		return domain.Task{}, fmt.Errorf("create task: %w", err)
	}
	return t, nil
}

// Update applies a partial update to non-status fields. Returns domain.NotFound
// when the id does not exist.
func (s *Store) Update(ctx context.Context, id string, in domain.UpdateTaskInput) (domain.Task, error) {
	sets := []string{"updated_at = now()"}
	args := make([]any, 0, 4)

	if in.Title != nil {
		args = append(args, *in.Title)
		sets = append(sets, fmt.Sprintf("title = $%d", len(args)))
	}
	if in.Description != nil {
		args = append(args, *in.Description)
		sets = append(sets, fmt.Sprintf("description = $%d", len(args)))
	}
	if in.Priority != nil {
		args = append(args, string(*in.Priority))
		sets = append(sets, fmt.Sprintf("priority = $%d", len(args)))
	}

	args = append(args, id)
	q := fmt.Sprintf("UPDATE tasks SET %s WHERE id = $%d RETURNING %s",
		strings.Join(sets, ", "), len(args), taskColumns)

	row := s.pool.QueryRow(ctx, q, args...)
	t, err := scanTask(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, domain.NotFound()
	}
	if err != nil {
		return domain.Task{}, fmt.Errorf("update task: %w", err)
	}
	return t, nil
}

// SetStatus transitions a task's status under a row lock so concurrent status
// changes cannot both observe the same "from" state and race past the state
// machine. The transition rule is the single authority; the handler does not
// pre-check, avoiding a check-then-act gap.
func (s *Store) SetStatus(ctx context.Context, id string, to domain.Status) (domain.Task, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.Task{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var current string
	err = tx.QueryRow(ctx, "SELECT status FROM tasks WHERE id = $1 FOR UPDATE", id).Scan(&current)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, domain.NotFound()
	}
	if err != nil {
		return domain.Task{}, fmt.Errorf("lock task: %w", err)
	}

	from := domain.Status(current)
	if from == to {
		return domain.Task{}, domain.InvalidTransition(
			fmt.Sprintf("Task is already %q.", to.Label()))
	}
	if !domain.CanTransition(from, to) {
		return domain.Task{}, domain.InvalidTransition(
			fmt.Sprintf("Cannot move a task from %q to %q.", from.Label(), to.Label()))
	}

	row := tx.QueryRow(ctx,
		"UPDATE tasks SET status = $1, updated_at = now() WHERE id = $2 RETURNING "+taskColumns,
		string(to), id)
	t, err := scanTask(row)
	if err != nil {
		return domain.Task{}, fmt.Errorf("update status: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Task{}, fmt.Errorf("commit tx: %w", err)
	}
	return t, nil
}

// escapeLike neutralizes LIKE wildcards in user search input so a literal '%'
// or '_' does not widen the match.
func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}
