1. 项目目录结构：Go + Flutter 混合架构
推荐使用 Monorepo 模式。将 Go 逻辑封装为 Flutter 的一个 Plugin，这样可以利用 Flutter 的构建流自动处理 C-Interop。

Plaintext
air_relay/
├── air_relay_core/          # Go 核心代码
│   ├── cmd/                 # 命令行工具（用于独立测试）
│   ├── pkg/
│   │   ├── discovery/       # mDNS 实现 (hashicorp/mdns)
│   │   ├── transport/       # QUIC / gRPC 流传输实现
│   │   └── storage/         # 文件块读取与 Hash 校验
│   ├── bridge/              # CGO 导出层（重要：定义导出给 Flutter 的 C 函数）
│   ├── go.mod
│   └── Makefile             # 定义各平台的交叉编译脚本
├── air_relay_app/           # Flutter 移动端/桌面端项目
│   ├── lib/
│   │   ├── ffi/             # Dart 端的 FFI 绑定代码
│   │   └── main.dart
│   └── native/              # 存放编译好的 .so, .dll, .a 库文件
└── scripts/                 # 自动化构建脚本
2. 核心接口定义 (Go)
为了让 Dart 能够通过 FFI (Foreign Function Interface) 调用 Go，接口需要尽量无状态化。

Go
// pkg/core/interface.go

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
