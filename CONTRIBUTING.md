# Git 提交规范

提交信息遵循 Conventional Commits（`<type>(<scope>): <description>`），由
`scripts/check_commit_messages.sh` 在 CI 中强制校验。可用的 scope 定义在
`openspec/config.yaml` 的 `scopes` 字段。

## Type

- **feat**: 新功能
- **fix**: 修复 bug
- **docs**: 文档更新
- **style**: 代码格式调整，不影响逻辑
- **refactor**: 重构，既非新增功能也非修复 bug
- **perf**: 性能优化
- **test**: 添加或修改测试
- **chore**: 构建过程或辅助工具变动
- **ci**: CI 配置修改
- **build**: 构建系统相关改动
- **revert**: 撤销之前的提交

## Scope 映射

- **core**: Go 核心逻辑 (`air_relay_core/`)
- **app**: Flutter 应用层 (`air_relay_app/`)
- **discovery**: 服务发现模块 (`air_relay_core/pkg/discovery/`)
- **transport**: 传输层 (`air_relay_core/pkg/transport/`)
- **storage**: 存储模块 (`air_relay_core/pkg/storage/`)
- **bridge**: CGO 桥接层 (`air_relay_core/bridge/`)
- **ffi**: FFI 绑定 (`air_relay_app/lib/ffi/`)
- **ui**: UI 相关 (`air_relay_app/lib/ui/`)
