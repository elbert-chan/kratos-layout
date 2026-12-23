# Service

接入层到业务层的适配器，实现 `api/...` 生成的 HTTP/gRPC handler 接口。

## 职责

- 接收协议 DTO（proto 请求/响应，以及由它生成的 HTTP/gRPC 请求体、响应体），转换为 `biz`（或 `domain`）的 DO 后调用 usecase，再在返回处直接组装 proto 响应；当前示例见 `greeter.go` 的 `GreeterService`。
- 入参校验、错误转换放在边界，业务规则留在 `biz`。
- 响应直接按 `api/...` 的 proto 类型构造，不绕过 DTO 返回内部模型。

## 依赖规则

- **可以** import `api/...`、`internal/biz`、`internal/domain`。
- **禁止** import `internal/data`、`internal/facade`；不直接访问数据库或第三方客户端。
- **禁止** 出现 PO、存储驱动类型。

> 外部 HTTP/gRPC 的 request body 与 response body 都是 DTO，不是 DO，也不是 PO。
> DTO ↔ DO 的转换只在 `service` 完成；DO 不进入协议定义，PO 不进入本层。
