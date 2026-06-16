# 重构 Loop Decision 角色与 Stage 2 蓝图提示

| 字段 | 内容 |
| --- | --- |
| 编号 | 030 |
| 类型 | refactor |
| 状态 | done |
| 时间 | 2026-06-16 |

## 背景

公共 Loop 原实现允许在未配置 `DecisionAgent` 时直接用 Evaluation `RESULT` 推导循环动作，导致生成、验证、循环决策三个 Agent 角色边界不清。Stage 2 蓝图生成也需要把开发者给出的蓝图样式作为 Agent prompt 参考，而不是新增代码结构定义。

## 目标

- 让 Loop Decision 成为每轮必经 Agent 角色。
- 未配置独立 `DecisionAgent` 时，复用主 Agent 执行 Loop Decision Prompt。
- 修订轮 Goal Prompt 带入上一轮验证问题，避免重复从零生成。
- 将 Stage 2 蓝图样式作为 prompt 参考，并在 Evaluation 中检查格式。
- 保持现有核心结构体不新增蓝图契约。

## 实现内容

- `Engine.runDecision` 改为每轮调用 Loop Decision Prompt，Evaluation `RESULT` 只作为决策输入。
- 第二轮及后续 Goal Prompt 增加循环修订上下文，包含上一轮 Evaluation、Decision、目标产物路径和生成输出摘要。
- 更新 Loop 设计文档，明确生成、验证、Loop Decision 三角色边界。
- Stage 2 Goal Prompt 增加蓝图样式参考，Evaluation Prompt 增加蓝图格式检查项。
- 新增 Stage 2 prompt 测试，并更新 Stage 1/2/3 编排测试以覆盖 Loop Decision 必经步骤。

## 修改文件清单

- `src/core/loop/engine.go`
- `src/core/loop/engine_test.go`
- `src/core/loop/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage1/orchestrator_test.go`
- `src/core/workflow/storyc/stages/stage2/goal.go`
- `src/core/workflow/storyc/stages/stage2/evaluation.go`
- `src/core/workflow/storyc/stages/stage2/orchestrator_test.go`
- `src/core/workflow/storyc/stages/stage2/prompt_test.go`
- `src/core/workflow/storyc/stages/stage2/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage3/orchestrator_test.go`

## 验证结果

```bash
env GOCACHE=/tmp/storyc-go-cache go test ./...
env GOCACHE=/tmp/storyc-go-cache ./build.sh
./bin/storyc --help
git diff --check
```

验证通过。
