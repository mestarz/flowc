# Waterfall Workflow 设计

## 1. 设计目标

`core/workflow/waterfall` 是基于瀑布模型的编码流程编排层。

它把一次编码需求拆成固定阶段串行推进，每个阶段通过 `core/loop.Engine` 生成和审查本阶段产物。workflow 只负责编排阶段，不解析或改写阶段产物内容。

## 2. 控制流

默认控制流：

```text
workflow_id: waterfall

stage1 requirements
  ↓
stage2 design
  ↓
stage3 task plan
  ↓
stage4 implementation
  ↓
stage5 verification
  ↓
stage6 delivery
```

阶段 ID 在 workflow 内部唯一。不同 workflow 可以复用 `stage1`、`stage2` 等阶段编号，唯一性由 `workflow_id + stage_id` 共同确定。

## 3. 输入

```text
storyc --workflow waterfall --source <source...>
storyc --workflow waterfall --start-stage stage2
storyc --workflow waterfall --start-stage stage6
```

`source` 传入 Stage 1，表示开发者需求说明或相关输入文件路径。续跑时可从 `stage2` 到 `stage6` 任一阶段开始，阶段 Agent 按 prompt 读取既有上游产物。

## 4. 阶段产物

产物目录：

```text
.waterfall/stage1/requirements/requirements.md
.waterfall/stage2/design/design.md
.waterfall/stage3/task_plan/task_plan.md
.waterfall/stage4/implementation/implementation.md
.waterfall/stage5/verification/verification.md
.waterfall/stage6/delivery/delivery.md
```

Stage 6 的 `delivery.md` 是 workflow 最终产物。

loop 过程记录和 Agent 执行记录同样归入 `.waterfall/`：

```text
.waterfall/runs/
.waterfall/agent_records/<run_id>/
```

## 5. 执行边界

workflow 负责：

- 创建各阶段 Request。
- 为每个 Stage 按名称创建 Agent。
- 串行执行 Stage 1 到 Stage 6。
- 支持从任一阶段开始执行。
- 为一次程序执行生成共享 `run_id`，并传递给所有 Stage 和 Agent。
- 返回最终交付说明路径。

Stage 负责：

- 生成和验证本阶段 Markdown 产物。
- 维护 `.waterfall/stageX/` 产物目录。
- 通过 `core/loop.Engine` 执行单阶段循环。

workflow 不解析 Stage 产物内容，不跨阶段改写业务数据结构。
