package facade

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-kratos/kratos-layout/internal/domain"
)

// defaultWebhookPath is appended to the configured endpoint address.
const defaultWebhookPath = "/v1/todo-events"

// defaultTimeout bounds a webhook call when the config declares none.
const defaultTimeout = 3 * time.Second

// todoRelay publishes todo changes to an upstream HTTP webhook.
type todoRelay struct {
	client *http.Client
	addr   string
}

// PublishTodoChanged implements domain.TodoRelay.
func (r *todoRelay) PublishTodoChanged(ctx context.Context, event *domain.TodoEvent) error {
	if event == nil || event.Todo == nil {
		return fmt.Errorf("facade: publish nil todo event")
	}
	body, err := json.Marshal(newWebhookPayload(event))
	if err != nil {
		return fmt.Errorf("facade: marshal todo event: %w", err)
	}
	url := strings.TrimRight(r.addr, "/") + defaultWebhookPath
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("facade: build todo event request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("facade: post todo event: %w", err)
	}
	defer resp.Body.Close()
	// Drain so the connection can be reused.
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		return fmt.Errorf("facade: drain todo event response: %w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("facade: post todo event: unexpected status %d", resp.StatusCode)
	}
	return nil
}

// webhookPayload is the wire shape of a published todo event. It is a private
// type: the upstream contract is owned here, not by the domain object.
type webhookPayload struct {
	Action string      `json:"action"`
	Data   webhookTodo `json:"data"`
}

// webhookTodo is the upstream's view of a todo.
type webhookTodo struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Completed bool   `json:"completed"`
	Status    int32  `json:"status"`
}

func newWebhookPayload(event *domain.TodoEvent) webhookPayload {
	return webhookPayload{
		Action: string(event.Action),
		Data: webhookTodo{
			ID:        event.Todo.ID.String(),
			Title:     event.Todo.Title,
			Content:   event.Todo.Content,
			Completed: event.Todo.Completed,
			Status:    int32(event.Todo.Status),
		},
	}
}

func newHTTPClient(timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	return &http.Client{Timeout: timeout}
}

// compile-time check that the concrete relay satisfies the domain interface.
var _ domain.TodoRelay = (*todoRelay)(nil)
