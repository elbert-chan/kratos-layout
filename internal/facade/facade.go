// Package facade implements the relay interfaces declared in
// internal/domain: the calls this service makes to third-party systems.
package facade

import (
	"context"
	"log/slog"

	"github.com/go-kratos/kratos-layout/internal/conf"
	"github.com/go-kratos/kratos-layout/internal/domain"

	"github.com/google/wire"
)

// ProviderSet is facade providers.
var ProviderSet = wire.NewSet(NewTodoRelay)

// NewTodoRelay returns the relay that publishes todo changes upstream.
//
// An empty endpoint address is a supported configuration, not an error: local
// development and the test suite have no upstream to talk to, so they get a
// relay that accepts every event and drops it.
func NewTodoRelay(c *conf.Endpoint, logger *slog.Logger) domain.TodoRelay {
	wc := c.GetWebhook()
	addr := wc.GetAddr()
	if addr == "" {
		logger.Warn("endpoint.webhook.addr is empty, todo events are dropped")
		return noopTodoRelay{}
	}
	return &todoRelay{
		client: newHTTPClient(wc.GetTimeout().AsDuration()),
		addr:   addr,
	}
}

// noopTodoRelay accepts and drops every event. It exists so an unconfigured
// upstream degrades the feature instead of breaking startup.
type noopTodoRelay struct{}

// PublishTodoChanged implements domain.TodoRelay.
func (noopTodoRelay) PublishTodoChanged(context.Context, *domain.TodoEvent) error {
	return nil
}
