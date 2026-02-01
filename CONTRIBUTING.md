# Git 提交规范

本项目遵循约定式提交（Conventional Commits）规范，格式如下：

```
<type>[optional scope]: <description>

[optional body]

[optional footer(s)]
```

## Type 类型说明

- **feat**: 新功能 (feature)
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

## Scope 作用域（可选）

- **core**: Go 核心逻辑 (`air_relay_core/`)
- **app**: Flutter 应用层 (`air_relay_app/`)
- **discovery**: 服务发现模块 (`air_relay_core/pkg/discovery/`)
- **transport**: 传输层 (`air_relay_core/pkg/transport/`)
- **storage**: 存储模块 (`air_relay_core/pkg/storage/`)
- **bridge**: CGO 桥接层 (`air_relay_core/bridge/`)
- **ffi**: FFI 绑定 (`air_relay_app/lib/ffi/`)
- **ui**: UI 相关 (`air_relay_app/lib/ui/`)

## 示例

```
feat(core): 添加 QUIC 传输支持

- 实现基本 QUIC 客户端连接
- 添加错误处理机制

Closes #123
```

```
fix(discovery): 修复 mDNS 发现中的内存泄漏问题

perf(app): 优化主界面渲染性能
```

## 提交步骤

1. 确保代码通过测试
2. 编写清晰、准确的提交信息
3. 遵循上述格式规范