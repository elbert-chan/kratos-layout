package domain

import (
	"errors"
	"testing"

	kratoserrors "github.com/go-kratos/kratos/v3/errors"
)

func TestApplyListOptionsDefaults(t *testing.T) {
	got := ApplyListOptions()
	if got.Limit != DefaultListLimit {
		t.Fatalf("ApplyListOptions() limit = %d, want %d", got.Limit, DefaultListLimit)
	}
	if got.Offset != 0 {
		t.Fatalf("ApplyListOptions() offset = %d, want 0", got.Offset)
	}
}

func TestApplyListOptionsOverrides(t *testing.T) {
	got := ApplyListOptions(ListLimit(5), ListOffset(10))
	if got.Limit != 5 {
		t.Fatalf("ApplyListOptions() limit = %d, want 5", got.Limit)
	}
	if got.Offset != 10 {
		t.Fatalf("ApplyListOptions() offset = %d, want 10", got.Offset)
	}
}

func TestTodoStatusMatchesAPIEnum(t *testing.T) {
	// The status values are persisted as-is, so a drift from the api enum would
	// silently corrupt stored rows. Pin the mapping here.
	if int32(TodoStatusUnspecified) != 0 || int32(TodoStatusActive) != 1 || int32(TodoStatusDeleted) != 2 {
		t.Fatalf("TodoStatus values drifted from the api enum")
	}
}

func TestInvalidListArgumentIsBadRequest(t *testing.T) {
	cause := errors.New(`undeclared reference to 'nope'`)
	err := InvalidListArgument(cause)

	if !kratoserrors.IsBadRequest(err) {
		t.Fatalf("InvalidListArgument() = %v, want a bad request", err)
	}
	// The parser detail must survive so clients can tell what was wrong.
	if got := err.Error(); got == "" || got == domainReason() {
		t.Fatalf("InvalidListArgument() message = %q, want the parser detail", got)
	}
	if !errors.Is(err, cause) {
		t.Fatal("InvalidListArgument() lost the cause")
	}
	// The shared typed error must not be mutated by wrapping.
	if ErrTodoInvalidArgument.Error() == err.Error() {
		t.Fatal("InvalidListArgument() mutated the shared typed error")
	}
}

func domainReason() string { return ErrTodoInvalidArgument.Error() }
