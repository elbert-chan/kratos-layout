# Service

接入层到业务层的适配器，实现 `api/...` 生成的 HTTP/gRPC handler 接口。

- 把 proto DTO 转为 `biz`（或 `domain`）对象，调用 usecase，再组装 proto 响应；
  当前示例见 `greeter.go` 的 `GreeterService`。
- 入参校验、错误转换放在边界，业务规则留在 `biz`。
- 禁止 import `data`、`facade`；不直接访问数据库或第三方客户端。
