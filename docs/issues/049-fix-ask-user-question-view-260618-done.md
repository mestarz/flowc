# 优化 ask_user 问题视图

| 字段 | 内容 |
| --- | --- |
| 编号 | 049 |
| 类型 | fix |
| 状态 | done |
| 时间 | 2026-06-18 |

## 背景

ask_user 当前可能输出“沿用 Stage 3”“继续 Stage 4”这类内部流程表述，开发者无法直接感知问题所属场景、卡住原因和实际决策点。

## 目标

- ask_user 的 QUESTION 保持 500 字以内，并展示完整但精炼的问题视图。
- ask_user 的建议答案避免内部阶段编号，说明推荐方案的主要优点和代价。
- 将该约束沉淀到项目规则和 loop 设计文档。

## 实现内容

- 收紧 Loop Decision prompt 中的 ask_user 文案约束。
- 收紧 AskUser Evaluation policy 与瀑布阶段 Evaluation prompt。
- 新增 ask_user 问题视图项目规则。
- 更新 loop 设计文档。
- 增加单元测试锁定用户可感知的问题视图要求。

## 修改文件清单

- `src/core/loop/loop.go`
- `src/core/loop/engine.go`
- `src/core/workflow/waterfall/stages/common/evaluation.go`
- `src/core/loop/loop_test.go`
- `src/core/loop/docs/DESIGN.md`
- `rules/ask-user-question-view.md`
- `docs/issues/049-fix-ask-user-question-view-260618-done.md`

## 验证结果

- `cd src && go test ./core/loop ./core/workflow/waterfall/stages/common` 通过。
