# Facade

`internal/domain` 中 `Relay` 接口的实现存放于此目录下。

## 职责

- 实现 `domain.TodoRelay`，封装对**第三方服务**的调用（HTTP / gRPC）。
- 只对接别人运维的服务。自己的消息队列、缓存（Kafka、Redis 等）属于
  `internal/data`，不放这里。
- 负责"与外部世界打交道"的细节：序列化、超时（已实现）；
  重试、熔断等按需在本层补，不要下沉到 `biz`。

## 依赖规则

- **可以** import `internal/domain` 和 `internal/conf`。
- **禁止** import `internal/biz`、`internal/data`、`internal/service`。

## 约定

- 上游地址为空时返回一个 no-op 实现，而不是让整个服务启动失败 ——
  本地开发和单元测试都不需要真实的外部依赖。
- 出站调用失败只返回 error，由 `biz` 决定如何处理（当前是记日志不阻断）。
