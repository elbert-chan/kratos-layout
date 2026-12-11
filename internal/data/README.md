# Data

`internal/domain` 中 `Repo` 接口的实现放在这里。

## 职责

- 实现 `domain.TodoRepo`，是最靠近存储的一层。
- 模板给的是**内存实现**（map + mutex + 读时克隆），启动不需要任何数据库。
  `Data` 现在为空；接真实存储时在 `NewData` 里打开客户端并放进 `Data`。
- 存储是 MySQL、Redis 还是 Kafka 都不改变接口。`Filter` / `OrderBy` 由 service 解析并校验，
  真实仓储在 `ListTodos` 里把它们翻译成自己的查询；示例仓储只做分页。

## 依赖规则

- **可以** import `internal/domain`；接真实存储时再加 `internal/conf`。
- **禁止** import `internal/biz`、`internal/facade`、`internal/service`。
- **禁止** 把 PO 类型、`*sql.DB` 这类存储客户端暴露给本包以外的代码。

## 约定

- 构造函数返回接口而不是具体类型：`func NewTodoRepo(data *Data) domain.TodoRepo`。
- 同一个接口可以有多个实现：缓存是装饰器，`cachedTodoRepo` 包住底层实现，由 wire 组合成
  `NewTodoRepo(NewCachedTodoRepo(NewMemTodoRepo))`，写只落底层。
- 读必须返回副本，不把存储里的指针交给调用方（见 `cloneTodo`）。
- 删除直接从存储移除，不留墓碑；真实存储需要审计时可以在 repo 内部改成软删除。
