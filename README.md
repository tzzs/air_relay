# AirRelay

AirRelay 是一款跨平台文件传输应用程序，采用 Go 核心和 Flutter UI 层构建的混合架构。

## 架构

本项目采用 Monorepo 模式，结构如下：

```
air_relay/
├── air_relay_core/          # Go 核心代码
│   ├── cmd/                 # 命令行工具（用于独立测试）
│   ├── pkg/
│   │   ├── discovery/       # mDNS 实现 (hashicorp/mdns)
│   │   ├── transport/       # QUIC / gRPC 流传输实现
│   │   └── storage/         # 文件块读取与 Hash 校验
│   ├── bridge/              # CGO 导出层（定义导出给 Flutter 的 C 函数）
│   ├── go.mod
│   └── Makefile             # 定义各平台的交叉编译脚本
├── air_relay_app/           # Flutter 移动端/桌面端项目
│   ├── lib/
│   │   ├── ffi/             # Dart 端的 FFI 绑定代码
│   │   └── main.dart
│   └── native/              # 存放编译好的 .so, .dll, .a 库文件
└── scripts/                 # 自动化构建脚本
```

## 核心功能

- **服务发现**: 基于 mDNS 的局域网设备发现
- **文件传输**: 基于 QUIC 协议的高效文件传输
- **跨平台**: 支持移动端和桌面端

## 开发

### Go 核心开发

```bash
cd air_relay_core
go mod tidy
go run cmd/main.go
```

### Flutter 应用开发

```bash
cd air_relay_app
flutter pub get
flutter run
```

## 贡献指南

请参阅 [CONTRIBUTING.md](./CONTRIBUTING.md) 了解 Git 提交规范。

## 核心接口定义

```go
type AirRelayCore interface {
    // 启动 mDNS 发现，传入回调处理发现的设备
    StartDiscovery(serviceName string) error

    // 广播文件元数据（不发送文件本体）
    // 返回一个唯一的 FileID
    ShareFile(filePath string) (string, error)

    // 根据从 A 端收到的元数据，发起 QUIC 流请求
    DownloadFile(fileID string, savePath string, progressCb func(float64)) error

    // 停止所有服务
    Stop()
}
```