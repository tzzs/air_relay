
# OpenSpec: AirRelay Cross-Platform Core

## 1. 概览 (Context)

* **目标**: 构建一个基于 Go 的跨平台高性能文件传输核心，支持 Flutter 集成。
* **技术栈**:
* 核心层: Go 1.25+ (QUIC, mDNS)
* 通信层: C-ABI / Protocol Buffers
* UI 层: Flutter (dart:ffi)



## 2. 接口契约 (Interface Contract)

### 2.1 基础服务接口

所有导出函数必须遵循 `cgo` 导出规范，确保 C 调用约定。

| 函数名           | 输入参数                                              | 返回值   | 描述                         |
| ---------------- | ----------------------------------------------------- | -------- | ---------------------------- |
| `InitCore`       | `config_json: String`                                 | `int32`  | 初始化全局上下文与日志系统   |
| `StartDiscovery` | `service_tag: String`                                 | `void`   | 启动 mDNS 广播与监听         |
| `ShareFile`      | `file_path: String`                                   | `String` | 注册文件，返回唯一 `file_id` |
| `DownloadFile`   | `peer_ip: String, file_id: String, save_path: String` | `void`   | 开启 QUIC 流拉取文件         |

### 2.2 异步回调 (Event Bridge)

由于 Go 与 Dart 运行在不同的运行时，核心通过函数指针向 Host 推送数据。

```c
// 统一回调结构
typedef void (*OnEventCallback)(int32_t event_type, const uint8_t* data, int32_t len);

```

---

## 3. 数据模式 (Data Schemas)

使用 **Protocol Buffers** 作为跨语言的数据载体，避免复杂的 C 结构体维护。

```protobuf
syntax = "proto3";

// 发现的设备信息
message PeerInfo {
    string id = 1;
    string name = 2;
    string ip = 3;
    int32 port = 4;
}

// 传输进度
message TransferProgress {
    string file_id = 1;
    uint64 bytes_received = 2;
    uint64 total_size = 3;
    float speed_mbps = 4;
}

```

---

## 4. 核心逻辑要求 (Logic Requirements)

### 4.1 发现模块 (Discovery)

* **实现库**: `github.com/hashicorp/mdns`
* **行为**:
1. 节点启动时同时作为 Server (广播元数据) 和 Client (扫描周围节点)。
2. 扫描结果必须去重并维护心跳列表。



### 4.2 传输模块 (Transport)

* **实现库**: `github.com/quic-go/quic-go`
* **按需读取 (On-demand Streaming)**:
1. A 端监听 QUIC 端口，不主动推流。
2. B 端通过 Stream 发送 `FileRequest(file_id)`。
3. A 端根据 `file_id` 定位文件，使用流式读取（Chunk size: 1MB）回传。



---

## 5. 执行指令 (Implementation Instructions for Claude Code)

### 步骤 1：构建环境初始化

1. 创建 `core/` 目录存放 Go 代码。
2. 初始化 `go mod`，引入 `quic-go` 和 `mdns`。
3. 配置 `protoc` 插件，生成 Go 和 Dart 的序列化代码。

### 步骤 2：Go FFI 桥接实现

1. 编写 `bridge.go`，使用 `//export` 标记接口。
2. 实现 `CGo` 内存安全转换逻辑（如 `C.CString` 转换为 `string` 后的内存释放）。

### 步骤 3：跨平台交叉编译脚本

编写 `Makefile` 包含以下指令：

* **Android**: `gomobile bind -v -target=android ./core`
* **iOS**: `gomobile bind -v -target=ios ./core`
* **Desktop**: `go build -buildmode=c-shared -o air_relay.dll/dylib`

---

## 6. 验收标准 (Acceptance Criteria)

1. **零配置**: 两台处于同一局域网的设备无需输入 IP 即可在 UI 看到彼此。
2. **高性能**: 传输大文件（>1GB）时，内存占用需稳定在 100MB 以内。
3. **健壮性**: 在网络抖动导致 QUIC 连接断开后，Go 层能通过回调告知 Flutter。

