# Facade

`biz`（拆分领域后为 `domain`）依赖第三方 HTTP/gRPC 服务时会定义 `Relay` 接口，其实现放在这里。

## 职责

- 只封装别人运维的外部服务：客户端、序列化、超时、重试等。
- 自己运维的数据库、缓存、消息队列属于 `internal/data`。
- 边界上只出现 DO 与基础值类型；不接收、不返回 DTO。
- 上游 payload 结构、生成客户端类型保持私有，不泄漏给 `biz` / `domain`。
- 未配置上游时可降级为 no-op 实现。

## 依赖规则

- 可以 import `biz` 或 `domain` 中声明的 `Relay` 接口定义。
- 不承载业务规则，不 import `data`、`service`、`server`。

> 当前示例没有第三方调用，本目录只有约定；接入时按 `Relay` 接口添加实现。
