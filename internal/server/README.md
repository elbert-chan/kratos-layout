# Server

HTTP/gRPC server 及可选后台角色适配器的 provider，均在 `server` 包内。

## 职责

- 构造 `*grpc.Server` / `*http.Server`，装配 middleware，注册 `service` 层。
- `task.go` 提供 `TaskServer` / `NewTaskServer`，把调度循环包装为
  `transport.Server`（生命周期由 `pkg/transport/worker` 实现）。具体业务在
  `task.go` 写返回 `*TaskServer` 的 provider，加入 `server.ProviderSet`，像
  `NewGRPCServer`、`NewHTTPServer` 一样注入 `newApp`。
- 其他后台角色以后直接在 `internal/server` 新增适配器文件，用
  `pkg/transport/worker` 的 `worker.New` 接入。适配器只调用 `biz` usecase，
  不写业务规则，不直接访问存储，不启动裸 goroutine。
- 只做装配：没有 DTO ↔ DO 转换，也没有业务逻辑；不接触 PO 和存储。

## 依赖规则

- **可以** import `internal/service`、`internal/conf`、`api/...`；同包后台适配器
  还可以 import `internal/biz`、`internal/domain`。
- **禁止** import `internal/data`、`internal/facade`。
