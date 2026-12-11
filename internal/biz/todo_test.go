package biz_test

import (
	"context"
	"errors"
	"io"
	"log/slog"

	"github.com/go-kratos/kratos-layout/internal/biz"
	"github.com/go-kratos/kratos-layout/internal/domain"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	kratoserrors "github.com/go-kratos/kratos/v3/errors"
)

// stubTodoRepo is an in-memory domain.TodoRepo. Usecase specs stay independent
// of the storage boundary through it.
type stubTodoRepo struct {
	order []uuid.UUID
	todos map[uuid.UUID]*domain.Todo
}

func newStubTodoRepo() *stubTodoRepo {
	return &stubTodoRepo{todos: make(map[uuid.UUID]*domain.Todo)}
}

func (r *stubTodoRepo) FindByID(_ context.Context, id uuid.UUID) (*domain.Todo, error) {
	todo, ok := r.todos[id]
	if !ok || todo.Status == domain.TodoStatusDeleted {
		return nil, domain.ErrTodoNotFound
	}
	return cloneTodo(todo), nil
}

func (r *stubTodoRepo) ListTodos(_ context.Context, opts ...domain.ListOption) ([]*domain.Todo, error) {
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

func (r *stubTodoRepo) CreateTodo(_ context.Context, todo *domain.Todo) (*domain.Todo, error) {
	created := cloneTodo(todo)
	created.ID = uuid.Must(uuid.NewV7())
	created.Status = domain.TodoStatusActive
	r.order = append(r.order, created.ID)
	r.todos[created.ID] = cloneTodo(created)
	return created, nil
}

func (r *stubTodoRepo) UpdateTodo(_ context.Context, todo *domain.Todo) (*domain.Todo, error) {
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

func (r *stubTodoRepo) DeleteTodo(_ context.Context, id uuid.UUID) error {
	current, ok := r.todos[id]
	if !ok || current.Status == domain.TodoStatusDeleted {
		return domain.ErrTodoNotFound
	}
	current.Status = domain.TodoStatusDeleted
	return nil
}

// stubTodoRelay records the events the usecase publishes.
type stubTodoRelay struct {
	events []*domain.TodoEvent
	err    error
}

func (r *stubTodoRelay) PublishTodoChanged(_ context.Context, event *domain.TodoEvent) error {
	if r.err != nil {
		return r.err
	}
	r.events = append(r.events, &domain.TodoEvent{Action: event.Action, Todo: cloneTodo(event.Todo)})
	return nil
}

func cloneTodo(todo *domain.Todo) *domain.Todo {
	if todo == nil {
		return nil
	}
	clone := *todo
	return &clone
}

var _ = Describe("TodoUsecase", func() {
	var (
		ctx   context.Context
		repo  *stubTodoRepo
		relay *stubTodoRelay
		uc    *biz.TodoUsecase
	)

	BeforeEach(func() {
		// Setup
		ctx = context.Background()
		repo = newStubTodoRepo()
		relay = &stubTodoRelay{}
		logger := slog.New(slog.NewTextHandler(io.Discard, nil))
		uc = biz.NewTodoUsecase(repo, relay, logger)
	})

	// create stores one todo and returns it; shared by the CRUD specs.
	create := func() *domain.Todo {
		created, err := uc.CreateTodo(ctx, &domain.Todo{Title: "write tests", Content: "cover usecases"})
		Expect(err).ToNot(HaveOccurred())
		return created
	}

	Describe("CRUD", func() {
		It("assigns an id and active status on create", func() {
			// Exercise
			created := create()

			// Verify
			Expect(created.ID).ToNot(Equal(uuid.Nil))
			Expect(created.Status).To(Equal(domain.TodoStatusActive))
			Expect(created.Title).To(Equal("write tests"))
		})

		It("reads a stored todo", func() {
			// Setup
			created := create()

			// Exercise
			got, err := uc.GetTodo(ctx, created.ID)

			// Verify
			Expect(err).ToNot(HaveOccurred())
			Expect(got.Title).To(Equal("write tests"))
			Expect(got.Content).To(Equal("cover usecases"))
		})

		It("updates mutable fields", func() {
			// Setup
			created := create()

			// Exercise
			updated, err := uc.UpdateTodo(ctx, &domain.Todo{ID: created.ID, Title: "write more tests"})

			// Verify
			Expect(err).ToNot(HaveOccurred())
			Expect(updated.Title).To(Equal("write more tests"))
		})

		It("deletes and hides the record", func() {
			// Setup
			created := create()

			// Exercise
			err := uc.DeleteTodo(ctx, created.ID)

			// Verify
			Expect(err).ToNot(HaveOccurred())
			_, err = uc.GetTodo(ctx, created.ID)
			Expect(kratoserrors.IsNotFound(err)).To(BeTrue())
		})
	})

	Describe("events", func() {
		It("publishes created, updated and deleted once per write", func() {
			// Setup
			created, err := uc.CreateTodo(ctx, &domain.Todo{Title: "emit events"})
			Expect(err).ToNot(HaveOccurred())

			// Exercise
			_, err = uc.UpdateTodo(ctx, &domain.Todo{ID: created.ID, Title: "emit more events"})
			Expect(err).ToNot(HaveOccurred())
			Expect(uc.DeleteTodo(ctx, created.ID)).To(Succeed())

			// Verify
			actions := make([]domain.TodoChangeAction, 0, len(relay.events))
			for _, event := range relay.events {
				actions = append(actions, event.Action)
				Expect(event.Todo).ToNot(BeNil())
				Expect(event.Todo.ID).To(Equal(created.ID))
			}
			Expect(actions).To(Equal([]domain.TodoChangeAction{
				domain.TodoCreated, domain.TodoUpdated, domain.TodoDeleted,
			}))
		})

		It("swallows a relay failure after the write committed", func() {
			// Setup
			relay.err = errors.New("upstream down")

			// Exercise
			created, err := uc.CreateTodo(ctx, &domain.Todo{Title: "continues despite relay"})

			// Verify
			Expect(err).ToNot(HaveOccurred())
			Expect(created.ID).ToNot(Equal(uuid.Nil))
		})
	})

	Describe("validation", func() {
		missingID := func() uuid.UUID { return uuid.Must(uuid.NewV7()) }

		DescribeTable("maps bad input to typed errors",
			func(op func() error, wantMatcher func(error) bool) {
				// Exercise
				err := op()

				// Verify
				Expect(wantMatcher(err)).To(BeTrue(), "error = %v", err)
			},
			Entry("create with a blank title",
				func() error {
					_, err := uc.CreateTodo(context.Background(), &domain.Todo{Title: "  "})
					return err
				}, kratoserrors.IsBadRequest),
			Entry("get with a nil id",
				func() error {
					_, err := uc.GetTodo(context.Background(), uuid.Nil)
					return err
				}, kratoserrors.IsBadRequest),
			Entry("update without an id",
				func() error {
					_, err := uc.UpdateTodo(context.Background(), &domain.Todo{Title: "no id"})
					return err
				}, kratoserrors.IsBadRequest),
			Entry("delete with a nil id",
				func() error {
					return uc.DeleteTodo(context.Background(), uuid.Nil)
				}, kratoserrors.IsBadRequest),
			Entry("get a missing record",
				func() error {
					_, err := uc.GetTodo(context.Background(), missingID())
					return err
				}, kratoserrors.IsNotFound),
		)
	})
})
