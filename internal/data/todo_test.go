package data

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos-layout/internal/domain"

	"github.com/google/uuid"
)

func newRepo(t *testing.T) domain.TodoRepo {
	t.Helper()
	repo, err := newMemoryRepo()
	if err != nil {
		t.Fatalf("new repo: %v", err)
	}
	return repo
}

func newMemoryRepo() (domain.TodoRepo, error) {
	d, cleanup, err := NewData()
	if err != nil {
		return nil, err
	}
	defer cleanup()
	return NewTodoRepo(d), nil
}

func TestTodoRepoCRUD(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo := newRepo(t)

	created, err := repo.CreateTodo(ctx, &domain.Todo{Title: "write tests", Content: "with care"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == uuid.Nil {
		t.Fatal("create did not assign an id")
	}
	if created.Status != domain.TodoStatusActive {
		t.Fatalf("created status = %v, want active", created.Status)
	}
	if created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
		t.Fatal("create did not stamp audit times")
	}

	got, err := repo.FindByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if got.Title != "write tests" || got.Content != "with care" {
		t.Fatalf("find returned %+v", got)
	}

	got.Title = "rewrite tests"
	got.Completed = true
	updated, err := repo.UpdateTodo(ctx, got)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Title != "rewrite tests" || !updated.Completed {
		t.Fatalf("update returned %+v", updated)
	}
	if !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("update changed created_at: %v -> %v", created.CreatedAt, updated.CreatedAt)
	}
	if !updated.UpdatedAt.After(created.UpdatedAt) {
		t.Fatalf("update did not bump updated_at: %v -> %v", created.UpdatedAt, updated.UpdatedAt)
	}

	if err := repo.DeleteTodo(ctx, created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := repo.FindByID(ctx, created.ID); err != domain.ErrTodoNotFound {
		t.Fatalf("find after delete = %v, want ErrTodoNotFound", err)
	}
}

func TestTodoRepoLookupMissesReturnNotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo := newRepo(t)
	missing := uuid.Must(uuid.NewV7())

	if _, err := repo.FindByID(ctx, missing); err != domain.ErrTodoNotFound {
		t.Fatalf("find = %v, want ErrTodoNotFound", err)
	}
	if _, err := repo.UpdateTodo(ctx, &domain.Todo{ID: missing, Title: "ghost"}); err != domain.ErrTodoNotFound {
		t.Fatalf("update = %v, want ErrTodoNotFound", err)
	}
	if err := repo.DeleteTodo(ctx, missing); err != domain.ErrTodoNotFound {
		t.Fatalf("delete = %v, want ErrTodoNotFound", err)
	}
}

func TestTodoRepoDeleteRemovesRecord(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo := newRepo(t)

	created, err := repo.CreateTodo(ctx, &domain.Todo{Title: "delete me"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := repo.DeleteTodo(ctx, created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	// The sample store keeps no tombstones: the record is gone, not hidden.
	repoImpl := repo.(*todoRepo)
	repoImpl.mu.RLock()
	_, ok := repoImpl.todos[created.ID]
	repoImpl.mu.RUnlock()
	if ok {
		t.Fatal("record still present after delete")
	}
	if err := repo.DeleteTodo(ctx, created.ID); err != domain.ErrTodoNotFound {
		t.Fatalf("second delete = %v, want ErrTodoNotFound", err)
	}
}

func TestTodoRepoListPagination(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo := newRepo(t)

	created := make([]uuid.UUID, 0, 5)
	for i := 0; i < 5; i++ {
		todo, err := repo.CreateTodo(ctx, &domain.Todo{Title: "item"})
		if err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
		created = append(created, todo.ID)
	}

	page1, err := repo.ListTodos(ctx, domain.ListLimit(2))
	if err != nil {
		t.Fatalf("list page1: %v", err)
	}
	if len(page1) != 2 || page1[0].ID != created[0] || page1[1].ID != created[1] {
		t.Fatalf("page1 = %v", titlesOf(page1))
	}
	page2, err := repo.ListTodos(ctx, domain.ListLimit(2), domain.ListOffset(2))
	if err != nil {
		t.Fatalf("list page2: %v", err)
	}
	if len(page2) != 2 || page2[0].ID != created[2] || page2[1].ID != created[3] {
		t.Fatalf("page2 = %v", titlesOf(page2))
	}
	rest, err := repo.ListTodos(ctx, domain.ListLimit(2), domain.ListOffset(4))
	if err != nil {
		t.Fatalf("list rest: %v", err)
	}
	if len(rest) != 1 || rest[0].ID != created[4] {
		t.Fatalf("rest = %v", titlesOf(rest))
	}
	beyond, err := repo.ListTodos(ctx, domain.ListLimit(2), domain.ListOffset(99))
	if err != nil {
		t.Fatalf("list beyond: %v", err)
	}
	if len(beyond) != 0 {
		t.Fatalf("list beyond offset returned %d items", len(beyond))
	}

	if _, err := repo.ListTodos(ctx, domain.ListLimit(0)); err != domain.ErrTodoInvalidArgument {
		t.Fatalf("limit 0 = %v, want ErrTodoInvalidArgument", err)
	}
	if _, err := repo.ListTodos(ctx, domain.ListOffset(-1)); err != domain.ErrTodoInvalidArgument {
		t.Fatalf("negative offset = %v, want ErrTodoInvalidArgument", err)
	}
}

func TestTodoRepoListOrderIsStable(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo := newRepo(t)

	for i := 0; i < 20; i++ {
		if _, err := repo.CreateTodo(ctx, &domain.Todo{Title: "item"}); err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
	}
	first, err := repo.ListTodos(ctx, domain.ListLimit(20))
	if err != nil {
		t.Fatalf("first list: %v", err)
	}
	second, err := repo.ListTodos(ctx, domain.ListLimit(20))
	if err != nil {
		t.Fatalf("second list: %v", err)
	}
	for i := range first {
		if first[i].ID != second[i].ID {
			t.Fatalf("order changed between reads at %d: %v vs %v", i, first[i].ID, second[i].ID)
		}
	}
}

func TestTodoRepoReturnsCopies(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo := newRepo(t)

	created, err := repo.CreateTodo(ctx, &domain.Todo{Title: "original"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	created.Title = "mutated outside"
	got, err := repo.FindByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if got.Title != "original" {
		t.Fatalf("store leaked: title = %q", got.Title)
	}
}

func titlesOf(todos []*domain.Todo) []string {
	out := make([]string, 0, len(todos))
	for _, todo := range todos {
		out = append(out, todo.Title+"#"+todo.ID.String()[:8])
	}
	return out
}
