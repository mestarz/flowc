# Stage 1：故事材料包生成设计

## 目标

Stage 1 负责将大量原始输入整理成结构化的 **Story Material Pack / SMP**。它只做设定理解、证据抽取、冲突识别与问题澄清，不生成剧情蓝图、节点或代码。

输入可以是人物文档、世界观、阵营设定、作者笔记、旧草稿、旧 Lua、聊天记录等。旧内容只作为材料，不是权威真相源。

---

## 相关文档

Stage 1 的最终 Markdown 材料包格式由同目录下的 `OUT_DEFINE.md` 规范。`DESIGN.md` 描述阶段流程、编排边界和产物职责；`OUT_DEFINE.md` 描述面向开发者和 Stage 2 的具体文件结构。

---

## 输入

Stage 1 支持输入文件或目录。

```text
storyc stage1 sources/characters.md sources/world/
```

当输入为目录时，Orchestrator 递归读取目录下的普通文件，并跳过 `.storyc/` 运行产物目录。

---

## Agent 选择

CLI 默认使用本地基线 Agent：

```text
storyc stage1 story/
```

需要调用本机 Codex CLI 时，使用全局参数：

```text
storyc --agent codex stage1 story/
```

CLI 会将 Agent 任务状态输出到 stderr，例如 split/review/conflict 的开始、完成、失败和耗时；stdout 保留最终产物路径，便于脚本读取。

Agent 的职责是执行任务并写入 Orchestrator 指定的输出目录。Orchestrator 只约束目录和 JSON 格式，不指定文件名或文件数量；Agent 可按任务需要拆成多个文件。Orchestrator 不把 Agent 最后一条回复当作业务数据，只从输出目录读取 JSON 文件，继续编排后续任务、合并结果并生成最终报告。

---

## 配置

Stage 1 的可配置参数定义在：

```text
src/core/stages/stage1/config.go
```

当前配置项：

```text
ChunkTargetTokens   # 常规 chunk 目标 token 上限，默认 12000，使用近似估算
ChunkTargetLines    # 常规 chunk 目标行数上限，默认 1000
MaxSingleFileTokens # 单文件保持完整的最大 token 上限，默认 64000
SkipDirs            # 目录输入时跳过的目录名，默认 .storyc
```

配置通过修改 `DefaultConfig` 变量并重新编译生效；运行时不读取外部 config.yaml，也不通过 Request 传入配置。

---

## 工作目录

所有中间产物写入当前执行命令目录下：

```text
.storyc/
  stage1/
    chunks/
    split/
    review/
    conflicts/
    questions/
    decisions/
    material_pack/
```

这样开发者可以随时检查、回放和识别每一步结果。

---

## Chunk 切分与执行策略

由于第一阶段输入可能很多，Orchestrator 先将原始输入切分为多个 chunk。

切分规则：

```text
优先将多个小文件打包到同一个 chunk
常规 chunk 尽量不超过 12000 token 或 1000 行
token 使用近似估算：非 ASCII 字符按 1 token，ASCII 按约 4 字符 1 token
单个文件超过常规上限时不拆分，整体进入一个 chunk
单个文件超过 64000 token 时，才按行切分为多个 chunk
chunk 使用 parts 保留每个原始片段的 source path、原始起止行号、chunk.text 内起止行号、hash、token 估计和行数
chunk 之间彼此独立；现阶段所有会写入输出目录的 Agent 调用串行执行，一次只运行一个 Agent，后续再优化并发
```

示例：

```text
.storyc/stage1/chunks/chunk_0001.json
.storyc/stage1/chunks/chunk_0002.json
```

每个 chunk 按顺序进入拆分 Agent；拆分 Agent 将结果写入 `.storyc/stage1/split/<chunk>/` 目录，最后由 Orchestrator 从该目录读取所有 JSON 并合并结果。

---

## 核心 Agent

Stage 1 涉及三类 Agent。

### 1. 拆分 Agent

负责处理原始 chunk，抽取候选材料，并给出证据链。

输出内容包括：

```text
角色
阵营
地点
世界规则
主题
人物目标
禁忌
候选事实
推断内容
未决问题线索
```

每条结果必须包含 evidence：

```json
{
  "text": "薇蕾塔不能被写成普通求救者",
  "source": "sources/characters/薇蕾塔.md",
  "lines": [12, 18],
  "confidence": "high"
}
```

Agent 输出进入结构化解析前允许做有限归一化：

```text
evidence 单对象 → evidence 数组
lines 单数字 → [line, line]
lines 单元素数组 → [line, line]
```

归一化只处理 JSON 形态差异，不补充缺失证据，不伪造事实。最终落盘的 SMP 中 `evidence` 必须统一为数组。

### 2. 审查 Agent

负责审查拆分 Agent 的输出和证据链。

审查内容：

```text
证据是否支持结论
是否存在过度推断
是否缺少来源
是否和其他材料冲突
是否需要降级为 inferred 或 legacy
```

审查结果写入：

```text
.storyc/stage1/review/
```

### 3. 冲突解决 Agent

负责尝试解决审查阶段发现的冲突。

处理逻辑：

```text
canon 文档优先于 legacy
用户最新回答优先于旧材料
无法确定时不强行解决
```

如果冲突 Agent 无法解决，则生成 grill-to 问题。

---

## Grill-to 澄清逻辑

无法自动解决的问题、冲突、疑问进入问题队列：

```text
.storyc/stage1/questions/open_questions.json
```

每个问题必须包含：

```text
问题
推荐答案
理由
影响范围
相关证据链
阻塞的后续字段
```

系统一次只问开发者一个问题。开发者回答后，Orchestrator 将回答转成 confirmed decision，并写入：

```text
.storyc/stage1/decisions/decision_log.md
.storyc/stage1/decisions/confirmed_decisions.json
```

---

## 最终输出

Stage 1 最终生成：

```text
.storyc/stage1/material_pack/README.md
.storyc/stage1/material_pack/manifest.json
.storyc/stage1/material_pack/角色定义/
.storyc/stage1/material_pack/故事背景/
.storyc/stage1/material_pack/历史事件/
.storyc/stage1/material_pack/剧情发展/
.storyc/stage1/material_pack/阵营与势力/
.storyc/stage1/material_pack/地点与场景/
.storyc/stage1/material_pack/世界规则/
.storyc/stage1/material_pack/关系网络/
.storyc/stage1/material_pack/主题与风格/
.storyc/stage1/material_pack/冲突与疑问/
.storyc/stage1/material_pack/证据链/source_map.md
.storyc/stage1/material_pack/证据链/evidence_index.json
.storyc/stage1/material_pack/story_material_pack.yaml
.storyc/stage1/material_pack/source_map.json
.storyc/stage1/material_pack/conflict_report.md
.storyc/stage1/material_pack/validation_report.md
```

Markdown 文档是开发者审查和 Stage 2 阅读的主材料包；`story_material_pack.yaml`、`source_map.json` 和 `证据链/evidence_index.json` 保留为机器可读索引。

SMP 包含：

```text
project
sources
characters
factions
locations
worldRules
themes
characterGoals
taboos
canonFacts
inferredFacts
legacyFacts
conflicts
openQuestions
confirmedDecisions
metadata
```

Stage 1 完成标准：

```text
所有事实有证据链
旧材料不会自动覆盖 canon
高风险冲突被解决或进入 grill-to
SMP 可作为 Stage 2 的输入
```
