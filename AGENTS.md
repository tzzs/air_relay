# Repository Guidelines

## 项目结构与模块组织
- `air_relay_core/`：Go 核心引擎（mDNS 发现、QUIC 传输、存储），`bridge/` 为 CGO 导出层，`cmd/` 为 CLI 入口。
- `air_relay_app/`：Flutter UI 层，`lib/ffi/` 为 Dart FFI 绑定，编译产物放在 `native/`。
- `scripts/`：自动化脚本（构建辅助）。
- `openspec/`：OpenSpec 变更工件与规范。
- `build/`：根 `Makefile` 生成的本地构建产物。

## 构建、测试与开发命令
- `make build`：构建当前平台的 Go CLI 到 `build/airrelay`。
- `make test`：运行 Go 测试（`air_relay_core/` 内 `go test -v ./...`）。
- `make fmt` / `make vet` / `make lint`：`gofmt` 格式化、`go vet` 检查、可选 `golangci-lint`。
- `make ffi-build`：构建 Flutter FFI 共享库到 `air_relay_app/native/`。
- `cd air_relay_core && go run cmd/main.go`：直接运行核心 CLI。
- `cd air_relay_app && flutter pub get` 后 `flutter run`：运行 Flutter 应用。

## 编码风格与命名约定
- Go：使用 `gofmt`，导出符号用大驼峰，非导出用小驼峰。
- Dart/Flutter：遵循 `flutter_lints`（见 `air_relay_app/pubspec.yaml`），使用 `flutter format`。
- 文件命名：Go 测试文件用 `_test.go`；包名保持小写。

## 测试规范
- Go 测试使用标准库 `testing`；全量执行用 `make test` 或 `go test ./...`。
- Flutter 测试使用 `flutter_test`；在 `air_relay_app/` 下运行 `flutter test`。
- 测试建议与包同级，命名清晰（如 `TestDiscoveryInitialization`）。

## 提交与 Pull Request 规范
- 提交信息遵循 Conventional Commits（见 `CONTRIBUTING.md`），例如 `feat(core): add QUIC transport`。
- 作用域可选：`core`、`app`、`discovery`、`transport`、`storage`、`bridge`、`ffi`、`ui`。
- PR 需包含简要说明、已运行的测试、关联 issue/spec（如有）。

## OpenSpec 工作流
- 重要变更使用 `openspec/` 中的 proposal → spec → design → tasks 流程。
- 实现需与对应变更的最新规范保持一致。

## 代理协作要求
- 使用中文回复，使用英文思考。
