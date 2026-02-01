# AirRelay

AirRelay 是一款跨平台文件传输应用程序，采用 Go 核心和 Flutter UI 层构建的混合架构。项目利用 mDNS 实现局域网设备自动发现，基于 QUIC 协议实现高效文件传输。

## 特性

- **跨平台支持**: 支持 Windows、macOS、Linux、Android 和 iOS
- **局域网发现**: 基于 mDNS 的设备自动发现机制
- **高效传输**: 基于 QUIC 协议的高速文件传输
- **简单易用**: 直观的用户界面，一键文件分享
- **安全传输**: 端到端加密传输保障文件安全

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
│   │   ├── app.dart         # 主应用组件
│   │   ├── ffi/             # Dart 端的 FFI 绑定代码
│   │   ├── state/           # 应用状态管理
│   │   └── main.dart        # 应用入口
│   ├── android/             # Android 平台特定代码
│   ├── ios/                 # iOS 平台特定代码
│   ├── linux/               # Linux 平台特定代码
│   ├── macos/               # macOS 平台特定代码
│   ├── windows/             # Windows 平台特定代码
│   ├── test/                # 测试文件
│   ├── web/                 # Web 平台特定代码
│   ├── pubspec.yaml         # Flutter 项目配置
│   └── native/              # 存放编译好的 .so, .dll, .a 库文件
├── scripts/                 # 自动化构建脚本
├── openspec/                # OpenSpec 变更规范文件
├── CLAUDE.md                # Claude Code 项目指导
├── AGENTS.md                # AI 代理配置
├── CONTRIBUTING.md          # 贡献指南
├── LICENSE                  # 许可证
├── README.md                # 项目说明
└── Makefile                 # 项目级构建脚本
```

## 核心功能

- **服务发现**: 基于 mDNS 的局域网设备发现
- **文件传输**: 基于 QUIC 协议的高效文件传输
- **跨平台**: 支持移动端和桌面端
- **进度监控**: 实时显示文件传输进度
- **文件管理**: 安全的文件分享和接收

## 快速开始

### 环境要求

- Go 1.21+
- Flutter 3.16+
- C compiler (for CGO)
- gomobile (for mobile builds)

### 安装依赖

```bash
# 安装 Go 依赖
cd air_relay_core
go mod tidy

# 安装 Flutter 依赖
cd air_relay_app
flutter pub get
```

### 构建项目

#### 使用 Makefile (推荐)

```bash
# 查看所有可用目标
make help

# 构建当前平台的应用
make build

# 构建所有平台的二进制文件
make build-all

# 构建用于 Flutter FFI 的共享库
make ffi-build

# 构建移动平台库
make ffi-build-mobile

# 运行测试
make test

# 格式化代码
make fmt

# 清理构建产物
make clean
```

#### 手动构建

##### Go 核心开发

```bash
cd air_relay_core
go mod tidy
go run cmd/main.go
```

##### Flutter 应用开发

```bash
cd air_relay_app
flutter pub get
flutter run
```

## 构建目标

### 桌面平台

- Linux (amd64, arm64)
- macOS (amd64, arm64)
- Windows (amd64, 386)

### 移动平台

- Android (arm64, arm, amd64, 386)
- iOS (arm64, arm, amd64)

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

## 项目开发

### Go 开发规范

- 所有 Go 代码必须通过 `go fmt` 格式化
- 通过 `go vet` 和 `golangci-lint` 检查代码质量
- 编写单元测试并确保高覆盖率
- 使用有意义的提交信息，遵循 Conventional Commits 规范

### Flutter 开发规范

- 遵循 Flutter 社区代码风格指南
- 使用 Riverpod 或 Provider 进行状态管理
- 实现响应式设计适配各种屏幕尺寸
- 国际化支持 (i18n)

## 贡献指南

请参阅 [CONTRIBUTING.md](./CONTRIBUTING.md) 了解 Git 提交规范。

## 许可证

本项目采用 [MIT 许可证](./LICENSE)。

## 路线图

- [ ] 实现端到端加密传输
- [ ] 添加传输历史记录功能
- [ ] 支持批量文件传输
- [ ] 添加传输密码保护
- [ ] 实现断点续传功能
- [ ] 优化移动设备电池消耗