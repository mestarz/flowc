# 调整 Stage 配置为编译期默认配置

| 字段 | 内容 |
| --- | --- |
| 编号 | 012 |
| 类型 | refactor |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

开发者期望的配置不是运行时 `config.yaml`，也不是通过 `Request` 传入，而是类似配置文件的代码内默认配置表，修改后重新编译生效。

## 目标

- 每个 Stage 保持独立 `config.go`。
- `config.go` 中保留 `Config` 结构和 `DefaultConfig` 变量。
- 移除 `Request.Config` 运行时配置入口。
- 为每个配置项补充完整中文说明。

## 实现内容

- 将 `DefaultConfig()` 函数改为可编辑的 `DefaultConfig` 变量。
- 移除 Stage 1/2/3 的 `Request.Config` 字段。
- 编排器直接读取本包 `DefaultConfig`。
- 更新测试和 `DESIGN.md`，明确修改 `config.go` 后需重新编译。
- 修正 #010 issue 文档中关于运行时配置的旧表述。

## 修改文件清单

- `src/core/stages/stage1/config.go`
- `src/core/stages/stage1/types.go`
- `src/core/stages/stage1/orchestrator.go`
- `src/core/stages/stage1/orchestrator_test.go`
- `src/core/agent/stages/stage1/docs/DESIGN.md`
- `src/core/stages/stage2/config.go`
- `src/core/stages/stage2/types.go`
- `src/core/stages/stage2/orchestrator.go`
- `src/core/stages/stage2/orchestrator_test.go`
- `src/core/agent/stages/stage2/docs/DESIGN.md`
- `src/core/stages/stage3/config.go`
- `src/core/stages/stage3/types.go`
- `src/core/stages/stage3/orchestrator.go`
- `src/core/stages/stage3/orchestrator_test.go`
- `src/core/agent/stages/stage3/docs/DESIGN.md`
- `docs/issues/010-feature-stage-independent-config-260615-done.md`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过。
