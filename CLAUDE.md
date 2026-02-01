# CLAUDE.md

此文件为 Claude Code (claude.ai/code) 在此仓库中工作时提供指导。

## 项目概述

AirRelay 是一款跨平台文件传输应用程序，采用 Go 核心和 Flutter UI 层构建。该架构遵循单一代码库模式，具有用于核心逻辑和 UI 的不同组件。

## 架构

- **air_relay_core/**: 基于 Go 的核心引擎，包含 mDNS 发现和 QUIC 传输
  - `pkg/discovery/`: 使用 github.com/hashicorp/mdns 的 mDNS 服务发现
  - `pkg/transport/`: QUIC 传输层（占位符 - 将使用 github.com/quic-go/quic-go 实现）
  - `pkg/storage/`: 文件存储和管理（占位符）
  - `bridge/`: CGO 桥接，通过 FFI 将 Go 函数暴露给 Flutter
  - `cmd/`: 入口点和主应用程序逻辑
- **air_relay_app/**: Flutter 应用程序层
  - `lib/ffi/`: 用于与 Go 核心交互的 Dart FFI 绑定
  - `native/`: 适用于不同平台的已编译原生库
- **scripts/**: 自动化和构建脚本
- **openspec/**: OpenSpec 变更工件和规范

## 核心接口函数 (C-ABI)

Go 核心导出这些函数以供 Flutter 集成：
- `InitCore(config_json: String) -> int32`: 初始化全局上下文和日志记录
- `StartDiscovery(service_tag: String) -> void`: 开始 mDNS 广播和监听
- `ShareFile(file_path: String) -> String`: 注册文件并返回唯一 file_id
- `DownloadFile(peer_ip: String, file_id: String, save_path: String) -> void`: 开始 QUIC 流以下载文件

## 开发命令

### Go 开发
- `cd air_relay_core`
- `go mod tidy`: 更新依赖项
- `go run cmd/main.go`: 运行主应用程序
- `go test ./...`: 运行所有 Go 测试
- `go test -v ./pkg/discovery`: 运行特定包的测试

### 构建原生库
最终的构建过程将使用类似以下的命令：
- `go build -buildmode=c-shared -o air_relay.so`: 为桌面构建共享库
- `gomobile bind -target=android`: 为 Android 构建
- `gomobile bind -target=ios`: 为 iOS 构建

## 主要依赖

- github.com/hashicorp/mdns: mDNS 服务发现
- github.com/quic-go/quic-go: QUIC 传输实现
- Protocol Buffers: 跨语言数据序列化

## OpenSpec 工作流程

该项目使用 OpenSpec 进行变更管理。所有重大变更都遵循提案 → 规范 → 设计 → 任务的工作流程进行实施。

## 注意事项

- 项目使用 CGO 进行 C-Go 互操作，并具有适当的内存管理
- 所有导出函数都是线程安全的，并配有互斥锁保护
- mDNS 发现处理设备加入/离开检测，具有基于超时的清理机制
- 配置作为 JSON 字符串传递给 InitCore 函数