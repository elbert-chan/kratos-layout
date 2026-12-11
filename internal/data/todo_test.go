package data_test

import (
	"context"

	"github.com/go-kratos/kratos-layout/internal/data"
	"github.com/go-kratos/kratos-layout/internal/domain"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("todoRepo", func() {
	var (
		ctx  context.Context
		repo domain.TodoRepo
	)

	BeforeEach(func() {
		// Setup
		ctx = context.Background()
		d, cleanup, err := data.NewData()
		Expect(err).ToNot(HaveOccurred())
		DeferCleanup(cleanup)
		repo = data.NewTodoRepo(d)
	})

	// seed stores n todos and returns their ids in creation order.
	seed := func(n int) []uuid.UUID {
		ids := make([]uuid.UUID, 0, n)
		for range n {
			todo, err := repo.CreateTodo(ctx, &domain.Todo{Title: "item"})
			Expect(err).ToNot(HaveOccurred())
			ids = append(ids, todo.ID)
		}
		return ids
	}

	Describe("CRUD", func() {
		It("creates with an id, active status and audit times", func() {
			// Exercise
			created, err := repo.CreateTodo(ctx, &domain.Todo{Title: "write tests", Content: "with care"})

			// Verify
			Expect(err).ToNot(HaveOccurred())
			Expect(created.ID).ToNot(Equal(uuid.Nil))
			Expect(created.Status).To(Equal(domain.TodoStatusActive))
			Expect(created.CreatedAt.IsZero()).To(BeFalse())
			Expect(created.UpdatedAt.IsZero()).To(BeFalse())
		})

		It("reads back what was written", func() {
			// Setup
			created, err := repo.CreateTodo(ctx, &domain.Todo{Title: "write tests", Content: "with care"})
			Expect(err).ToNot(HaveOccurred())

			// Exercise
			got, err := repo.FindByID(ctx, created.ID)

			// Verify
			Expect(err).ToNot(HaveOccurred())
			Expect(got.Title).To(Equal("write tests"))
			Expect(got.Content).To(Equal("with care"))
		})

		It("updates fields and bumps updated_at, keeping created_at", func() {
			// Setup
			created, err := repo.CreateTodo(ctx, &domain.Todo{Title: "write tests"})
			Expect(err).ToNot(HaveOccurred())
			created.Title = "rewrite tests"
			created.Completed = true

			// Exercise
			updated, err := repo.UpdateTodo(ctx, created)

			// Verify
			Expect(err).ToNot(HaveOccurred())
			Expect(updated.Title).To(Equal("rewrite tests"))
			Expect(updated.Completed).To(BeTrue())
			Expect(updated.CreatedAt).To(Equal(created.CreatedAt))
			Expect(updated.UpdatedAt).To(BeTemporally(">=", created.UpdatedAt))
		})

		It("removes the record on delete", func() {
			// Setup
			created, err := repo.CreateTodo(ctx, &domain.Todo{Title: "delete me"})
			Expect(err).ToNot(HaveOccurred())

			// Exercise
			Expect(repo.DeleteTodo(ctx, created.ID)).To(Succeed())

			// Verify
			_, err = repo.FindByID(ctx, created.ID)
			Expect(err).To(MatchError(domain.ErrTodoNotFound))
		})

		It("returns copies, never pointers into the store", func() {
			// Setup
			created, err := repo.CreateTodo(ctx, &domain.Todo{Title: "original"})
			Expect(err).ToNot(HaveOccurred())
			created.Title = "mutated outside"

			// Exercise
			got, err := repo.FindByID(ctx, created.ID)

			// Verify
			Expect(err).ToNot(HaveOccurred())
			Expect(got.Title).To(Equal("original"))
		})
	})

	Describe("missing records", func() {
		var missing uuid.UUID

		BeforeEach(func() {
			// Setup
			missing = uuid.Must(uuid.NewV7())
		})

		DescribeTable("return ErrTodoNotFound",
			func(op func(id uuid.UUID) error) {
				// Exercise
				err := op(missing)

				// Verify
				Expect(err).To(MatchError(domain.ErrTodoNotFound))
			},
			Entry("find", func(id uuid.UUID) error {
				_, err := repo.FindByID(context.Background(), id)
				return err
			}),
			Entry("update", func(id uuid.UUID) error {
				_, err := repo.UpdateTodo(context.Background(), &domain.Todo{ID: id, Title: "ghost"})
				return err
			}),
			Entry("delete", func(id uuid.UUID) error {
				return repo.DeleteTodo(context.Background(), id)
			}),
		)
	})

	Describe("ListTodos pagination", func() {
		var ids []uuid.UUID

		BeforeEach(func() {
			// Setup
			ids = seed(5)
		})

		DescribeTable("returns the expected slice",
			func(limit, offset int, wantIndexes []int) {
				// Exercise
				got, err := repo.ListTodos(ctx, domain.ListLimit(limit), domain.ListOffset(offset))

				// Verify
				Expect(err).ToNot(HaveOccurred())
				Expect(ids2(got)).To(Equal(pick(ids, wantIndexes)))
			},
			Entry("first page", 2, 0, []int{0, 1}),
			Entry("second page", 2, 2, []int{2, 3}),
			Entry("tail page", 2, 4, []int{4}),
			Entry("offset beyond the end", 2, 99, []int{}),
		)

		DescribeTable("rejects malformed windows",
			func(opts ...domain.ListOption) {
				// Exercise
				_, err := repo.ListTodos(ctx, opts...)

				// Verify
				Expect(err).To(MatchError(domain.ErrTodoInvalidArgument))
			},
			Entry("zero limit", domain.ListLimit(0)),
			Entry("negative offset", domain.ListOffset(-1)),
		)

		It("keeps the order stable between reads", func() {
			// Setup
			first, err := repo.ListTodos(ctx, domain.ListLimit(20))
			Expect(err).ToNot(HaveOccurred())

			// Exercise
			second, err := repo.ListTodos(ctx, domain.ListLimit(20))

			// Verify
			Expect(err).ToNot(HaveOccurred())
			Expect(ids2(second)).To(Equal(ids2(first)))
		})
	})
})

// pick returns the ids at the given indexes, so table entries stay static.
func pick(ids []uuid.UUID, indexes []int) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(indexes))
	for _, i := range indexes {
		out = append(out, ids[i])
	}
	return out
}

// ids2 extracts the ids of the returned todos so specs can compare slices.
func ids2(todos []*domain.Todo) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(todos))
	for _, todo := range todos {
		ids = append(ids, todo.ID)
	}
	return ids
}
