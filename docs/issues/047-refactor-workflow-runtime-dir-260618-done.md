# 调整 Workflow 运行目录边界

| 字段 | 内容 |
| --- | --- |
| 编号 | 047 |
| 类型 | refactor |
| 状态 | done |
| 时间 | 2026-06-18 |

## 背景

新增 `waterfall` workflow 后，阶段产物和 loop 过程记录仍写入 `.storyc/waterfall/` 或 `.storyc/runs/`。这会让不同 workflow 的临时运行目录混在 `storyc` 命名下，不利于后续按 workflow 隔离产物。

## 目标

- 保持 `storyc` workflow 默认使用 `.storyc`。
- 让 `waterfall` workflow 使用 `.waterfall` 作为阶段产物、loop 过程记录和 Agent 执行记录根目录。
- 公共 loop 仍保持默认兼容，不影响既有 `storyc` 流程。

## 实现内容

- 为 `loop.GoalContext` 和 `loop.EvaluationContext` 增加 `RuntimeDir`。
- `loop.Engine` 的 `runs/` 与 `agent_records/` 改为写入当前 workflow 运行目录。
- `waterfall` 阶段产物目录从 `.storyc/waterfall/stageX/` 调整为 `.waterfall/stageX/`。
- 更新 waterfall 上游产物引用、设计文档和测试期望。

## 修改文件清单

- `src/core/loop/goal.go`
- `src/core/loop/evaluation.go`
- `src/core/loop/engine.go`
- `src/core/loop/engine_test.go`
- `src/core/loop/docs/DESIGN.md`
- `src/core/cmd/app_test.go`
- `src/core/workflow/waterfall/docs/DESIGN.md`
- `src/core/workflow/waterfall/stages/common/run.go`
- `src/core/workflow/waterfall/stages/stage2/stage.go`
- `src/core/workflow/waterfall/stages/stage3/stage.go`
- `src/core/workflow/waterfall/stages/stage4/stage.go`
- `src/core/workflow/waterfall/stages/stage5/stage.go`
- `src/core/workflow/waterfall/stages/stage6/stage.go`

## 验证结果

```text
GOCACHE=/tmp/storyc-go-build-cache go test ./... ✅
```
