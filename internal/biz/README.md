# Biz

业务核心逻辑，以 usecase 形式组织；负责编排 Repo/Relay 接口、校验业务规则并返回
领域错误。

- 当前示例在 `greeter.go` 中声明 `Greeter`、`GreeterRepo` 与 `GreeterUsecase`。
- 只依赖接口，不直接访问数据库、HTTP/gRPC 客户端或 proto DTO。
- 禁止 import `data`、`facade`、`service`、`server`。
- 领域拆分后，共享 DO、Repo/Relay 接口下沉到 `internal/domain`，usecase 拆到
  `biz/<domain>` 子包。
- 不启动后台 goroutine；task 等后台适配由 `internal/server` 调用 usecase。
