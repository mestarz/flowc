# Stage 1 输出定义

## 方向

Stage 1 输出文档型 Story Material Pack。

原始输入不限制文件类型；整理后的稳定产物只输出 Markdown 材料文档。当前稳定分类只有 `characters` 与 `world`。

## 中间产物

```text
.storyc/stage1/chunks/
  manifest.json
  chunk_001/
    sources.json
    chunk_material_pack.json
    evidence_index.json
    coverage_report.md
```

`manifest.json` 记录 chunk 切分结果：

```text
maxLinesPerChunk       1000
maxTokensPerChunk      32000
splitFileTokenLimit    64000
```

切分原则：

- 多个小文件可合并为一个 chunk。
- 尽量不拆单个文件。
- 单文件超过 1000 行但未超过 64K 估算 token 时，单独作为一个 chunk。
- 单文件估算超过 64K token 时，按行段拆分。

## Agent JSON

Chunk Agent 写入：

```text
.storyc/stage1/chunks/chunk_001/chunk_material_pack.json
```

Merge Agent 写入：

```text
.storyc/stage1/agent/story_material_pack.json
```

JSON 顶层结构：

```json
{
  "project": "storyc",
  "sources": [],
  "documents": [],
  "openQuestions": [],
  "confirmedDecisions": [],
  "metadata": {}
}
```

`documents` 元素：

```json
{
  "category": "characters",
  "name": "艾伦",
  "fileName": "艾伦.md",
  "content": "# 艾伦\n\n## 第一幕目标\n\n...",
  "evidence": []
}
```

约束：

- `category` 只能是 `characters` 或 `world`。
- `content` 必须是完整 Markdown 文档，以一级标题开头。
- 非 characters/world 的输入只能作为 evidence 来源，不生成最终材料文档。

## 稳定产物

```text
.storyc/stage1/material_pack/
  README.md
  manifest.json
  story_material_pack.json
  story_material_pack.yaml
  source_map.json
  validation_report.md
  conflict_report.md
  characters/
    *.md
  world/
    *.md
  evidence/
    evidence_index.json
    coverage_report.md

.storyc/stage1/questions/open_questions.json
.storyc/stage1/decisions/confirmed_decisions.json
.storyc/stage1/decisions/decision_log.md
```

`conflict_report.md` 仅保留兼容入口；文档型材料包的冲突内容应沉淀进 `characters/`、`world/` 或 `open_questions.json`。
