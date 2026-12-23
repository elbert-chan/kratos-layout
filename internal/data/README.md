# Data

实现 `biz`（或拆分后的 `domain`）声明的 `Repo` 接口，隔离存储细节。

## 模型边界

- 只接收和返回 DO，不接收、不返回 DTO。
- PO（Persistent Object）只在本包内部定义，仅当存储结构与 DO 不一致时引入；DO ↔ PO 转换在本包内完成。
- PO 类型与驱动类型不暴露给 `biz`、`domain`、`service`，不把存储里的指针直接交给上层。

## 约定

- `NewData` 持有数据库、缓存、消息队列等共享客户端及 cleanup；各 Repo 接收
  `*Data`，不自行创建连接。
- 构造函数返回接口：`func NewGreeterRepo(data *Data, logger log.Logger) biz.GreeterRepo`。
- 不写业务规则，不 import `service` / `server` / `facade`，不暴露驱动类型。
- 当前 `greeterRepo` 是空实现（方法直接返回入参或 nil）；接入真实存储时替换实现，
  并在 Repo 内把驱动错误转换为领域错误。
