# 统一 Stage 工作目录命名

| 字段 | 内容 |
| --- | --- |
| 编号 | 006 |
| 类型 | fix |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

Stage 设计文档、实现和测试中将项目工作目录误写为旧目录名，与项目名 `storyc` 不一致。

## 目标

- 将 Stage 工作目录统一为 `.storyc/`。
- 保持设计文档、实现路径、测试断言、规则文档和 issue 描述一致。

## 实现内容

- 替换 Stage 1/2/3 设计文档中的旧目录名。
- 替换 Stage 1/2/3 编排器和测试中的工作目录路径。
- 替换 `.gitignore`、`rules/` 和历史 issue 文档中的目录描述。

## 修改文件清单

- `.gitignore`
- `rules/*.md`
- `docs/issues/001-chore-project-ignore-rules-260615-done.md`
- `docs/issues/002-feature-stage1-material-pack-260615-done.md`
- `src/core/agent/stages/stage1/docs/DESIGN.md`
- `src/core/stages/stage1/orchestrator.go`
- `src/core/stages/stage1/orchestrator_test.go`
- `src/core/agent/stages/stage2/docs/DESIGN.md`
- `src/core/stages/stage2/orchestrator.go`
- `src/core/stages/stage2/orchestrator_test.go`
- `src/core/agent/stages/stage3/docs/DESIGN.md`
- `src/core/stages/stage3/orchestrator.go`
- `src/core/stages/stage3/orchestrator_test.go`

## 验证结果

- 旧目录名无残留。
- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过。
