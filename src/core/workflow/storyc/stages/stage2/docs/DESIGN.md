# Stage 2 设计

## 目标

Stage 2 负责基于 Stage 1 Story Material Pack 生成 Story Structure Plan。

它决定故事如何被组织，包括主结构、辅助结构镜头、张力曲线、信息揭示计划和结构缺口。它不生成 Narrative Blueprint 事件文档，也不生成事件节点或代码。

## 输入

Agent 按 prompt 读取：

```text
.storyc/stage1/material_pack/story_material_pack.json
.storyc/stage1/material_pack/story_material_pack.yaml
.storyc/stage1/material_pack/characters/
.storyc/stage1/material_pack/world/
.storyc/stage1/material_pack/events/
.storyc/stage1/material_pack/events/event_timeline.md
.storyc/stage1/material_pack/evidence/evidence_index.json
```

## 执行流程

```text
Agent 按 prompt 读取 Stage 1 稳定材料包
  ↓
选择主结构与辅助结构镜头
  ↓
映射素材到结构阶段并识别缺口
  ↓
写入 story_structure_plan.md
  ↓
Stage2 Evaluation 输出 RESULT
```

## Agent 输出

生成 Agent 必须写入：

```text
.storyc/stage2/structure/story_structure_plan.md
```

文档必须包含：

- 结构选择
- 核心前提
- 主结构映射
- 扩展结构镜头
- 张力曲线
- 信息揭示计划
- 结构缺口与开放问题
- 给蓝图阶段的约束

## 稳定产物

```text
.storyc/stage2/structure/story_structure_plan.md
```

## 边界约束

- Stage 2 只生成故事结构规划，不生成蓝图事件、事件节点或代码。
- Stage 2 使用 Markdown 文档表达结构规划，不新增复杂结构体约束。
- Stage 2 Agent 只能以 Stage 1 稳定材料包作为事实来源。
- 结构理论只用于组织故事，不得虚构 Stage 1 材料中不存在的事实。
- 业务规则写入 `goal.go` 和 `evaluation.go` 的自然语言 Prompt。
