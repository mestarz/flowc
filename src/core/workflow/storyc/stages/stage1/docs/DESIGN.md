# Stage 1 设计

## 目标

Stage 1 负责把原始故事材料整理为 Story Material Pack。

当前阶段只定义三类核心边界：

```text
goal.go        # 生成 Story Material Pack 的目标 Prompt
evaluation.go  # 审查 Story Material Pack 的验证 Prompt
loop.go        # Stage 1 workflow 标识和循环决策辅助
```

具体循环执行由 `core/loop.Engine` 负责。

## 输入

Stage 1 由 `flowc --workflow storyc --source <source...>` 控制流启动。

`source` 可以是文件或目录。目录输入会递归展开，并跳过 `.flowc`、`.storyc`、`.git`。

## 执行流程

```text
收集输入源并估算行数/token
  ↓
写入 .storyc/stage1/sources.json
  ↓
按 chunk 切分输入
  ↓
并行处理每个 chunk，各自调用 loop.Engine
  ↓
Chunk Agent 写入 chunk_material_pack.json
  ↓
写入 chunk evidence_index 与 coverage_report
  ↓
Merge Agent 合并 chunk 产物
  ↓
Stage1 Merge Agent 写入 story_material_pack.json
  ↓
生成稳定 Stage 1 产物
```

Stage 1 会尽量保持文件完整性。多个小文件合并到单个 chunk；单文件超过 1000 行但未超过 64K 估算 token 时不强拆；只有单文件估算超过 64K token 时才按行段拆分。

Chunk 阶段可以并行执行。每个 chunk 使用独立 Agent、独立输出目录和独立 WorkflowID，避免产物写入冲突。单个 chunk 出错不会立即取消其他正在执行的 chunk；Stage 1 会等待已启动的 chunk 完成后汇总错误。只有所有 chunk 都生成有效产物后，Merge Agent 才串行读取 chunk 产物，统一做去重、冲突识别和最终材料包汇总。

## 运行记录

Loop Engine 写入：

```text
.storyc/runs/stage1_material_pack_chunk_001/round_001/
  goal.md
  draft.md
  evaluation.md
  loop_decision.md
  agent_raw_output.txt

.storyc/runs/stage1_material_pack/round_001/
  goal.md
  draft.md
  evaluation.md
  loop_decision.md
  agent_raw_output.txt
```

## Agent 输出

生成 Agent 必须写入：

```text
.storyc/stage1/chunks/chunk_001/chunk_material_pack.json
.storyc/stage1/agent/story_material_pack.json
```

JSON 结构使用文档型 `StoryMaterialPack`。顶层核心字段：

```text
project
sources
documents
openQuestions
confirmedDecisions
metadata
```

`documents` 只输出三类：

```text
characters
world
events
```

原始输入不限制文件类型，但最终材料包只生成 Markdown 材料文档。非 characters/world/events 的输入只能作为证据来源，不生成最终分类目录。

Evaluation 输出 Markdown，并保留最小机器标记：

```text
RESULT: pass
RESULT: needs_revision
RESULT: ask_user
RESULT: failed
```

## 稳定产物

```text
.storyc/stage1/chunks/manifest.json
.storyc/stage1/chunks/chunk_001/sources.json
.storyc/stage1/chunks/chunk_001/chunk_material_pack.json
.storyc/stage1/chunks/chunk_001/evidence_index.json
.storyc/stage1/chunks/chunk_001/coverage_report.md
.storyc/stage1/material_pack/story_material_pack.json
.storyc/stage1/material_pack/story_material_pack.yaml
.storyc/stage1/material_pack/source_map.json
.storyc/stage1/material_pack/validation_report.md
.storyc/stage1/material_pack/README.md
.storyc/stage1/material_pack/manifest.json
.storyc/stage1/material_pack/characters/*.md
.storyc/stage1/material_pack/world/*.md
.storyc/stage1/material_pack/events/*.md
.storyc/stage1/material_pack/evidence/evidence_index.json
.storyc/stage1/material_pack/evidence/coverage_report.md
.storyc/stage1/questions/open_questions.json
.storyc/stage1/decisions/confirmed_decisions.json
.storyc/stage1/decisions/decision_log.md
```

Markdown 材料包目录继续作为 Stage 2 的主要阅读入口，并作为 Stage 3 蓝图生成的事实来源。

## 边界约束

- Stage 1 只生成材料包，不生成蓝图、事件节点或代码。
- Stage 1 chunk 阶段可并行执行，单个 chunk 失败不取消其他 chunk，merge 阶段必须在所有 chunk 成功后串行执行。
- 业务规则写入 `goal.go` 和 `evaluation.go` 的自然语言 Prompt。
- 稳定结构体保留在 `types.go`。
- 读写最终产物的必要 IO 保留在 `orchestrator.go` 和 `write.go`。
