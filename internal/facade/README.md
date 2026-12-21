# Facade

`biz` 依赖第三方 HTTP/gRPC 服务时会定义 `Relay` 接口，其实现放在这里。

- 只封装别人运维的外部服务：客户端、序列化、超时、重试等。
- 自己运维的数据库、缓存、消息队列属于 `internal/data`。
- 不把上游 payload 类型泄漏给 `biz`；未配置上游时可降级为 no-op 实现。
- 不承载业务规则，不 import `data`、`service`、`server`。

> 当前示例没有第三方调用，本目录只有约定；接入时按 `Relay` 接口添加实现。
