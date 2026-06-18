# 重构 storyc 故事结构阶段

| 字段 | 内容 |
| --- | --- |
| 编号 | 053 |
| 类型 | refactor |
| 状态 | done |
| 时间 | 2026-06-18 |

## 背景

storyc 原流程为 Stage 1 材料包、Stage 2 蓝图、Stage 3 事件图。新增故事结构手法后，结构选择、张力曲线和信息揭示计划不适合混入蓝图阶段，需要成为蓝图之前的独立创作决策层。

## 目标

- 新增 Stage 2 Story Structure Plan。
- 将原蓝图阶段后移为 Stage 3。
- 将原事件图阶段后移为 Stage 4。
- 让 CLI 的 storyc 阶段列表和展示名从 workflow 自适应读取。
- 同步更新 README、DESIGN 和 rules 文档。

## 实现内容

- 新增 `.storyc/stage2/structure/story_structure_plan.md` 作为故事结构规划稳定产物。
- Stage 3 蓝图生成继承 Stage 2 结构规划，并继续以 Stage 1 材料包为事实来源。
- Stage 4 事件图读取 Stage 3 蓝图，输出 `.storyc/stage4/events/event_groups.json`。
- storyc workflow 暴露 `StageIDs()` 和 `StageDisplayNames()`，CLI 不再硬编码 storyc 阶段数量。
- 重命名并补充长期规则：Stage 2 故事结构、Stage 3 蓝图、Stage 4 事件图。

## 修改文件清单

- `README.md`
- `rules/`
- `src/core/cmd/`
- `src/core/workflow/storyc/`
- `src/core/workflow/waterfall/control_flow.go`

## 验证结果

- `env GOCACHE=/tmp/storyc-go-build go test ./...` 通过。
- `env GOCACHE=/tmp/storyc-go-build ./build.sh` 通过。
