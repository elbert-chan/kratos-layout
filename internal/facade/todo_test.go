package facade

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-kratos/kratos-layout/internal/conf"
	"github.com/go-kratos/kratos-layout/internal/domain"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/durationpb"
)

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// A webhook upstream receives the event as JSON on the documented path.
func TestTodoRelayPostsEvent(t *testing.T) {
	type received struct {
		path string
		body webhookPayload
	}
	got := make(chan received, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload webhookPayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode webhook body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		got <- received{path: r.URL.Path, body: payload}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	relay := NewTodoRelay(&conf.Endpoint{
		Webhook: &conf.Endpoint_Webhook{
			Addr:    srv.URL,
			Timeout: durationpb.New(time.Second),
		},
	}, newTestLogger())

	id := uuid.Must(uuid.NewV7())
	todo := &domain.Todo{ID: id, Title: "ship it", Content: "to upstream", Completed: true, Status: domain.TodoStatusActive}
	if err := relay.PublishTodoChanged(context.Background(), &domain.TodoEvent{Action: domain.TodoCreated, Todo: todo}); err != nil {
		t.Fatalf("PublishTodoChanged() error = %v", err)
	}

	select {
	case r := <-got:
		if r.path != defaultWebhookPath {
			t.Fatalf("webhook path = %q, want %q", r.path, defaultWebhookPath)
		}
		if r.body.Action != "created" {
			t.Fatalf("webhook action = %q, want created", r.body.Action)
		}
		if r.body.Data.ID != id.String() || r.body.Data.Title != "ship it" || !r.body.Data.Completed {
			t.Fatalf("webhook data = %+v, want the published todo", r.body.Data)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("webhook was never called")
	}
}

func TestTodoRelayMapsUpstreamFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	relay := NewTodoRelay(&conf.Endpoint{
		Webhook: &conf.Endpoint_Webhook{Addr: srv.URL},
	}, newTestLogger())

	err := relay.PublishTodoChanged(context.Background(), &domain.TodoEvent{
		Action: domain.TodoUpdated,
		Todo:   &domain.Todo{ID: uuid.Must(uuid.NewV7())},
	})
	if err == nil {
		t.Fatal("PublishTodoChanged() error = nil, want a status error")
	}
}

// An unconfigured endpoint must degrade to a no-op relay, never to startup
// failure or a panic on a request.
func TestNewTodoRelayWithoutEndpointIsNoop(t *testing.T) {
	relay := NewTodoRelay(&conf.Endpoint{}, newTestLogger())
	if err := relay.PublishTodoChanged(context.Background(), &domain.TodoEvent{
		Action: domain.TodoCreated,
		Todo:   &domain.Todo{ID: uuid.Must(uuid.NewV7())},
	}); err != nil {
		t.Fatalf("noop PublishTodoChanged() error = %v", err)
	}
}
