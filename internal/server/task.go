package server

import "github.com/go-kratos/kratos-layout/pkg/transport/worker"

// TaskServer exposes a scheduler loop as a transport.Server.
type TaskServer struct {
	*worker.Server
}

// NewTaskServer wraps a scheduler loop for a kratos.App. Wrap this factory in a
// concrete Wire provider before adding it to server.ProviderSet.
func NewTaskServer(name string, run worker.Run) *TaskServer {
	return &TaskServer{Server: worker.New(name, run)}
}
