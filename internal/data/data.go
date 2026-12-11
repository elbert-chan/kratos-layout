// Package data implements the repository interface declared in internal/domain.
// The sample store is in-memory; wiring a real database client belongs here and
// nothing above this package needs to change.
package data

import (
	"github.com/go-kratos/kratos/v3/log"
	"github.com/google/wire"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewTodoRepo)

// Data holds the long-lived storage clients shared by repos. The in-memory
// sample keeps nothing here; a real store would open its client in NewData.
type Data struct{}

// NewData creates the shared storage clients and returns a cleanup function.
func NewData() (*Data, func(), error) {
	cleanup := func() {
		log.Info("closing the data resources")
	}
	return &Data{}, cleanup, nil
}
