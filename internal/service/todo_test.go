package service

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"

	v1 "github.com/go-kratos/kratos-layout/api/todo/v1"
	"github.com/go-kratos/kratos-layout/internal/biz"
	"github.com/go-kratos/kratos-layout/internal/domain"

	kratoserrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/google/uuid"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

func newTestTodoService() *TodoService {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	uc := biz.NewTodoUsecase(newFakeTodoRepo(), fakeTodoRelay{}, logger)
	return NewTodoService(uc)
}

// fakeTodoRelay is a domain.TodoRelay that drops every event: the service layer
// is tested without an upstream.
type fakeTodoRelay struct{}

func (fakeTodoRelay) PublishTodoChanged(context.Context, *domain.TodoEvent) error { return nil }

// fakeTodoRepo is an in-memory domain.TodoRepo used to test the service layer in
// isolation from the storage boundary. It preserves insertion order so list
// pagination is deterministic.
type fakeTodoRepo struct {
	order []uuid.UUID
	todos map[uuid.UUID]*domain.Todo
}

func newFakeTodoRepo() domain.TodoRepo {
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

	todos := make([]*domain.Todo, 0, len(r.todos))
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

func (r *fakeTodoRepo) UpdateTodo(_ context.Context, todo *domain.Todo) (*domain.Todo, error) {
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

func (r *fakeTodoRepo) DeleteTodo(_ context.Context, id uuid.UUID) error {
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

func TestTodoServiceCRUD(t *testing.T) {
	ctx := context.Background()
	svc := newTestTodoService()

	created, err := svc.CreateTodo(ctx, &v1.CreateTodoRequest{
		Todo: &v1.Todo{
			Title:     "write tests",
			Content:   "cover todo CRUD",
			Completed: false,
		},
	})
	if err != nil {
		t.Fatalf("CreateTodo() error = %v", err)
	}
	if _, err = uuid.Parse(created.GetId()); err != nil {
		t.Fatalf("CreateTodo() id = %q, want a UUID", created.GetId())
	}
	if created.GetCreatedAt() == nil || created.GetUpdatedAt() == nil {
		t.Fatal("CreateTodo() did not set timestamps")
	}
	if created.GetStatus() != v1.TodoStatus_TODO_STATUS_ACTIVE {
		t.Fatalf("CreateTodo() status = %v, want active", created.GetStatus())
	}

	got, err := svc.GetTodo(ctx, &v1.GetTodoRequest{Id: created.GetId()})
	if err != nil {
		t.Fatalf("GetTodo() error = %v", err)
	}
	if got.GetTitle() != "write tests" || got.GetContent() != "cover todo CRUD" {
		t.Fatalf("GetTodo() = %+v, want created todo", got)
	}

	updated, err := svc.UpdateTodo(ctx, &v1.UpdateTodoRequest{
		Todo: &v1.Todo{
			Id:        created.GetId(),
			Title:     "write service tests",
			Completed: true,
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title", "completed"}},
	})
	if err != nil {
		t.Fatalf("UpdateTodo() error = %v", err)
	}
	if updated.GetTitle() != "write service tests" || !updated.GetCompleted() {
		t.Fatalf("UpdateTodo() = %+v, want updated title and completed", updated)
	}
	if updated.GetContent() != "cover todo CRUD" {
		t.Fatalf("UpdateTodo() content = %q, want original content", updated.GetContent())
	}
	// status is read-only: an update cannot move it, only DeleteTodo can.
	if updated.GetStatus() != v1.TodoStatus_TODO_STATUS_ACTIVE {
		t.Fatalf("UpdateTodo() status = %v, want active", updated.GetStatus())
	}

	if _, err := svc.DeleteTodo(ctx, &v1.DeleteTodoRequest{Id: created.GetId()}); err != nil {
		t.Fatalf("DeleteTodo() error = %v", err)
	}
	if _, err := svc.GetTodo(ctx, &v1.GetTodoRequest{Id: created.GetId()}); !kratoserrors.IsNotFound(err) {
		t.Fatalf("GetTodo() after delete error = %v, want not found", err)
	}
}

func TestTodoServiceListTodosPagination(t *testing.T) {
	ctx := context.Background()
	svc := newTestTodoService()

	for _, title := range []string{"first", "second", "third"} {
		if _, err := svc.CreateTodo(ctx, &v1.CreateTodoRequest{Todo: &v1.Todo{Title: title}}); err != nil {
			t.Fatalf("CreateTodo(%q) error = %v", title, err)
		}
	}

	firstPage, err := svc.ListTodos(ctx, &v1.ListTodosRequest{PageSize: 2})
	if err != nil {
		t.Fatalf("ListTodos(first page) error = %v", err)
	}
	if len(firstPage.GetTodos()) != 2 {
		t.Fatalf("ListTodos(first page) len = %d, want 2", len(firstPage.GetTodos()))
	}
	if firstPage.GetNextPageToken() == "" {
		t.Fatal("ListTodos(first page) next_page_token is empty")
	}

	secondPage, err := svc.ListTodos(ctx, &v1.ListTodosRequest{
		PageSize:  2,
		PageToken: firstPage.GetNextPageToken(),
	})
	if err != nil {
		t.Fatalf("ListTodos(second page) error = %v", err)
	}
	if len(secondPage.GetTodos()) != 1 {
		t.Fatalf("ListTodos(second page) len = %d, want 1", len(secondPage.GetTodos()))
	}
	if secondPage.GetNextPageToken() != "" {
		t.Fatalf("ListTodos(second page) next_page_token = %q, want empty", secondPage.GetNextPageToken())
	}
	if secondPage.GetTodos()[0].GetTitle() != "third" {
		t.Fatalf("ListTodos(second page) title = %q, want third", secondPage.GetTodos()[0].GetTitle())
	}
}

// A client that omits page_size sends 0. The default must apply to the returned
// page *and* to the next page token, otherwise the token never advances and the
// caller replays the first page forever.
func TestTodoServiceListTodosDefaultPageSizeAdvances(t *testing.T) {
	ctx := context.Background()
	svc := newTestTodoService()

	const total = 25
	for i := range total {
		if _, err := svc.CreateTodo(ctx, &v1.CreateTodoRequest{Todo: &v1.Todo{Title: fmt.Sprintf("t%02d", i)}}); err != nil {
			t.Fatalf("CreateTodo() error = %v", err)
		}
	}

	first, err := svc.ListTodos(ctx, &v1.ListTodosRequest{})
	if err != nil {
		t.Fatalf("ListTodos() error = %v", err)
	}
	if got := len(first.GetTodos()); got != domain.DefaultListLimit {
		t.Fatalf("ListTodos() len = %d, want the default %d", got, domain.DefaultListLimit)
	}
	if first.GetNextPageToken() == "" {
		t.Fatal("ListTodos() next_page_token is empty on a full page")
	}

	second, err := svc.ListTodos(ctx, &v1.ListTodosRequest{PageToken: first.GetNextPageToken()})
	if err != nil {
		t.Fatalf("ListTodos(second page) error = %v", err)
	}
	if got := len(second.GetTodos()); got != total-domain.DefaultListLimit {
		t.Fatalf("ListTodos(second page) len = %d, want %d", got, total-domain.DefaultListLimit)
	}
	if second.GetNextPageToken() != "" {
		t.Fatalf("ListTodos(second page) next_page_token = %q, want empty", second.GetNextPageToken())
	}
	// The second page must not repeat the first page.
	if second.GetTodos()[0].GetId() == first.GetTodos()[0].GetId() {
		t.Fatal("ListTodos(second page) repeated the first page: the token did not advance")
	}
}

func TestTodoServiceListTodosFilterAndOrderByValidation(t *testing.T) {
	ctx := context.Background()
	svc := newTestTodoService()

	for _, todo := range []*v1.Todo{
		{Title: "write docs", Content: "public docs", Completed: true},
		{Title: "fix bug", Content: "private bug", Completed: false},
		{Title: "fix api", Content: "public api", Completed: true},
	} {
		if _, err := svc.CreateTodo(ctx, &v1.CreateTodoRequest{Todo: todo}); err != nil {
			t.Fatalf("CreateTodo(%q) error = %v", todo.GetTitle(), err)
		}
	}

	// The fake repo ignores filter and order_by; this asserts the service
	// accepts and forwards them. See internal/data for the SQL translation.
	reply, err := svc.ListTodos(ctx, &v1.ListTodosRequest{
		PageSize: 10,
		Filter:   `title:"fix" AND completed`,
		OrderBy:  "title desc",
	})
	if err != nil {
		t.Fatalf("ListTodos(filter/order) error = %v", err)
	}
	if len(reply.GetTodos()) != 3 {
		t.Fatalf("ListTodos(filter/order) len = %d, want 3", len(reply.GetTodos()))
	}
	if reply.GetTodos()[0].GetTitle() != "write docs" {
		t.Fatalf("ListTodos(filter/order) first title = %q, want insertion order", reply.GetTodos()[0].GetTitle())
	}
}

func TestTodoServiceValidation(t *testing.T) {
	ctx := context.Background()
	svc := newTestTodoService()
	missingID := uuid.Must(uuid.NewV7()).String()

	if _, err := svc.CreateTodo(ctx, &v1.CreateTodoRequest{Todo: &v1.Todo{Title: " "}}); !kratoserrors.IsBadRequest(err) {
		t.Fatalf("CreateTodo(empty title) error = %v, want bad request", err)
	}
	if _, err := svc.GetTodo(ctx, &v1.GetTodoRequest{Id: "not-a-uuid"}); !kratoserrors.IsBadRequest(err) {
		t.Fatalf("GetTodo(malformed id) error = %v, want bad request", err)
	}
	if _, err := svc.DeleteTodo(ctx, &v1.DeleteTodoRequest{Id: ""}); !kratoserrors.IsBadRequest(err) {
		t.Fatalf("DeleteTodo(empty id) error = %v, want bad request", err)
	}
	if _, err := svc.UpdateTodo(ctx, &v1.UpdateTodoRequest{
		Todo:       &v1.Todo{Id: missingID, Title: "missing mask"},
		UpdateMask: &fieldmaskpb.FieldMask{},
	}); !kratoserrors.IsBadRequest(err) {
		t.Fatalf("UpdateTodo(empty mask) error = %v, want bad request", err)
	}
	// Malformed AIP list parameters are client errors, not internal failures:
	// they must surface as 400 so callers can fix the request.
	for name, req := range map[string]*v1.ListTodosRequest{
		"bad token":          {PageToken: "bad-token"},
		"unsupported filter": {Filter: `unknown:"value"`},
		"unsupported sort":   {OrderBy: "content"},
		"malformed filter":   {Filter: "completed =="},
	} {
		if _, err := svc.ListTodos(ctx, req); !kratoserrors.IsBadRequest(err) {
			t.Errorf("ListTodos(%s) error = %v, want bad request", name, err)
		}
	}
	if _, err := svc.DeleteTodo(ctx, &v1.DeleteTodoRequest{Id: missingID}); !kratoserrors.IsNotFound(err) {
		t.Fatalf("DeleteTodo(missing id) error = %v, want not found", err)
	}
}

func TestTodoServiceWatchTodos(t *testing.T) {
	ctx := context.Background()
	svc := newTestTodoService()

	for _, todo := range []*v1.Todo{
		{Title: "open task", Completed: false},
		{Title: "done task", Completed: true},
	} {
		if _, err := svc.CreateTodo(ctx, &v1.CreateTodoRequest{Todo: todo}); err != nil {
			t.Fatalf("CreateTodo(%q) error = %v", todo.GetTitle(), err)
		}
	}

	stream := &watchTodosStream{fakeServerStream: fakeServerStream{ctx: ctx}}
	if err := svc.WatchTodos(&v1.WatchTodosRequest{
		PageSize: 10,
	}, stream); err != nil {
		t.Fatalf("WatchTodos() error = %v", err)
	}
	if len(stream.events) != 2 {
		t.Fatalf("WatchTodos() events len = %d, want 2", len(stream.events))
	}
	if stream.events[0].GetAction() != "snapshot" || stream.events[0].GetTodo().GetTitle() != "open task" {
		t.Fatalf("WatchTodos() event = %+v, want open snapshot", stream.events[0])
	}
}

func TestTodoServiceSyncTodos(t *testing.T) {
	ctx := context.Background()
	svc := newTestTodoService()

	// Seed a record so the update and delete actions have a real target.
	seeded, err := svc.CreateTodo(ctx, &v1.CreateTodoRequest{Todo: &v1.Todo{Title: "seeded todo"}})
	if err != nil {
		t.Fatalf("CreateTodo() error = %v", err)
	}

	stream := &syncTodosStream{
		fakeServerStream: fakeServerStream{ctx: ctx},
		requests: []*v1.SyncTodoRequest{
			{
				Action: "create",
				Todo:   &v1.Todo{Title: "streamed todo", Content: "from bidi stream"},
			},
			{
				Action: "update",
				Todo:   &v1.Todo{Id: seeded.GetId(), Completed: true},
				UpdateMask: &fieldmaskpb.FieldMask{
					Paths: []string{"completed"},
				},
			},
			{
				Action: "delete",
				Id:     seeded.GetId(),
			},
		},
	}

	if err := svc.SyncTodos(stream); err != nil {
		t.Fatalf("SyncTodos() error = %v", err)
	}
	if got := len(stream.events); got != 3 {
		t.Fatalf("SyncTodos() events len = %d, want 3", got)
	}
	if stream.events[0].GetAction() != "created" || stream.events[0].GetTodo().GetTitle() != "streamed todo" {
		t.Fatalf("SyncTodos() create event = %+v, want created todo", stream.events[0])
	}
	if stream.events[1].GetAction() != "updated" || !stream.events[1].GetTodo().GetCompleted() {
		t.Fatalf("SyncTodos() update event = %+v, want completed update", stream.events[1])
	}
	if stream.events[2].GetAction() != "deleted" || stream.events[2].GetTodo().GetId() != seeded.GetId() {
		t.Fatalf("SyncTodos() delete event = %+v, want deleted seeded id", stream.events[2])
	}

	// Events carry the reply the handler already built, so the server-assigned
	// timestamps survive. Round-tripping through a DO would zero them.
	for _, i := range []int{0, 1} {
		todo := stream.events[i].GetTodo()
		if todo.GetCreatedAt() == nil || todo.GetCreatedAt().AsTime().IsZero() {
			t.Errorf("event %d created_at = %v, want the server timestamp", i, todo.GetCreatedAt())
		}
		if todo.GetUpdatedAt() == nil || todo.GetUpdatedAt().AsTime().IsZero() {
			t.Errorf("event %d updated_at = %v, want the server timestamp", i, todo.GetUpdatedAt())
		}
	}
	for i, event := range stream.events {
		if event.GetEventTime() == nil || event.GetEventTime().AsTime().IsZero() {
			t.Errorf("event %d event_time = %v, want a timestamp", i, event.GetEventTime())
		}
	}
}

type fakeServerStream struct {
	ctx context.Context
}

func (s fakeServerStream) SetHeader(metadata.MD) error  { return nil }
func (s fakeServerStream) SendHeader(metadata.MD) error { return nil }
func (s fakeServerStream) SetTrailer(metadata.MD)       {}
func (s fakeServerStream) Context() context.Context     { return s.ctx }
func (s fakeServerStream) SendMsg(any) error            { return nil }
func (s fakeServerStream) RecvMsg(any) error            { return nil }

type watchTodosStream struct {
	fakeServerStream
	events []*v1.TodoEvent
}

func (s *watchTodosStream) Send(event *v1.TodoEvent) error {
	s.events = append(s.events, event)
	return nil
}

type syncTodosStream struct {
	fakeServerStream
	requests []*v1.SyncTodoRequest
	events   []*v1.TodoEvent
}

func (s *syncTodosStream) Recv() (*v1.SyncTodoRequest, error) {
	if len(s.requests) == 0 {
		return nil, io.EOF
	}
	req := s.requests[0]
	s.requests = s.requests[1:]
	return req, nil
}

func (s *syncTodosStream) Send(event *v1.TodoEvent) error {
	s.events = append(s.events, event)
	return nil
}
