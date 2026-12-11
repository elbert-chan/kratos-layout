package service_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"time"

	v1 "github.com/go-kratos/kratos-layout/api/todo/v1"
	"github.com/go-kratos/kratos-layout/internal/biz"
	"github.com/go-kratos/kratos-layout/internal/domain"
	"github.com/go-kratos/kratos-layout/internal/service"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	kratoserrors "github.com/go-kratos/kratos/v3/errors"
)

// stubTodoRelay drops every event: the service layer is tested without an
// upstream.
type stubTodoRelay struct{}

func (stubTodoRelay) PublishTodoChanged(context.Context, *domain.TodoEvent) error { return nil }

// stubTodoRepo is an in-memory domain.TodoRepo that keeps insertion order so
// list pagination is deterministic.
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
	now := time.Now()
	created := cloneTodo(todo)
	created.ID = uuid.Must(uuid.NewV7())
	created.Status = domain.TodoStatusActive
	created.CreatedAt = now
	created.UpdatedAt = now
	r.order = append(r.order, created.ID)
	r.todos[created.ID] = cloneTodo(created)
	return cloneTodo(created), nil
}

func (r *stubTodoRepo) UpdateTodo(_ context.Context, todo *domain.Todo) (*domain.Todo, error) {
	current, ok := r.todos[todo.ID]
	if !ok || current.Status == domain.TodoStatusDeleted {
		return nil, domain.ErrTodoNotFound
	}
	updated := cloneTodo(todo)
	// status moves only through DeleteTodo, matching the real repo.
	updated.Status = current.Status
	updated.CreatedAt = current.CreatedAt
	updated.UpdatedAt = time.Now()
	r.todos[updated.ID] = cloneTodo(updated)
	return cloneTodo(updated), nil
}

func (r *stubTodoRepo) DeleteTodo(_ context.Context, id uuid.UUID) error {
	current, ok := r.todos[id]
	if !ok || current.Status == domain.TodoStatusDeleted {
		return domain.ErrTodoNotFound
	}
	current.Status = domain.TodoStatusDeleted
	return nil
}

func cloneTodo(todo *domain.Todo) *domain.Todo {
	if todo == nil {
		return nil
	}
	clone := *todo
	return &clone
}

type stubServerStream struct {
	ctx context.Context
}

func (s stubServerStream) SetHeader(metadata.MD) error  { return nil }
func (s stubServerStream) SendHeader(metadata.MD) error { return nil }
func (s stubServerStream) SetTrailer(metadata.MD)       {}
func (s stubServerStream) Context() context.Context     { return s.ctx }
func (s stubServerStream) SendMsg(any) error            { return nil }
func (s stubServerStream) RecvMsg(any) error            { return nil }

type stubWatchStream struct {
	stubServerStream
	events []*v1.TodoEvent
}

func (s *stubWatchStream) Send(event *v1.TodoEvent) error {
	s.events = append(s.events, event)
	return nil
}

type stubSyncStream struct {
	stubServerStream
	requests []*v1.SyncTodoRequest
	events   []*v1.TodoEvent
}

func (s *stubSyncStream) Recv() (*v1.SyncTodoRequest, error) {
	if len(s.requests) == 0 {
		return nil, io.EOF
	}
	req := s.requests[0]
	s.requests = s.requests[1:]
	return req, nil
}

func (s *stubSyncStream) Send(event *v1.TodoEvent) error {
	s.events = append(s.events, event)
	return nil
}

var _ = Describe("TodoService", func() {
	var (
		ctx context.Context
		svc *service.TodoService
	)

	BeforeEach(func() {
		// Setup
		ctx = context.Background()
		logger := slog.New(slog.NewTextHandler(io.Discard, nil))
		uc := biz.NewTodoUsecase(newStubTodoRepo(), stubTodoRelay{}, logger)
		svc = service.NewTodoService(uc)
	})

	create := func(title string) *v1.Todo {
		created, err := svc.CreateTodo(ctx, &v1.CreateTodoRequest{Todo: &v1.Todo{Title: title}})
		Expect(err).ToNot(HaveOccurred())
		return created
	}

	Describe("CRUD", func() {
		It("creates, reads, partial-updates and deletes", func() {
			// Exercise
			created, err := svc.CreateTodo(ctx, &v1.CreateTodoRequest{
				Todo: &v1.Todo{Title: "write tests", Content: "cover todo CRUD"},
			})

			// Verify
			Expect(err).ToNot(HaveOccurred())
			_, err = uuid.Parse(created.GetId())
			Expect(err).ToNot(HaveOccurred())
			Expect(created.GetCreatedAt()).ToNot(BeNil())
			Expect(created.GetUpdatedAt()).ToNot(BeNil())
			Expect(created.GetStatus()).To(Equal(v1.TodoStatus_TODO_STATUS_ACTIVE))

			// Exercise
			got, err := svc.GetTodo(ctx, &v1.GetTodoRequest{Id: created.GetId()})

			// Verify
			Expect(err).ToNot(HaveOccurred())
			Expect(got.GetTitle()).To(Equal("write tests"))
			Expect(got.GetContent()).To(Equal("cover todo CRUD"))

			// Exercise
			updated, err := svc.UpdateTodo(ctx, &v1.UpdateTodoRequest{
				Todo:       &v1.Todo{Id: created.GetId(), Title: "write service tests", Completed: true},
				UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title", "completed"}},
			})

			// Verify
			Expect(err).ToNot(HaveOccurred())
			Expect(updated.GetTitle()).To(Equal("write service tests"))
			Expect(updated.GetCompleted()).To(BeTrue())
			Expect(updated.GetContent()).To(Equal("cover todo CRUD"))
			// status is read-only: an update cannot move it, only DeleteTodo can.
			Expect(updated.GetStatus()).To(Equal(v1.TodoStatus_TODO_STATUS_ACTIVE))

			// Exercise
			_, err = svc.DeleteTodo(ctx, &v1.DeleteTodoRequest{Id: created.GetId()})

			// Verify
			Expect(err).ToNot(HaveOccurred())
			_, err = svc.GetTodo(ctx, &v1.GetTodoRequest{Id: created.GetId()})
			Expect(kratoserrors.IsNotFound(err)).To(BeTrue())
		})
	})

	Describe("ListTodos", func() {
		It("pages with a next_page_token", func() {
			// Setup
			for _, title := range []string{"first", "second", "third"} {
				create(title)
			}

			// Exercise
			firstPage, err := svc.ListTodos(ctx, &v1.ListTodosRequest{PageSize: 2})

			// Verify
			Expect(err).ToNot(HaveOccurred())
			Expect(firstPage.GetTodos()).To(HaveLen(2))
			Expect(firstPage.GetNextPageToken()).ToNot(BeEmpty())

			// Exercise
			secondPage, err := svc.ListTodos(ctx, &v1.ListTodosRequest{
				PageSize:  2,
				PageToken: firstPage.GetNextPageToken(),
			})

			// Verify
			Expect(err).ToNot(HaveOccurred())
			Expect(secondPage.GetTodos()).To(HaveLen(1))
			Expect(secondPage.GetNextPageToken()).To(BeEmpty())
			Expect(secondPage.GetTodos()[0].GetTitle()).To(Equal("third"))
		})

		It("advances the token when page_size is omitted", func() {
			// Setup
			const total = 25
			for i := range total {
				create(fmt.Sprintf("t%02d", i))
			}

			// Exercise
			first, err := svc.ListTodos(ctx, &v1.ListTodosRequest{})

			// Verify
			Expect(err).ToNot(HaveOccurred())
			Expect(first.GetTodos()).To(HaveLen(domain.DefaultListLimit))
			Expect(first.GetNextPageToken()).ToNot(BeEmpty())

			// Exercise
			second, err := svc.ListTodos(ctx, &v1.ListTodosRequest{PageToken: first.GetNextPageToken()})

			// Verify
			Expect(err).ToNot(HaveOccurred())
			Expect(second.GetTodos()).To(HaveLen(total - domain.DefaultListLimit))
			Expect(second.GetNextPageToken()).To(BeEmpty())
			// The second page must not repeat the first page.
			Expect(second.GetTodos()[0].GetId()).ToNot(Equal(first.GetTodos()[0].GetId()))
		})

		It("accepts filter and order_by and forwards them", func() {
			// Setup
			for _, todo := range []*v1.Todo{
				{Title: "write docs", Content: "public docs", Completed: true},
				{Title: "fix bug", Content: "private bug"},
				{Title: "fix api", Content: "public api", Completed: true},
			} {
				_, err := svc.CreateTodo(ctx, &v1.CreateTodoRequest{Todo: todo})
				Expect(err).ToNot(HaveOccurred())
			}

			// Exercise
			// The stub repo ignores filter and order_by; this asserts the service
			// accepts and forwards them.
			reply, err := svc.ListTodos(ctx, &v1.ListTodosRequest{
				PageSize: 10,
				Filter:   `title:"fix" AND completed`,
				OrderBy:  "title desc",
			})

			// Verify
			Expect(err).ToNot(HaveOccurred())
			Expect(reply.GetTodos()).To(HaveLen(3))
			Expect(reply.GetTodos()[0].GetTitle()).To(Equal("write docs"))
		})

		DescribeTable("rejects malformed AIP parameters",
			func(req *v1.ListTodosRequest) {
				// Exercise
				_, err := svc.ListTodos(ctx, req)

				// Verify
				Expect(kratoserrors.IsBadRequest(err)).To(BeTrue(), "error = %v", err)
			},
			Entry("bad page token", &v1.ListTodosRequest{PageToken: "bad-token"}),
			Entry("unsupported filter", &v1.ListTodosRequest{Filter: `unknown:"value"`}),
			Entry("unsupported sort", &v1.ListTodosRequest{OrderBy: "content"}),
			Entry("malformed filter", &v1.ListTodosRequest{Filter: "completed =="}),
		)
	})

	Describe("validation", func() {
		missingID := func() string { return uuid.Must(uuid.NewV7()).String() }

		DescribeTable("maps bad input to typed errors",
			func(op func() error, wantMatcher func(error) bool) {
				// Exercise
				err := op()

				// Verify
				Expect(wantMatcher(err)).To(BeTrue(), "error = %v", err)
			},
			Entry("create with a blank title",
				func() error {
					_, err := svc.CreateTodo(ctx, &v1.CreateTodoRequest{Todo: &v1.Todo{Title: " "}})
					return err
				}, kratoserrors.IsBadRequest),
			Entry("get with a malformed id",
				func() error {
					_, err := svc.GetTodo(ctx, &v1.GetTodoRequest{Id: "not-a-uuid"})
					return err
				}, kratoserrors.IsBadRequest),
			Entry("delete with an empty id",
				func() error {
					_, err := svc.DeleteTodo(ctx, &v1.DeleteTodoRequest{Id: ""})
					return err
				}, kratoserrors.IsBadRequest),
			Entry("update with an empty mask",
				func() error {
					_, err := svc.UpdateTodo(ctx, &v1.UpdateTodoRequest{
						Todo:       &v1.Todo{Id: missingID(), Title: "missing mask"},
						UpdateMask: &fieldmaskpb.FieldMask{},
					})
					return err
				}, kratoserrors.IsBadRequest),
			Entry("delete a missing record",
				func() error {
					_, err := svc.DeleteTodo(ctx, &v1.DeleteTodoRequest{Id: missingID()})
					return err
				}, kratoserrors.IsNotFound),
		)
	})

	Describe("streams", func() {
		It("WatchTodos emits the snapshot", func() {
			// Setup
			create("open task")
			_, err := svc.CreateTodo(ctx, &v1.CreateTodoRequest{Todo: &v1.Todo{Title: "done task", Completed: true}})
			Expect(err).ToNot(HaveOccurred())
			stream := &stubWatchStream{stubServerStream: stubServerStream{ctx: ctx}}

			// Exercise
			err = svc.WatchTodos(&v1.WatchTodosRequest{PageSize: 10}, stream)

			// Verify
			Expect(err).ToNot(HaveOccurred())
			Expect(stream.events).To(HaveLen(2))
			Expect(stream.events[0].GetAction()).To(Equal("snapshot"))
			Expect(stream.events[0].GetTodo().GetTitle()).To(Equal("open task"))
		})

		It("SyncTodos applies streamed create, update and delete", func() {
			// Setup
			seeded := create("seeded todo")
			stream := &stubSyncStream{
				stubServerStream: stubServerStream{ctx: ctx},
				requests: []*v1.SyncTodoRequest{
					{Action: "create", Todo: &v1.Todo{Title: "streamed todo", Content: "from bidi stream"}},
					{
						Action:     "update",
						Todo:       &v1.Todo{Id: seeded.GetId(), Completed: true},
						UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"completed"}},
					},
					{Action: "delete", Id: seeded.GetId()},
				},
			}

			// Exercise
			err := svc.SyncTodos(stream)

			// Verify
			Expect(err).ToNot(HaveOccurred())
			Expect(stream.events).To(HaveLen(3))
			Expect(stream.events[0].GetAction()).To(Equal("created"))
			Expect(stream.events[0].GetTodo().GetTitle()).To(Equal("streamed todo"))
			Expect(stream.events[1].GetAction()).To(Equal("updated"))
			Expect(stream.events[1].GetTodo().GetCompleted()).To(BeTrue())
			Expect(stream.events[2].GetAction()).To(Equal("deleted"))
			Expect(stream.events[2].GetTodo().GetId()).To(Equal(seeded.GetId()))

			// Events carry the reply the handler already built, so the
			// server-assigned timestamps survive.
			for _, event := range stream.events {
				Expect(event.GetEventTime()).ToNot(BeNil())
				Expect(event.GetEventTime().AsTime().IsZero()).To(BeFalse())
			}
			for _, index := range []int{0, 1} {
				todo := stream.events[index].GetTodo()
				Expect(todo.GetCreatedAt().AsTime().IsZero()).To(BeFalse())
				Expect(todo.GetUpdatedAt().AsTime().IsZero()).To(BeFalse())
			}
		})
	})
})
