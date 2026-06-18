# Stage 3 输出定义

## 方向

Stage 3 输出 Narrative Blueprint 文档。

蓝图不是 JSON 图结构，也不是 Stage 4 的事件节点清单。蓝图描述剧情的大方向：有哪些大事件、每个大事件覆盖什么范围、哪些角色或势力参与、必须出现和不能出现的内容、成功与失败会导致什么后续结果。

Stage 3 的输出用于给 Stage 4 拆分事件节点提供核心参考。一个蓝图事件可以在 Stage 4 中拆成多个小事件节点。

## Agent 文档

Goal Agent 应输出蓝图文档，不输出 JSON。

当前稳定产物路径：

```text
.storyc/stage3/blueprints/narrative_blueprint.md
```

蓝图生成必须先读取 Stage 2 `story_structure_plan.md`，继承主结构、辅助结构镜头、张力曲线和信息揭示计划；再以 Stage 1 `events/` 故事设定为主轴，同时读取 `characters/` 校准角色性格和人物背景，读取 `world/` 校准世界规则和事件背景。若存在 `events/event_timeline.md`，应优先读取它来判断事件必然先后、可并行/可错开关系和顺序待确认项。`events/` 为空时，可以从 characters/world 中的相关剧情、关键经历和已发生冲突抽象蓝图，但不能猜测 events 目录下存在同名文件。

## 蓝图事件

每个蓝图事件描述一个大范围剧情事件。

参考写法：

```yaml
id: BP_002_public_trial
title: 公开净化审判
type: major_event

entry:
  from:
    - BP_001_rescue_message
  condition: 玩家已收到薇蕾塔求救信息

scope:
  summary: 玩家第一次正面面对教会净化话术，并尝试救出薇蕾塔。
  scale: 单场大型冲突
  location: 教会公开审判场
  participants:
    required:
      - 玩家
      - 薇蕾塔
      - 教会审判者
    optional:
      - 围观民众
      - 仓库相关势力

purpose: 玩家第一次正面面对教会净化话术
coreConflict: 救人、保契约、对抗教会解释权

structureRole:
  mainStructureStage: 第二幕前半
  dramaticFunction: 正面冲突升级
  tensionRole: 从公开压迫推向代价选择
  revealPolicy: 揭示教会话术，不揭示女巫体系完整真相

mustReveal:
  - 薇蕾塔已被教会控制
  - 教会会用公开审判夺取叙事解释权

mustNotReveal:
  - 女巫体系完整真相
  - 薇蕾塔契约的全部机制

mustHappen:
  - 玩家必须面对一次公开选择
  - 教会必须制造舆论压力
  - 薇蕾塔必须表现出并非普通求救者

mustNotHappen:
  - 不能直接杀死薇蕾塔
  - 不能让玩家完全掌握女巫真相
  - 不能跳过教会的公开压迫

inputs:
  requiredFacts:
    - fact_church_public_logic
    - fact_violetta_not_helpless

successCriteria:
  full_success:
    meaning: 薇蕾塔获救且契约主动权保住
    leadsTo:
      - BP_003_after_rescue_contract
  partial_success:
    meaning: 薇蕾塔获救但仓库被封存
    leadsTo:
      - BP_004_church_seizes_assets
  fail:
    meaning: 教会取得舆论优势
    leadsTo:
      - BP_004_church_seizes_assets

failureBranches:
  - id: public_opinion_lost
    cause: 玩家在公开审判中被教会压制
    consequence: 后续行动受到民众和教会双重限制
  - id: contract_compromised
    cause: 玩家救人但没能保护契约主动权
    consequence: 薇蕾塔后续行动受限

stage4Guidance:
  eventNodeScale: 可拆成多个事件节点
  suggestedNodes:
    - 抵达审判现场
    - 教会公开指控
    - 玩家选择介入方式
    - 薇蕾塔状态反转
    - 审判结果分流
  branchingFocus:
    - 救援是否成功
    - 契约主动权是否保住
    - 教会舆论是否占优

evidence:
  - source: .storyc/stage1/material_pack/characters/薇蕾塔.md
    note: 薇蕾塔不是普通求救者
```

## 内容约束

- `id` 用于标识蓝图事件，建议使用 `BP_数字_短语`。
- `title` 是蓝图事件名称。
- `type` 表示蓝图事件类型，例如 `major_event`、`transition`、`climax`。
- `entry.from` 描述前置蓝图事件。
- `entry.timeline` 应继承 Stage 1 `events/event_timeline.md` 中可证明的时间关系；可并行或可错开的事件应标为 floating 或写清插入条件。
- `scope` 描述这个大事件覆盖的剧情范围，不写成具体事件节点。
- `purpose` 描述该蓝图在主线中的叙事功能。
- `coreConflict` 描述该大事件的核心冲突。
- `structureRole` 描述该事件继承的结构阶段、戏剧功能、张力作用和信息揭示策略。
- `mustReveal` 描述必须揭示的信息。
- `mustNotReveal` 描述不能提前揭示的信息。
- `mustHappen` 描述该大事件中必须发生的过程。
- `mustNotHappen` 描述该大事件中禁止发生的过程。
- `successCriteria` 描述成功、部分成功、失败分别会导致什么。
- `failureBranches` 专门描述失败走向，不只写一个出口。
- `stage4Guidance` 为 Stage 4 拆分事件节点提供参考，不直接生成 Stage 4 事件。
- `evidence` 必须追溯到 Stage 1 稳定材料产物。

## 检查边界

输出格式不依赖 Go 结构体约束。

Stage 3 Evaluation 需要检查：

- 蓝图是否描述大事件范围，而不是细碎事件节点。
- 成功、部分成功、失败走向是否清晰。
- 必须出现和不能出现的内容是否明确。
- Stage 4 拆分指导是否可执行。
- 关键结论是否能回到 Stage 1 材料中找到证据。
- 蓝图之间的前后关系是否符合剧情逻辑。
- 若存在 Stage 1 `events/event_timeline.md`，是否尊重其中的必然先后关系，并保留可浮动事件的插入空间。
