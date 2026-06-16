# Storyc Workflow 设计

## 1. 设计目标

`core/workflow/storyc` 是 storyc 固定剧情生成流程的编排层。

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
stage2 blueprint
  ↓
stage3 event draft
```

## 3. 输入

```text
storyc --workflow storyc --source <source...>
```

`source` 传入 Stage 1。Stage 1 对原始输入类型不做限制，但会整理为 `characters/` 与 `world/` Markdown 材料文档。Stage 2 读取 Stage 1 文档型材料包，Stage 3 读取 Stage 2 产物。

Stage 2 的蓝图目标由 workflow 内置：

```text
基于 Stage 1 Story Material Pack 生成完整 Narrative Blueprint。
```

## 4. 执行边界

workflow 负责：

- 创建各阶段 Request。
- 为每个 Stage 按名称创建 Agent。
- 串行执行 Stage 1、Stage 2、Stage 3。
- 返回最终事件草稿路径。

Stage 负责：

- 生成和验证本阶段业务产物。
- 维护 `.storyc/stageX/` 产物目录。
- 通过 `core/loop.Engine` 执行单阶段循环。

workflow 不解析 Stage 产物内容，不跨阶段改写业务数据结构。

## 5. 目录边界

源码目录：

```text
src/core/workflow/storyc/
  control_flow.go
  stages/stage1/
  stages/stage2/
  stages/stage3/
```

产物目录保持不变：

```text
.storyc/stage1/
.storyc/stage2/
.storyc/stage3/
.storyc/runs/
```
