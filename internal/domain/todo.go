// Package domain is the shared vocabulary of the todo domain: the domain
// object, the outbound interfaces the domain depends on, the typed errors, and
// the query options. It sits at the bottom of the internal dependency graph.
//
// It exists so that `biz` can be split into sub-packages without the
// repository interfaces and domain objects dragging them into an import cycle.
// `data` and `facade` implement the interfaces declared here, `biz` composes
// them into usecases, and `service` translates between them and the wire format.
//
// Nothing in this package may import `internal/biz`, `internal/data`,
// `internal/facade`, `internal/service`, or `internal/server`.
package domain

import (
	"context"
	"time"

	v1 "github.com/go-kratos/kratos-layout/api/todo/v1"

	"github.com/go-kratos/kratos/v3/errors"
	"github.com/google/uuid"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
)

var (
	// ErrTodoNotFound is returned when a todo does not exist.
	ErrTodoNotFound = errors.NotFound(v1.ErrorReason_TODO_NOT_FOUND.String(), "todo not found")
	// ErrTodoInvalidArgument is returned when a todo request is invalid.
	ErrTodoInvalidArgument = errors.BadRequest(v1.ErrorReason_TODO_INVALID_ARGUMENT.String(), "invalid todo argument")
)

// InvalidListArgument converts an AIP parse failure (filter, order_by, or
// page_token) into a bad-request error. The reason stays TODO_INVALID_ARGUMENT
// so clients have one reason to match on, and the parser's detail rides along in
// the message. A fresh error is built per call: the package-level typed errors
// are shared and must stay immutable.
func InvalidListArgument(err error) error {
	return errors.BadRequest(v1.ErrorReason_TODO_INVALID_ARGUMENT.String(), err.Error()).WithCause(err)
}

// TodoStatus is the lifecycle state of a todo. Values match the api enum so
// the two can be mapped without a lookup table.
type TodoStatus int32

const (
	// TodoStatusUnspecified is the zero value; it is never persisted.
	TodoStatusUnspecified TodoStatus = 0
	// TodoStatusActive marks a live todo.
	TodoStatusActive TodoStatus = 1
	// TodoStatusDeleted marks a deleted todo. It only appears in delete events;
	// reads never return it.
	TodoStatusDeleted TodoStatus = 2
)

// Todo is the domain object. It carries no proto types and no storage tags, so
// both the wire format and the storage shape can change without touching it.
type Todo struct {
	ID        uuid.UUID
	Title     string
	Content   string
	Completed bool
	Status    TodoStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TodoRepo is the persistence interface the domain needs. It is declared here
// and implemented in internal/data: that inversion is what keeps the storage
// client out of the domain.
type TodoRepo interface {
	FindByID(context.Context, uuid.UUID) (*Todo, error)
	ListTodos(context.Context, ...ListOption) ([]*Todo, error)
	CreateTodo(context.Context, *Todo) (*Todo, error)
	UpdateTodo(context.Context, *Todo) (*Todo, error)
	DeleteTodo(context.Context, uuid.UUID) error
}

// TodoChangeAction is the change a TodoEvent describes.
type TodoChangeAction string

const (
	// TodoCreated means the todo was created.
	TodoCreated TodoChangeAction = "created"
	// TodoUpdated means the todo was updated.
	TodoUpdated TodoChangeAction = "updated"
	// TodoDeleted means the todo was deleted.
	TodoDeleted TodoChangeAction = "deleted"
)

// TodoEvent describes a committed change to a todo. It is the payload the
// domain hands to the outside world, independent of who carries it.
type TodoEvent struct {
	Action TodoChangeAction
	Todo   *Todo
}

// TodoRelay is the outbound-service interface the domain needs: notifying
// another system when a todo changes. It is declared here and implemented in
// internal/facade, the mirror image of TodoRepo.
type TodoRelay interface {
	PublishTodoChanged(context.Context, *TodoEvent) error
}

// ListOption configures todo list queries.
type ListOption func(*ListOptions)

// ListOptions are todo list query options. Filter and OrderBy are AIP values,
// not storage primitives, so the domain never names a database construct.
type ListOptions struct {
	Filter  filtering.Filter
	OrderBy ordering.OrderBy
	Offset  int
	Limit   int
}

// ListFilter sets a standard AIP filter.
func ListFilter(filter filtering.Filter) ListOption {
	return func(o *ListOptions) {
		o.Filter = filter
	}
}

// ListOrderBy sets a standard AIP order_by value.
func ListOrderBy(orderBy ordering.OrderBy) ListOption {
	return func(o *ListOptions) {
		o.OrderBy = orderBy
	}
}

// ListOffset sets an offset.
func ListOffset(offset int) ListOption {
	return func(o *ListOptions) {
		o.Offset = offset
	}
}

// ListLimit sets a limit.
func ListLimit(limit int) ListOption {
	return func(o *ListOptions) {
		o.Limit = limit
	}
}

// ApplyListOptions folds the functional options into a plain struct. Every
// implementation of TodoRepo starts with this so option defaults stay in one
// place, and a zero-value options struct cannot reach the storage layer.
func ApplyListOptions(opts ...ListOption) ListOptions {
	options := ListOptions{Limit: DefaultListLimit}
	for _, opt := range opts {
		opt(&options)
	}
	return options
}

// DefaultListLimit is the page size used when the caller does not set one.
const DefaultListLimit = 20
