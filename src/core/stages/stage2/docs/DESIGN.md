# Stage 2：Narrative Blueprint 生成设计

## 目标

Stage 2 负责将 Stage 1 生成的 **Story Material Pack / SMP** 转换为大粒度剧情蓝图。每个蓝图文件代表一个 **大粒度事件 / 剧情阶段**，后续 Stage 3 会将一个蓝图文件拆分成多个可运行事件节点。

Stage 2 不生成具体事件节点、不写正文细节、不导出代码。它只负责确定剧情阶段、阶段目标、证据依据、分支出口和蓝图之间的连接关系。

---

## 输入

```text
.storyc/stage1/material_pack/story_material_pack.yaml
.storyc/stage1/material_pack/source_map.json
.storyc/stage1/decisions/confirmed_decisions.json
用户指定的主线目标或分支目标
```

输入中的 SMP 是 Stage 2 的主要依据。旧 Lua、旧草稿如果存在，也只能通过 SMP 的 `legacyFacts` 或 `sourceRefs` 间接参与，不直接作为权威输入。

---

## Agent 选择

CLI 默认使用本地基线 Agent：

```text
storyc stage2 主线目标
```

需要调用本机 Codex CLI 时，使用全局参数：

```text
storyc --agent codex stage2 主线目标
```

CLI 会将 Agent 任务状态输出到 stderr，例如 blueprint/reasoning-review 的开始、完成、失败和耗时；stdout 保留最终产物路径，便于脚本读取。

Agent 的职责是执行任务并写入 Orchestrator 指定的输出目录。Orchestrator 只约束目录和 JSON 格式，不指定文件名或文件数量；Agent 可按任务需要拆成多个文件。Orchestrator 不把 Agent 最后一条回复当作业务数据，只从输出目录读取 Agent 写入的蓝图和审查中间产物，再生成派生图、报告和问题队列。

现阶段所有会写入输出目录的 Agent 调用串行执行，一次只运行一个 Agent，后续再优化并发。

---

## 配置

Stage 2 的可配置参数定义在：

```text
src/core/stages/stage2/config.go
```

当前配置项：

```text
BlueprintsDir  # 蓝图文件目录，默认 blueprints
QuestionsDir   # 问题队列目录，默认 questions
DecisionsDir   # 决策日志目录，默认 decisions
```

配置通过修改 `DefaultConfig` 变量并重新编译生效；运行时不读取外部 config.yaml，也不通过 Request 传入配置。

---

## 输出

```text
.storyc/stage2/blueprints/
  001_xxx.yaml
  002_xxx.yaml

.storyc/stage2/mainline_blueprint.yaml
.storyc/stage2/blueprint_graph.json
.storyc/stage2/evidence_report.md
.storyc/stage2/reasoning_validation_report.md
.storyc/stage2/questions/open_questions.json
```

每个蓝图文件代表一个阶段，结构示例：

```yaml
id: BP_002_public_trial
title: 公开净化审判
type: major_event
entry:
  from:
    - BP_001_rescue_message
purpose: 玩家第一次正面面对教会净化话术
coreConflict: 救人、保契约、对抗教会解释权
mustReveal:
  - 薇蕾塔已被教会控制
mustNotReveal:
  - 女巫体系完整真相
inputs:
  requiredFacts:
    - fact_church_public_logic
    - fact_violetta_not_helpless
exits:
  - id: full_success
    to: BP_003_after_rescue_contract
    meaning: 薇蕾塔获救且契约主动权保住
  - id: partial_success
    to: BP_004_church_seizes_assets
    meaning: 薇蕾塔获救但仓库被封存
  - id: fail
    to: BP_004_church_seizes_assets
    meaning: 教会取得舆论优势
```

---

## 蓝图连接规则

Stage 2 的蓝图是 **单进多出**。

每个蓝图文件应有一个明确入口：

```text
entry.from
```

并允许多个出口：

```text
exits[]
```

出口必须说明：

```text
出口 id
目标蓝图
剧情意义
成功 / 失败 / 部分成功条件
是否阻塞后续主线
```

所有连接关系汇总到：

```text
blueprint_graph.json
```

用于 Stage 3 拆分事件节点。

---

## 核心流程

### 1. 提取主干蓝图

从 SMP 中提取主线阶段，生成最小可闭合的主干蓝图链。

目标是先形成：

```text
起点 → 核心冲突 → 转折 → 阶段收束
```

此时只生成必要阶段，不扩写支线。

---

### 2. 证据验证

对每个蓝图检查其依据是否来自 SMP。

验证内容：

```text
阶段目标是否有事实依据
角色行为是否符合 coreGoal / mustNot
揭露内容是否来自 canonFacts
是否使用了 legacyFacts 作为主依据
```

无证据或证据不足的蓝图必须标记为 `needs_confirmation`。

---

### 3. 扩写分支蓝图 & 补充缺失故事蓝图

在主干成立后，扩写分支出口和补充缺失阶段。

补充类型包括：

```text
失败补偿阶段
调查阶段
谈判阶段
关系推进阶段
信息揭露阶段
阶段收束
```

扩写必须遵守：

```text
不改变 SMP 中的核心设定
不提前揭露 mustNotReveal
不让角色违反 mustNot
每个新增蓝图都必须连接到 blueprint_graph
```

---

### 4. 推理链条验证

检查蓝图之间的因果链是否成立。

验证内容：

```text
玩家为什么进入下一个阶段
成功和失败是否都有后果
分支是否能回流或形成有效收束
信息揭露顺序是否合理
是否存在缺失阶段
是否存在无意义出口
```

无法验证的因果链进入 grill-to 问题队列。

---

## Grill-to 逻辑

当系统无法判断蓝图、出口、阶段目的或因果关系时，生成问题：

```text
问题
推荐答案
理由
影响的蓝图文件
相关证据链
阻塞的后续步骤
```

一次只问开发者一个问题。回答后写入：

```text
.storyc/stage2/decisions/confirmed_decisions.json
.storyc/stage2/decisions/decision_log.md
```

---

## 完成标准

Stage 2 完成后应满足：

```text
主干蓝图链成立
每个蓝图单进多出
每个出口有目标和剧情意义
每个蓝图有 SMP 证据链
无证据内容被标记或澄清
推理链条通过验证
blueprint_graph.json 可供 Stage 3 拆分事件节点
```
