# 百炼视频 - 双模式架构

## 概述

百炼视频支持两种运行模式：

1. **桌面模式** - 使用 Wails v2 构建的原体桌面应用
2. **Web 模式** - 基于 HTTP API 的 Web 服务

两种模式共享相同的核心业务逻辑（`internal/core`），确保功能完全一致。

## 构建

### 前置要求

- Go 1.24+
- Wails v2 CLI（桌面模式必须）
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```

### 构建桌面版本（必须使用 wails 命令）

```bash
# 使用 wails 命令构建（推荐）
wails build

# 或使用构建脚本
build.cmd windows
```

> ⚠️ **重要**：Wails 桌面应用**必须**使用 `wails build` 命令构建，不能直接使用 `go build`。这是因为 Wails 需要特殊的构建标签和处理流程。

### 构建 Web 版本

```bash
# 直接构建
go build -o bailianvideo-web.exe ./cmd/web

# 或使用构建脚本
build-web.cmd
```

## 运行

### 桌面模式

构建完成后，直接运行生成的可执行文件：
```
build/releases/bailianvideo.exe
```

### Web 模式

```bash
# 基本用法
./bailianvideo-web.exe -addr :8080

# 指定数据目录
./bailianvideo-web.exe -addr :8080 -data C:/data/bailianvideo

# 命令行参数
./bailianvideo-web.exe [options]
  -addr string   HTTP 服务器地址 (默认 ":8080")
  -data string   数据目录 (默认：可执行文件所在目录)
```

启动后访问：`http://localhost:8080`

## API 文档

### 配置管理

- `GET /api/config` - 获取当前配置
- `POST /api/config` - 保存配置
- `POST /api/config/test-minio` - 测试 MinIO 连接

### 模型管理

- `GET /api/models` - 获取所有模型名称
- `GET /api/models?name=xxx` - 获取指定模型信息
- `POST /api/models/reload` - 重新加载模型配置

### 任务管理

- `GET /api/tasks` - 获取任务列表
- `GET /api/tasks/detail?id=xxx` - 获取任务详情
- `POST /api/tasks/submit` - 提交新任务

### 文件操作

- `GET /api/file/preview?path=xxx` - 文件预览
- `GET /api/file/data-url?path=xxx` - 获取文件 Data URL
- `GET /api/file/sha256?path=xxx` - 计算文件 SHA256
- `POST /api/file/upload` - 上传文件到 MinIO

### WebSocket

- `ws://localhost:8080/ws/tasks` - 任务状态实时推送

## 前端适配

前端使用 `AppAdapter`（`adapter.js`）自动检测运行环境：

- **桌面模式**：通过 Wails IPC 直接调用 Go 方法
- **Web 模式**：通过 HTTP API 调用，WebSocket 接收事件

无需修改业务代码，自动适配。

## 数据目录

两种模式使用相同的数据目录结构：

```
~/.bailianvideo/
├── config.json      # 配置文件
├── tasks.json       # 任务数据
├── models.json      # 模型定义
├── videos/          # 下载的视频
└── logs/            # 日志文件
```

## 常见问题

### Q: 为什么不能用 `go build` 构建桌面版本？

A: Wails v2 需要特殊的构建标签（build tags）和资源嵌入处理。`wails build` 命令会自动处理这些。如果使用 `go build`，需要手动添加 `-tags production` 标签。

### Q: 如何开发调试桌面版本？

A: 使用 `wails dev` 命令启动开发模式，支持热重载：
```bash
wails dev
```

### Q: Web 版本如何部署到服务器？

A: 构建 Web 版本后，可以直接部署：
```bash
# 构建
go build -o bailianvideo-web ./cmd/web

# 运行
./bailianvideo-web -addr :8080 -data /var/lib/bailianvideo
```

建议使用 systemd 或其他进程管理器管理进程。

### Q: Docker 部署？

```dockerfile
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o bailianvideo-web ./cmd/web

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/bailianvideo-web .
COPY --from=builder /app/frontend ./frontend
EXPOSE 8080
CMD ["./bailianvideo-web", "-addr", ":8080"]
```

## 架构图

```
┌─────────────────────────────────────────────────────────────┐
│                        前端层                                │
│  ┌─────────────────────────────────────────────────────┐   │
│  │              AppAdapter (adapter.js)                │   │
│  │    自动检测运行环境，选择 Wails IPC 或 HTTP API      │   │
│  └─────────────────────────────────────────────────────┘   │
├─────────────────────────────────────────────────────────────┤
│                      通信层                                 │
│  ┌─────────────────┐           ┌─────────────────────┐    │
│  │   Wails IPC     │           │   HTTP + WebSocket  │    │
│  │   (桌面模式)     │           │    (Web 模式)       │    │
│  └─────────────────┘           └─────────────────────┘    │
├─────────────────────────────────────────────────────────────┤
│                    共享业务逻辑层                            │
│  ┌─────────────────────────────────────────────────────┐   │
│  │              CoreApp (internal/core)                │   │
│  │  - 配置管理、任务管理、模型管理、文件处理             │   │
│  └─────────────────────────────────────────────────────┘   │
├─────────────────────────────────────────────────────────────┤
│                    基础服务层                               │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐     │
│  │  API     │ │  Config  │ │  Task    │ │  MinIO   │     │
│  │  Client  │ │  Manager │ │  Manager │ │  Uploader│     │
│  └──────────┘ └──────────┘ └──────────┘ └──────────┘     │
└─────────────────────────────────────────────────────────────┘
```
