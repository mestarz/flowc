# 支持 CLI 选择 Codex Agent

| 字段 | 内容 |
| --- | --- |
| 编号 | 009 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

当前 CLI 默认使用本地基线 Agent，执行 `storyc --agent codex stage1 story/` 会进入 usage，无法连接已有 Codex client。

## 目标

- 支持全局参数 `--agent local|codex`。
- 默认保持 `local` 行为。
- 使用 `codex` 时连接 `core/agent/codex` 客户端。
- 同步更新 Stage 1/2/3 设计文档。

## 实现内容

- 新增 CLI 参数解析。
- Stage 1/2/3 根据 agent 名称选择 LocalAgent 或 Codex client。
- 新增 CLI 参数解析单元测试。
- 在三个 `DESIGN.md` 中补充 Agent 选择说明。

## 修改文件清单

- `src/main.go`
- `src/main_test.go`
- `src/core/agent/stages/stage1/docs/DESIGN.md`
- `src/core/agent/stages/stage2/docs/DESIGN.md`
- `src/core/agent/stages/stage3/docs/DESIGN.md`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过。
