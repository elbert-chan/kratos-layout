# Domain

当 `biz` 按领域拆子包，或同一业务需要多个 Repo/Relay 实现时，把共享的领域对象（DO）
和出站接口放在这里，避免 `biz` 子包互相 import 形成循环依赖。

## 放什么

- 领域对象（DO / Entity / ValueObject）。
- 出站接口：`Repo`（存储）、`Relay`（第三方调用）。
- typed error、领域事件、查询选项。

## 依赖规则

- 可以 import `api/...`（仅 error reason 枚举）及查询参数值类型。
- 禁止 import `biz`、`data`、`facade`、`service`、`server`。
- 不放存储 tag、协议 DTO、基础设施客户端。

> 当前 `Greeter` 示例仍在 `internal/biz` 中声明 `Greeter` 和 `GreeterRepo`；
> 领域拆分后，再把共享内容下沉到这里。
