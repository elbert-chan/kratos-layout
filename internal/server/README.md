# Server

对外提供 GRPC Server 和 HTTP Server 的 provider。

## 职责

- 构造 `*grpc.Server` / `*http.Server`，装配 middleware，注册 `service` 层的实现。
- 只做装配：没有协议转换，也没有业务逻辑。

## 依赖规则

- **可以** import `internal/service`、`internal/conf`，以及 `api/...`（注册 handler 需要生成的 `Register*Server`）。
- **禁止** import `internal/biz`、`internal/data`、`internal/facade`、`internal/domain`。
