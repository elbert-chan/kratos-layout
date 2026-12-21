# 应用类型与组合

Kratos 的 [Go 工程化 - Project Layout 最佳实践](https://go-kratos.dev/zh-cn/blog/kratos/go-project-layout/)
把 app 分为五类：

| 类型 | 职责 |
|---|---|
| interface | 面向用户的 BFF，接受外部请求 |
| service | 内部微服务，接受其他服务或网关请求 |
| admin | 面向运营，数据权限更高 |
| job | 流式任务，上游通常是 message broker |
| task | 定时任务，类似 cronjob |

这些类型描述职责、访问边界和部署方式，不是 Go 包、协议或进程限制。
`internal/service` 只是 DTO ↔ DO 适配器层，与应用类型 `service` 只是同名。

## 拆分与组合

新项目默认按角色拆分：同一业务域共享 `internal/...`，每个角色一个 `cmd/<app>` 和
Deployment。

历史项目部署结构已固定时，可以保留一个 `cmd` / 一个 `kratos.App`，把所有角色的
server 交给 `kratos.Server`：

- 组合不是第六种类型；模板不增加 `type: combined` 或 `roles` 开关，有哪些角色由
  `newApp` 注册的 server 决定。
- 组合应用共享副本数、HPA、资源、故障域、发布、ServiceAccount 和终止宽限期。多副本
  task 需要 leader election；job 依赖 consumer group（并行度通常不超过 partition
  数）。任一 server 出错会停止其余 server。
- 伸缩、SLO、安全等级或发布节奏不同的角色应优先拆出，通常是 job、task、admin。

## 接入角色

- interface / service / admin：使用 `internal/server` 的 HTTP/gRPC server。admin
  使用独立的 server 类型、listener、鉴权和网络边界，不与公开 listener 混用。
- task：`internal/server/task.go` 提供 `TaskServer` / `NewTaskServer`。
- job 等其它后台角色：在 `internal/server` 下新增适配器文件，循环调用 `biz`，用
  `pkg/transport/worker` 包装。后台适配器不写业务规则、不直接访问存储、不启动裸
  goroutine；循环必须阻塞到 context 取消，并自行收尾。

角色 server 必须由 Wire 提供。`NewTaskServer` 等底层构造器接收运行时参数，不能直接
放进 `ProviderSet`；在具体 provider 中注入业务依赖后返回类型化 server，再加入
`ProviderSet` 和 `newApp`（以下为示意）：

```go
// internal/server/task.go
func NewGreeterTaskServer(uc *biz.GreeterUsecase) *TaskServer {
	return NewTaskServer("greeter-task", func(ctx context.Context) error {
		return runGreeterTask(ctx, uc)
	})
}

// internal/server/server.go
var ProviderSet = wire.NewSet(NewGRPCServer, NewHTTPServer, NewGreeterTaskServer)

// cmd/server/main.go
func newApp(logger log.Logger, gs *grpc.Server, hs *http.Server, ts *server.TaskServer) *kratos.App {
	return kratos.New(kratos.Name(Name), kratos.Logger(logger), kratos.Server(gs, hs, ts))
}
```

当前模板没有真实 task 业务，默认 `ProviderSet` 仍只有 HTTP/gRPC。worker 的
Start/Stop、超时和错误传播契约见 [`pkg/transport/worker`](../pkg/transport/worker/README.md)。
