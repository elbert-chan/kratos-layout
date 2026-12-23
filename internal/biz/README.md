# Biz

业务核心逻辑，以 usecase 形式组织；负责编排 Repo/Relay 接口、校验业务规则并返回
领域错误。

## 模型

- 操作对象是 DO（如 `Greeter`）：纯业务模型，不带 proto 定义、序列化 tag 或存储 tag。
- 不接收、不返回 DTO；不接触 PO。DTO ↔ DO 的转换在 `service`，DO ↔ PO 的转换在 `data`。
- 只依赖接口，不直接访问数据库、缓存、消息队列或 HTTP/gRPC 客户端。

## 约束

- 当前示例在 `greeter.go` 中声明 `Greeter`、`GreeterRepo` 与 `GreeterUsecase`。
- 可以 import `internal/domain`；import `api/...` 仅限 error reason 枚举，禁止使用 proto request/response DTO。
- 禁止 import `data`、`facade`、`service`、`server`。
- 领域拆分后，共享 DO、Repo/Relay 接口下沉到 `internal/domain`，usecase 拆到
  `biz/<domain>` 子包。
- 不启动后台 goroutine；task 等后台适配由 `internal/server` 调用 usecase。
