package data

import (
	"bytes"
	"context"
	"slices"
	"sync"
	"time"

	"github.com/go-kratos/kratos-layout/internal/domain"

	"github.com/google/uuid"
)

// todoRepo is an in-memory repository. The sample store keeps records in a map
// so the template runs with no database; a real repo implements the same
// interface on top of a storage client held in Data.
type todoRepo struct {
	data *Data

	mu    sync.RWMutex
	todos map[uuid.UUID]*domain.Todo
}

// NewTodoRepo creates a new TodoRepo instance.
func NewTodoRepo(data *Data) domain.TodoRepo {
	return &todoRepo{
		data:  data,
		todos: make(map[uuid.UUID]*domain.Todo),
	}
}

func (r *todoRepo) FindByID(_ context.Context, id uuid.UUID) (*domain.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	po, ok := r.todos[id]
	if !ok {
		return nil, domain.ErrTodoNotFound
	}
	return cloneTodo(po), nil
}

func (r *todoRepo) ListTodos(_ context.Context, opts ...domain.ListOption) ([]*domain.Todo, error) {
	options := domain.ApplyListOptions(opts...)
	if options.Offset < 0 || options.Limit <= 0 {
		return nil, domain.ErrTodoInvalidArgument
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	// Stable order: id is a UUIDv7, so byte order equals creation order. That
	// gives offset pagination a total order without a separate sort key.
	todos := make([]*domain.Todo, 0, len(r.todos))
	for _, todo := range r.todos {
		todos = append(todos, cloneTodo(todo))
	}
	slices.SortFunc(todos, func(a, b *domain.Todo) int {
		return bytes.Compare(a.ID[:], b.ID[:])
	})

	// ListOptions.Filter and ListOptions.OrderBy are parsed and validated at the
	// service boundary but not applied here: the sample store has no query
	// engine. A real repo translates them into its storage query language.
	if options.Offset >= len(todos) {
		return []*domain.Todo{}, nil
	}
	end := options.Offset + options.Limit
	if end > len(todos) {
		end = len(todos)
	}
	return todos[options.Offset:end], nil
}

func (r *todoRepo) CreateTodo(_ context.Context, t *domain.Todo) (*domain.Todo, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	po := &domain.Todo{
		ID:        id,
		Title:     t.Title,
		Content:   t.Content,
		Completed: t.Completed,
		Status:    domain.TodoStatusActive,
		CreatedAt: now,
		UpdatedAt: now,
	}

	r.mu.Lock()
	r.todos[po.ID] = cloneTodo(po)
	r.mu.Unlock()
	return cloneTodo(po), nil
}

func (r *todoRepo) UpdateTodo(_ context.Context, t *domain.Todo) (*domain.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	current, ok := r.todos[t.ID]
	if !ok {
		return nil, domain.ErrTodoNotFound
	}
	// status is not updatable here: it moves only through DeleteTodo.
	updated := cloneTodo(current)
	updated.Title = t.Title
	updated.Content = t.Content
	updated.Completed = t.Completed
	updated.UpdatedAt = time.Now()
	r.todos[updated.ID] = cloneTodo(updated)
	return cloneTodo(updated), nil
}

// DeleteTodo removes the record. The sample store keeps no tombstones.
func (r *todoRepo) DeleteTodo(_ context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.todos[id]; !ok {
		return domain.ErrTodoNotFound
	}
	delete(r.todos, id)
	return nil
}

// cloneTodo returns a copy so callers never share a pointer with the map.
func cloneTodo(t *domain.Todo) *domain.Todo {
	if t == nil {
		return nil
	}
	clone := *t
	return &clone
}
