package facade_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/go-kratos/kratos-layout/internal/conf"
	"github.com/go-kratos/kratos-layout/internal/domain"
	"github.com/go-kratos/kratos-layout/internal/facade"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"google.golang.org/protobuf/types/known/durationpb"
)

// webhookBody mirrors the upstream wire shape, which is private to facade.
type webhookBody struct {
	Action string `json:"action"`
	Data   struct {
		ID        string `json:"id"`
		Title     string `json:"title"`
		Content   string `json:"content"`
		Completed bool   `json:"completed"`
		Status    int32  `json:"status"`
	} `json:"data"`
}

type webhookCall struct {
	path string
	body webhookBody
}

var _ = Describe("TodoRelay", func() {
	var logger *slog.Logger

	BeforeEach(func() {
		// Setup
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	})

	It("posts the event to the documented webhook path", func() {
		// Setup
		received := make(chan webhookCall, 1)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body webhookBody
			_ = json.NewDecoder(r.Body).Decode(&body)
			received <- webhookCall{path: r.URL.Path, body: body}
			w.WriteHeader(http.StatusAccepted)
		}))
		DeferCleanup(srv.Close)

		relay := facade.NewTodoRelay(&conf.Endpoint{
			Webhook: &conf.Endpoint_Webhook{Addr: srv.URL, Timeout: durationpb.New(time.Second)},
		}, logger)
		id := uuid.Must(uuid.NewV7())

		// Exercise
		err := relay.PublishTodoChanged(context.Background(), &domain.TodoEvent{
			Action: domain.TodoCreated,
			Todo:   &domain.Todo{ID: id, Title: "ship it", Content: "to upstream", Completed: true, Status: domain.TodoStatusActive},
		})

		// Verify
		Expect(err).ToNot(HaveOccurred())
		var call webhookCall
		Eventually(received, 5*time.Second).Should(Receive(&call))
		Expect(call.path).To(Equal("/v1/todo-events"))
		Expect(call.body.Action).To(Equal("created"))
		Expect(call.body.Data.ID).To(Equal(id.String()))
		Expect(call.body.Data.Title).To(Equal("ship it"))
		Expect(call.body.Data.Completed).To(BeTrue())
		Expect(call.body.Data.Status).To(Equal(int32(domain.TodoStatusActive)))
	})

	It("maps an upstream failure to an error", func() {
		// Setup
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		DeferCleanup(srv.Close)
		relay := facade.NewTodoRelay(&conf.Endpoint{
			Webhook: &conf.Endpoint_Webhook{Addr: srv.URL},
		}, logger)

		// Exercise
		err := relay.PublishTodoChanged(context.Background(), &domain.TodoEvent{
			Action: domain.TodoUpdated,
			Todo:   &domain.Todo{ID: uuid.Must(uuid.NewV7())},
		})

		// Verify
		Expect(err).To(HaveOccurred())
	})

	It("degrades to a no-op relay when no endpoint is configured", func() {
		// Setup
		relay := facade.NewTodoRelay(&conf.Endpoint{}, logger)

		// Exercise
		err := relay.PublishTodoChanged(context.Background(), &domain.TodoEvent{
			Action: domain.TodoCreated,
			Todo:   &domain.Todo{ID: uuid.Must(uuid.NewV7())},
		})

		// Verify
		Expect(err).ToNot(HaveOccurred())
	})
})
