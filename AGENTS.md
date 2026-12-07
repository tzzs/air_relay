# AGENTS.md

- 回复使用中文，思考使用英文。
- 提交信息必须符合 Conventional Commits；由 `scripts/check_commit_messages.sh` 在 CI 校验。
- 重大变更使用 OpenSpec（proposal → specs → design → tasks）；结构由 `scripts/check_openspec.sh` 校验。
- 其余构建/测试命令见 `make help`（由 `scripts/check_make_help.sh` 校验）；C-ABI 见 `air_relay_core/bridge/bridge.go` 的 `//export`，由 `go test ./bridge/` 校验；Dart 绑定必须与其保持一致。
