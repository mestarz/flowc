# Storyc Workflow 设计

## 1. 设计目标

`core/workflow/storyc` 是 flowc 内置 storyc workflow 的固定剧情生成流程编排层。

它定义控制流概念，并把多个 Stage 组合为一个可由 CLI 启动的 workflow。CLI 不直接调用 Stage，Stage 只负责各自的业务产物。

## 2. 控制流

控制流由 `ControlFlow` 表示：

```text
id      控制流标识
stages  按顺序执行的 Stage 列表
```

当前默认控制流：

```text
workflow_id: storyc

stage1 material pack
  ↓
stage2 story structure
  ↓
stage3 blueprint
  ↓
stage4 event draft
```

## 3. 输入

```text
flowc --workflow storyc --source <source...>
flowc --workflow storyc --start-stage stage2
flowc --workflow storyc --start-stage stage3
flowc --workflow storyc --start-stage stage4
```

`source` 传入 Stage 1。Stage 1 对原始输入类型不做限制，但会整理为 `characters/`、`world/` 与 `events/` Markdown 材料文档。Stage 2 读取 Stage 1 文档型材料包生成故事结构规划，Stage 3 读取 Stage 2 结构规划和 Stage 1 材料生成蓝图，Stage 4 读取 Stage 3 蓝图生成事件图。

Stage 3 的蓝图目标由 workflow 内置：

```text
基于 Stage 1 Story Material Pack 和 Stage 2 Story Structure Plan 生成完整 Narrative Blueprint。
```

## 4. 执行边界

workflow 负责：

- 创建各阶段 Request。
- 为每个 Stage 按名称创建 Agent。
- 串行执行 Stage 1、Stage 2、Stage 3、Stage 4。
- 支持从 `stage1`、`stage2`、`stage3`、`stage4` 中任一阶段开始执行。
- 为一次 flowc 程序执行生成共享 `run_id`，并传递给所有 Stage 和 Agent。
- 返回最终事件草稿路径。

Stage 负责：

- 生成和验证本阶段业务产物。
- 维护 `.storyc/stageX/` 产物目录。
- 通过 `core/loop.Engine` 执行单阶段循环。

workflow 不解析 Stage 产物内容，不跨阶段改写业务数据结构。

## 5. 续跑边界

`Request.StartStage` 和 CLI `--start-stage` 用于选择控制流开始阶段。

```text
start_stage 为空或 stage1  从 Stage 1 开始，必须提供 source
start_stage 为 stage2      从 Stage 2 开始，由 Agent 按 prompt 读取已有 .storyc/stage1/material_pack/ 稳定材料产物
start_stage 为 stage3      从 Stage 3 开始，读取已有 .storyc/stage2/structure/story_structure_plan.md 和 Stage 1 稳定材料产物
start_stage 为 stage4      从 Stage 4 开始，读取已有 .storyc/stage3/blueprints/ 产物
```

续跑只改变 workflow 的阶段调度起点，不修改 Stage 产物结构。各阶段的上游材料由 Agent 按 prompt 读取，缺失时在本阶段执行结果中暴露。

## 6. 目录边界

源码目录：

```text
src/core/workflow/storyc/
  control_flow.go
  stages/stage1/
  stages/stage2/
  stages/stage3/
  stages/stage4/
```

产物目录保持不变。storyc workflow 显式使用 `.storyc/`，不依赖公共默认 `.flowc/`：

```text
.storyc/stage1/
.storyc/stage2/
.storyc/stage3/
.storyc/stage4/
.storyc/runs/
.storyc/agent_records/<run_id>/
```

`.storyc/agent_records/<run_id>/` 存放同一次程序执行中各 Agent 写入的简短 Markdown 执行记录。记录文件用于追溯执行上下文，不替代正式产物，不参与业务材料解析。
