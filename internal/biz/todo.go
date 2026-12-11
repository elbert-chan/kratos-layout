// Package biz holds the usecases: the transactions of the todo domain. A
// usecase orchestrates domain objects and the outbound interfaces declared in
// internal/domain. It owns no storage client and no wire format.
package biz

import (
	"context"
	"log/slog"
	"strings"

	"github.com/go-kratos/kratos-layout/internal/domain"

	"github.com/google/uuid"
	"github.com/google/wire"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(NewTodoUsecase)

// TodoUsecase is a Todo usecase.
type TodoUsecase struct {
	repo  domain.TodoRepo
	relay domain.TodoRelay
	log   *slog.Logger
}

// NewTodoUsecase creates a Todo usecase.
func NewTodoUsecase(repo domain.TodoRepo, relay domain.TodoRelay, logger *slog.Logger) *TodoUsecase {
	return &TodoUsecase{
		repo:  repo,
		relay: relay,
		// Scope the logger once here so every line from this usecase is
		// attributable without repeating the component on each call.
		log: logger.With("component", "biz.todo"),
	}
}

// GetTodo returns a todo by ID.
func (uc *TodoUsecase) GetTodo(ctx context.Context, id uuid.UUID) (*domain.Todo, error) {
	if id == uuid.Nil {
		return nil, domain.ErrTodoInvalidArgument
	}
	return uc.repo.FindByID(ctx, id)
}

// ListTodos lists todos.
func (uc *TodoUsecase) ListTodos(ctx context.Context, opts ...domain.ListOption) ([]*domain.Todo, error) {
	return uc.repo.ListTodos(ctx, opts...)
}

// CreateTodo creates a todo.
func (uc *TodoUsecase) CreateTodo(ctx context.Context, todo *domain.Todo) (*domain.Todo, error) {
	if err := validateTodo(todo); err != nil {
		return nil, err
	}
	created, err := uc.repo.CreateTodo(ctx, todo)
	if err != nil {
		return nil, err
	}
	uc.publish(ctx, domain.TodoCreated, created)
	return created, nil
}

// UpdateTodo updates a todo.
func (uc *TodoUsecase) UpdateTodo(ctx context.Context, todo *domain.Todo) (*domain.Todo, error) {
	if todo == nil || todo.ID == uuid.Nil {
		return nil, domain.ErrTodoInvalidArgument
	}
	if err := validateTodo(todo); err != nil {
		return nil, err
	}
	updated, err := uc.repo.UpdateTodo(ctx, todo)
	if err != nil {
		return nil, err
	}
	uc.publish(ctx, domain.TodoUpdated, updated)
	return updated, nil
}

// DeleteTodo deletes a todo.
func (uc *TodoUsecase) DeleteTodo(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return domain.ErrTodoInvalidArgument
	}
	if err := uc.repo.DeleteTodo(ctx, id); err != nil {
		return err
	}
	uc.publish(ctx, domain.TodoDeleted, &domain.Todo{ID: id, Status: domain.TodoStatusDeleted})
	return nil
}

// publish notifies downstream systems about a committed change. Delivery is
// best-effort: the write already committed, so a relay failure must not surface
// as a failed request. A retry queue is the production answer; the log line is
// the seam where it would hook in.
func (uc *TodoUsecase) publish(ctx context.Context, action domain.TodoChangeAction, todo *domain.Todo) {
	if uc.relay == nil {
		return
	}
	if err := uc.relay.PublishTodoChanged(ctx, &domain.TodoEvent{Action: action, Todo: todo}); err != nil {
		uc.log.ErrorContext(ctx, "publish todo change failed",
			slog.String("action", string(action)),
			slog.String("todo_id", todo.ID.String()),
			slog.Any("err", err),
		)
	}
}

func validateTodo(todo *domain.Todo) error {
	if todo == nil || strings.TrimSpace(todo.Title) == "" {
		return domain.ErrTodoInvalidArgument
	}
	return nil
}
