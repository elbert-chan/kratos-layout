package domain_test

import (
	"errors"

	"github.com/go-kratos/kratos-layout/internal/domain"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	kratoserrors "github.com/go-kratos/kratos/v3/errors"
)

var _ = Describe("ListOptions", func() {
	DescribeTable("ApplyListOptions",
		func(opts []domain.ListOption, wantLimit, wantOffset int) {
			// Exercise
			got := domain.ApplyListOptions(opts...)

			// Verify
			Expect(got.Limit).To(Equal(wantLimit))
			Expect(got.Offset).To(Equal(wantOffset))
		},
		Entry("applies the default limit and zero offset", nil, domain.DefaultListLimit, 0),
		Entry("keeps caller overrides",
			[]domain.ListOption{domain.ListLimit(5), domain.ListOffset(10)}, 5, 10),
	)
})

var _ = Describe("TodoStatus", func() {
	// The status values are persisted as-is, so a drift from the api enum would
	// silently corrupt stored rows. Pin the mapping here.
	DescribeTable("matches the api enum",
		func(status domain.TodoStatus, want int32) {
			// Verify
			Expect(int32(status)).To(Equal(want))
		},
		Entry("unspecified", domain.TodoStatusUnspecified, int32(0)),
		Entry("active", domain.TodoStatusActive, int32(1)),
		Entry("deleted", domain.TodoStatusDeleted, int32(2)),
	)
})

var _ = Describe("InvalidListArgument", func() {
	var (
		cause   error
		wrapped error
	)

	BeforeEach(func() {
		// Setup
		cause = errors.New(`undeclared reference to 'nope'`)
		wrapped = domain.InvalidListArgument(cause)
	})

	It("surfaces a parser failure as a bad request", func() {
		// Verify
		Expect(kratoserrors.IsBadRequest(wrapped)).To(BeTrue())
	})

	It("keeps the parser detail in the message", func() {
		// Verify
		Expect(wrapped.Error()).To(ContainSubstring(cause.Error()))
		Expect(wrapped.Error()).ToNot(Equal(domain.ErrTodoInvalidArgument.Error()))
	})

	It("preserves the cause", func() {
		// Verify
		Expect(errors.Is(wrapped, cause)).To(BeTrue())
	})
})
