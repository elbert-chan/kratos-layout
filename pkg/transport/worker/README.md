# Worker

把后台循环适配为 Kratos `transport.Server` 的工具包，只负责生命周期，不含业务逻辑。

```go
workerServer := worker.New("greeter-task", run)
app := kratos.New(kratos.Name("greeter"), kratos.Server(httpServer, grpcServer, workerServer))
```

- `worker.Run` 阻塞到 context 取消或出错，返回前需收尾自己启动的 goroutine。
- `worker.Server` 由 `kratos.App` 启动和停止；`Stop` 取消 context 并等待循环返回，
  超时受 `kratos.StopTimeout` 约束。
- 未经过 `Stop` 提前返回视为意外退出，会报 `exited unexpectedly`；循环返回错误会
  停止整个 App。
- 更完整的契约和注释见 [worker.go](./worker.go)；应用角色与接入方式见
  [应用类型与组合](../../../docs/application-types.md)。
