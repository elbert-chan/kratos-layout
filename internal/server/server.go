package server

import (
	"github.com/google/wire"
)

// ProviderSet is server providers.
// Add concrete background providers here (e.g. a task provider returning
// *TaskServer). NewTaskServer and worker.New are low-level factories; wrap them
// in a provider instead of adding the factories directly.
var ProviderSet = wire.NewSet(NewGRPCServer, NewHTTPServer)
