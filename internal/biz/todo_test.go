package biz

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/go-kratos/kratos-layout/internal/domain"

	kratoserrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/google/uuid"
)

// fakeTodoRepo is an in-memory domain.TodoRepo. Usecase tests use it to stay
// independent of the storage boundary.
type fakeTodoRepo struct {
	order []uuid.UUID
	todos map[uuid.UUID]*domain.Todo
}

func newFakeTodoRepo() *fakeTodoRepo {
	return &fakeTodoRepo{todos: make(map[uuid.UUID]*domain.Todo)}
}

func (r *fakeTodoRepo) FindByID(_ context.Context, id uuid.UUID) (*domain.Todo, error) {
	todo, ok := r.todos[id]
	if !ok || todo.Status == domain.TodoStatusDeleted {
		return nil, domain.ErrTodoNotFound
	}
	return cloneTodo(todo), nil
}

func (r *fakeTodoRepo) ListTodos(_ context.Context, opts ...domain.ListOption) ([]*domain.Todo, error) {
	options := domain.ApplyListOptions(opts...)
	if options.Offset < 0 || options.Limit <= 0 {
		return nil, domain.ErrTodoInvalidArgument
	}
	todos := make([]*domain.Todo, 0, len(r.order))
	for _, id := range r.order {
		if todo, ok := r.todos[id]; ok && todo.Status == domain.TodoStatusActive {
			todos = append(todos, cloneTodo(todo))
		}
	}
	if options.Offset >= len(todos) {
		return []*domain.Todo{}, nil
	}
	end := min(options.Offset+options.Limit, len(todos))
	return todos[options.Offset:end], nil
}

func (r *fakeTodoRepo) CreateTodo(_ context.Context, todo *domain.Todo) (*domain.Todo, error) {
	created := cloneTodo(todo)
	created.ID = uuid.Must(uuid.NewV7())
	created.Status = domain.TodoStatusActive
	r.order = append(r.order, created.ID)
	r.todos[created.ID] = cloneTodo(created)
	return created, nil
}

func (r *fakeTodoRepo) UpdateTodo(_ context.Context, todo *domain.Todo) (*domain.Todo, error) {
	current, ok := r.todos[todo.ID]
	if !ok || current.Status == domain.TodoStatusDeleted {
		return nil, domain.ErrTodoNotFound
	}
	updated := cloneTodo(todo)
	// status moves only through DeleteTodo, matching the real repo.
	updated.Status = current.Status
	r.todos[updated.ID] = cloneTodo(updated)
	return updated, nil
}

func (r *fakeTodoRepo) DeleteTodo(_ context.Context, id uuid.UUID) error {
	current, ok := r.todos[id]
	if !ok || current.Status == domain.TodoStatusDeleted {
		return domain.ErrTodoNotFound
	}
	current.Status = domain.TodoStatusDeleted
	return nil
}

// fakeTodoRelay records the events the usecase publishes.
type fakeTodoRelay struct {
	events []*domain.TodoEvent
	err    error
}

func (r *fakeTodoRelay) PublishTodoChanged(_ context.Context, event *domain.TodoEvent) error {
	if r.err != nil {
		return r.err
	}
	r.events = append(r.events, &domain.TodoEvent{Action: event.Action, Todo: cloneTodo(event.Todo)})
	return nil
}

func newTestUsecase() (*TodoUsecase, *fakeTodoRepo, *fakeTodoRelay) {
	repo := newFakeTodoRepo()
	relay := &fakeTodoRelay{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewTodoUsecase(repo, relay, logger), repo, relay
}

func TestTodoUsecaseCRUD(t *testing.T) {
	ctx := context.Background()
	uc, _, _ := newTestUsecase()

	created, err := uc.CreateTodo(ctx, &domain.Todo{Title: "write tests", Content: "cover usecases"})
	if err != nil {
		t.Fatalf("CreateTodo() error = %v", err)
	}
	if created.ID == uuid.Nil {
		t.Fatal("CreateTodo() did not assign an id")
	}
	if created.Status != domain.TodoStatusActive {
		t.Fatalf("CreateTodo() status = %v, want active", created.Status)
	}

	got, err := uc.GetTodo(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetTodo() error = %v", err)
	}
	if got.Title != "write tests" {
		t.Fatalf("GetTodo() title = %q, want write tests", got.Title)
	}

	updated, err := uc.UpdateTodo(ctx, &domain.Todo{ID: created.ID, Title: "write more tests"})
	if err != nil {
		t.Fatalf("UpdateTodo() error = %v", err)
	}
	if updated.Title != "write more tests" {
		t.Fatalf("UpdateTodo() title = %q, want write more tests", updated.Title)
	}

	if err := uc.DeleteTodo(ctx, created.ID); err != nil {
		t.Fatalf("DeleteTodo() error = %v", err)
	}
	if _, err := uc.GetTodo(ctx, created.ID); !kratoserrors.IsNotFound(err) {
		t.Fatalf("GetTodo() after delete error = %v, want not found", err)
	}
}

func TestTodoUsecasePublishesEvents(t *testing.T) {
	ctx := context.Background()
	uc, _, relay := newTestUsecase()

	created, err := uc.CreateTodo(ctx, &domain.Todo{Title: "emit events"})
	if err != nil {
		t.Fatalf("CreateTodo() error = %v", err)
	}
	if _, err := uc.UpdateTodo(ctx, &domain.Todo{ID: created.ID, Title: "emit more events"}); err != nil {
		t.Fatalf("UpdateTodo() error = %v", err)
	}
	if err := uc.DeleteTodo(ctx, created.ID); err != nil {
		t.Fatalf("DeleteTodo() error = %v", err)
	}

	want := []domain.TodoChangeAction{domain.TodoCreated, domain.TodoUpdated, domain.TodoDeleted}
	if len(relay.events) != len(want) {
		t.Fatalf("emitted %d events, want %d", len(relay.events), len(want))
	}
	for i, action := range want {
		if relay.events[i].Action != action {
			t.Fatalf("event %d action = %q, want %q", i, relay.events[i].Action, action)
		}
		if relay.events[i].Todo == nil || relay.events[i].Todo.ID != created.ID {
			t.Fatalf("event %d todo = %+v, want the created todo", i, relay.events[i].Todo)
		}
	}
}

// A relay failure happens after the write committed, so it must be logged and
// swallowed rather than turned into a failed request.
func TestTodoUsecaseSwallowsRelayFailure(t *testing.T) {
	ctx := context.Background()
	uc, _, relay := newTestUsecase()
	relay.err = errors.New("upstream down")

	created, err := uc.CreateTodo(ctx, &domain.Todo{Title: "continues despite relay"})
	if err != nil {
		t.Fatalf("CreateTodo() error = %v, want the write to succeed", err)
	}
	if created.ID == uuid.Nil {
		t.Fatal("CreateTodo() did not assign an id")
	}
}

func TestTodoUsecaseValidation(t *testing.T) {
	ctx := context.Background()
	uc, _, _ := newTestUsecase()

	if _, err := uc.CreateTodo(ctx, &domain.Todo{Title: "  "}); !kratoserrors.IsBadRequest(err) {
		t.Fatalf("CreateTodo(blank title) error = %v, want bad request", err)
	}
	if _, err := uc.GetTodo(ctx, uuid.Nil); !kratoserrors.IsBadRequest(err) {
		t.Fatalf("GetTodo(nil id) error = %v, want bad request", err)
	}
	if _, err := uc.UpdateTodo(ctx, &domain.Todo{Title: "no id"}); !kratoserrors.IsBadRequest(err) {
		t.Fatalf("UpdateTodo(no id) error = %v, want bad request", err)
	}
	if err := uc.DeleteTodo(ctx, uuid.Nil); !kratoserrors.IsBadRequest(err) {
		t.Fatalf("DeleteTodo(nil id) error = %v, want bad request", err)
	}
	missing := uuid.Must(uuid.NewV7())
	if _, err := uc.GetTodo(ctx, missing); !kratoserrors.IsNotFound(err) {
		t.Fatalf("GetTodo(missing) error = %v, want not found", err)
	}
}

func cloneTodo(todo *domain.Todo) *domain.Todo {
	if todo == nil {
		return nil
	}
	clone := *todo
	return &clone
}
