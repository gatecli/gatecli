# gatecli

`gatecli` 是一个 Go 库，用来把消息网关后端快速包装成可运行的 CLI 应用。

你只需要实现一个 service，然后调用 `gatecli.Create(...)`，就可以得到一个带有消息发送、消息监听、daemon 执行器、SQLite 存储和媒体资源管理能力的 CLI 前端。

## 特性

- 根据后端 service 直接构建 CLI app
- 内置 `send` / `watch` / `daemon` 命令
- 使用 SQLite 持久化消息、聊天映射和媒体元数据
- 支持延迟下载媒体资源，并按 TTL 清理本地文件
- 支持文本消息格式与 JSON 消息格式互转
- 支持后端注册自定义 CLI 子命令
- 根包兼容导出，同时保留 `app/`、`message/`、`storage/` 子包拆分结构

## 安装

```bash
go get github.com/gatecli/gatecli
```

## 快速开始

实现一个 service：

```go
package main

import (
    "context"

    "github.com/gatecli/gatecli"
)

type TelegramService struct{}

func (s *TelegramService) ServiceName() string {
    return "telegram"
}

func (s *TelegramService) SendMessage(ctx context.Context, req gatecli.SendRequest) (gatecli.SendResult, error) {
    // 调用你的网关后端发送消息
    return gatecli.SendResult{}, nil
}

func (s *TelegramService) Watch(ctx context.Context, opts gatecli.WatchOptions, handler func(context.Context, gatecli.WatchEvent) error) error {
    // 从后端持续接收消息，然后调用 handler
    return nil
}

func main() {
    client := &TelegramService{}
    app, err := gatecli.Create(client)
    if err != nil {
        panic(err)
    }
    if err := app.Run(); err != nil {
        panic(err)
    }
}
```

最小必需接口：

```go
type Service interface {
    ServiceName() string
    SendMessage(ctx context.Context, req SendRequest) (SendResult, error)
    Watch(ctx context.Context, opts WatchOptions, handler func(context.Context, WatchEvent) error) error
}
```

可选扩展接口：

- `ConfigurableService`：提供默认配置
- `HookProvider`：指定 daemon 默认使用哪个 executor hook
- `CommandProvider`：向 parser 注册额外命令

## 消息模型

统一消息结构：

```go
type MessageItem struct {
    Type   string
    Fields map[string]string
}
```

文本消息格式示例：

```text
你好！[at?id=12345678]
这是一张图片：
[image?url=https%3A%2F%2Fexample.com%2Fa.jpg&format=jpg]
```

对应 JSON：

```json
[
  {
    "type": "text",
    "content": "你好！"
  },
  {
    "type": "at",
    "id": "12345678"
  },
  {
    "type": "text",
    "content": "\n这是一张图片：\n"
  },
  {
    "type": "image",
    "url": "https://example.com/a.jpg",
    "format": "jpg"
  }
]
```

可直接使用的辅助函数：

- `gatecli.ParseMessage`
- `gatecli.ParseMessageJSON`
- `gatecli.ParseMessageInput`
- `gatecli.RenderMessage`
- `gatecli.MarshalMessageJSON`
- `gatecli.TextItem`

## CLI 命令

以下示例假设 `ServiceName()` 返回 `telegram`。

### send

发送一条或多条消息：

```bash
telegram send -t USER "你好"
telegram send --to USER "第一条" "第二条"
telegram send -u "发给 super user 的消息"
telegram send -t USER --json '[{"type":"text","content":"hello"}]'
```

参数：

- `-t`, `--target`：目标用户
- `--to`：目标用户别名
- `-u`, `--su`：使用配置中的 `superUser`
- `--json`：把输入按 JSON 消息数组解析
- `MSG...`：一个或多个消息参数；每个参数都会发送一条消息

发送成功后会输出本地存储的消息 UUID。

### watch

实时监听消息：

```bash
telegram watch
telegram watch -t USER
telegram watch --json
```

参数：

- `-t`, `--target`：按用户过滤
- `--to`：过滤用户别名
- `--json`：输出 JSON

普通文本输出格式：

```text
[2026-04-24T00:00:00Z] id=user-1 message=你好！[at?id=12345678]
```

JSON 输出格式：

```json
{
  "time": "2026-04-24T00:00:00Z",
  "id": "user-1",
  "message": [
    {
      "type": "text",
      "content": "你好！"
    }
  ]
}
```

### daemon

持续监听消息，并把每条消息转发给配置中的执行器：

```bash
telegram daemon
telegram daemon --super-user admin --media-ttl 72h
telegram daemon --executor '{"handlers":[{"exec":"node","args":["/path/to/app.js"]}]}'
```

参数：

- `--super-user`：覆盖配置中的 `superUser`
- `--data-dir`：覆盖数据目录
- `--media-ttl`：覆盖媒体保留时间，格式遵循 `time.ParseDuration`
- `--executor`：用 JSON 对象整体覆盖 executor 配置

执行器收到的参数：

- `--time <RFC3339Nano>`
- `--id <user>`
- `--message <rendered-message>`
- `--json <message-json-array>`

如果 service 实现了 `HookProvider`，`daemon` 会优先按 hook 名称选择执行器；否则默认按以下顺序选择：

1. `executor.handlers`
2. `executor.hooks`
3. `executor` 中的第一组 handlers

## 配置

默认路径：

- 配置文件：`~/.gatecli/<service>/config.json`
- 数据目录：`~/.gatecli/<service>/data`
- 数据库：`~/.gatecli/<service>/gatecli.db`

默认配置示例：

```json
{
  "dataDir": "/Users/you/.gatecli/telegram/data",
  "mediaTTL": "72h0m0s"
}
```

支持字段：

```json
{
  "superUser": "admin",
  "dataDir": "/Users/you/.gatecli/telegram/data",
  "mediaTTL": "72h",
  "executor": {
    "handlers": [
      {
        "exec": "node",
        "args": ["/Users/you/bot.js"]
      }
    ]
  }
}
```

说明：

- `mediaTTL` 使用 `time.Duration` 字符串，例如 `72h`、`30m`、`10s`
- 默认值为 `72h`
- 当配置文件不存在时，`gatecli` 会自动生成默认配置

## 存储设计

`gatecli` 使用 SQLite 管理三类数据：

### messages

| column | meaning |
| --- | --- |
| `id` | 消息 UUID |
| `datetime` | 消息时间 |
| `content` | 消息 JSON |

### chats

| column | meaning |
| --- | --- |
| `user` | 用户标识 |
| `message` | 对应消息 UUID |

### media

| column | meaning |
| --- | --- |
| `id` | 媒体 UUID |
| `datetime` | 创建时间 |
| `metadata` | 后端定义的 JSON 元数据 |
| `downloaded` | 是否已下载 |
| `file_path` | 本地文件路径 |

媒体文件路径按 UUID 树状存放在 `data/` 下，例如：

```text
data/ab/cd/abcdef01-2345-6789-abcd-ef0123456789
```

## 后端可用 API

除了 `Run()` 之外，`App` 还暴露了面向后端扩展的接口，方便继续加自定义命令，例如：

- `telegram sticker create`
- `telegram keyboard set`
- `telegram history -t`
- `telegram media get <id>`

常用方法包括：

- `App.Parser()`
- `App.AddCommand(...)`
- `App.DB()`
- `App.Storage()`
- `App.Config()`
- `App.Paths()`
- `App.GetMessageFromID(...)`
- `App.GetMessagesFromUser(...)`
- `App.ListMessages(...)`
- `App.GetMetadataFromID(...)`
- `App.CreateMedia(...)`
- `App.MarkMediaDownloaded(...)`
- `App.MediaFilePath(...)`
- `App.PrepareMediaFilePath(...)`

## 包结构

```text
github.com/gatecli/gatecli
├── app/
├── message/
└── storage/
```

- 根包：对外兼容导出，适合直接集成
- `app/`：CLI app、配置、路径和命令运行时
- `message/`：消息类型、JSON 编解码、文本解析、文本渲染
- `storage/`：SQLite 存储、媒体元数据和文件路径管理

## 开发建议

推荐后端只负责：

- 连接具体消息平台
- 把平台事件转换成 `[]MessageItem`
- 发送消息
- 拉取或订阅消息
- 在需要时调用 `App.CreateMedia(...)`、`App.PrepareMediaFilePath(...)`、`App.MarkMediaDownloaded(...)`

而 `gatecli` 负责：

- CLI 参数解析
- 本地配置读写
- SQLite 存储
- 媒体目录管理
- daemon 执行器调度
