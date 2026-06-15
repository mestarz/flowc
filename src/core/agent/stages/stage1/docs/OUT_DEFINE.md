# Stage 1 输出格式设计：Markdown Story Material Pack

## 1. 输出目标

Stage 1 的输出应以 **可读 Markdown 文档** 为主，方便开发者审查、修改和版本管理。
它不是剧情蓝图，也不是事件节点，而是经过拆分 Agent、审查 Agent、冲突解决 Agent 和 grill-to 澄清后形成的 **故事材料知识库**。

Stage 1 输出目录统一写入：

```text
.storyc/stage1/material_pack/
```

---

## 2. 推荐目录结构

```text
.storyc/stage1/material_pack/
  README.md
  manifest.json

  角色定义/
    index.md
    npc_violetta.md
    npc_osmond.md
    npc_marian.md

  故事背景/
    index.md
    world_overview.md
    church.md
    witches.md
    winter_town.md

  历史事件/
    index.md
    timeline.md
    event_merchant_death.md
    event_church_expansion.md

  剧情发展/
    index.md
    main_conflicts.md
    potential_storylines.md
    unresolved_plot_threads.md

  阵营与势力/
    index.md
    church.md
    merchants_guild.md
    local_nobles.md

  地点与场景/
    index.md
    winter_town.md
    church_square.md
    merchant_warehouse.md

  世界规则/
    index.md
    magic_rules.md
    faith_and_purification.md
    social_rules.md

  关系网络/
    index.md
    character_relationships.md
    faction_relationships.md

  主题与风格/
    index.md
    themes.md
    tone.md
    writing_constraints.md

  冲突与疑问/
    index.md
    conflicts.md
    open_questions.md
    resolved_decisions.md

  证据链/
    source_map.md
    evidence_index.json
```

---

## 3. README.md

`README.md` 是材料包入口，说明本次 Stage 1 的整理范围。

```md
# Story Material Pack

## 项目概述

本材料包由 Stage 1 自动整理生成，用于记录当前故事世界中已确认的角色、背景、历史、冲突、世界规则和待确认问题。

## 生成范围

- 输入材料数量：
- 已处理 chunk 数量：
- 已确认角色数量：
- 已确认阵营数量：
- 已发现冲突数量：
- 已解决问题数量：
- 待开发者确认问题数量：

## 使用说明

本材料包是 Stage 2 生成 Narrative Blueprint 的唯一输入来源之一。
Stage 2 不应直接读取原始输入材料，而应优先读取本目录中的 Markdown 文档和证据链索引。
```

---

## 4. manifest.json

虽然主输出是 Markdown，但建议保留一个机器可读索引。

```json
{
  "schemaVersion": 1,
  "packId": "story_material_pack",
  "generatedAt": "2026-06-15T00:00:00Z",
  "directories": {
    "characters": "角色定义/",
    "background": "故事背景/",
    "history": "历史事件/",
    "plot": "剧情发展/",
    "factions": "阵营与势力/",
    "locations": "地点与场景/",
    "worldRules": "世界规则/",
    "relationships": "关系网络/",
    "themes": "主题与风格/",
    "questions": "冲突与疑问/"
  },
  "stage2EntryFiles": [
    "角色定义/index.md",
    "故事背景/index.md",
    "剧情发展/main_conflicts.md",
    "冲突与疑问/conflicts.md",
    "冲突与疑问/resolved_decisions.md"
  ]
}
```

---

## 5. 角色定义文档格式

示例：`角色定义/npc_violetta.md`

```md
# 薇蕾塔·罗森

## 基本信息

- ID：npc_violetta
- 名称：薇蕾塔·罗森
- 别名：薇蕾塔、商会未亡人
- 类型：主要角色
- 所属阵营：商会

## 核心定位

薇蕾塔是商会未亡人，也是商会契约和财产控制权的关键持有人。她不是普通求救者，而是以交易、契约和政治筹码与主角建立关系。

## 核心目标

守住商会契约与财产控制权，并避免被教会以净化、封存、代管的名义抹除权利。

## 行为倾向

- 克制
- 礼貌
- 有交易感
- 不轻易示弱
- 会用契约、账目、货物和代价表达立场

## 禁止写法

- 不能写成被救后无条件依附主角
- 不能写成只会哭诉求救的人
- 第一幕不能直接掌握魔法真相

## 未解决问题

- 她第一次实体出场是否一定在公开净化审判现场？
- 她是否知道丈夫死亡和魔法素材有关？

## 证据链

| 结论 | 来源 | 行号 | 置信度 |
|---|---|---:|---|
| 薇蕾塔不能被写成普通求救者 | sources/characters/薇蕾塔.md | 12-18 | high |
| 她与商会控制权强相关 | sources/notes/薇蕾塔线.md | 4-9 | high |
```

---

## 6. 故事背景文档格式

示例：`故事背景/church.md`

```md
# 教会

## 背景定位

教会是当前故事中的重要权威势力。它表面上以净化、封存、代管为行动理由，实际涉及对异常素材、魔法风险和边境资源流通的控制。

## 公开逻辑

- 净化污染
- 封存危险物
- 代管可疑财产
- 维护民众秩序

## 深层逻辑

教会争夺商会相关资源，不只是为了金币，而是为了掌握魔法素材的流通权和解释权。

## 禁止写法

- 不能写成单纯贪财的低级反派
- 不能让其行动完全没有宗教或秩序理由
- 不能过早公开全部真实目的

## 相关角色

- 奥斯蒙德
- 玛丽安
- 薇蕾塔

## 证据链

| 结论 | 来源 | 行号 | 置信度 |
|---|---|---:|---|
| 教会公开理由是净化、封存、代管 | sources/world/教会.md | 8-15 | high |
| 教会深层目标涉及魔法素材流通 | sources/notes/商会线.md | 20-28 | medium |
```

---

## 7. 历史事件文档格式

示例：`历史事件/event_merchant_death.md`

```md
# 薇蕾塔丈夫之死

## 事件概述

薇蕾塔丈夫的死亡是商会线的重要历史事件，可能与异常货物、污染症状或魔法素材有关。

## 已确认内容

- 该事件影响薇蕾塔当前处境
- 该事件与商会财产继承和教会介入有关

## 未确认内容

- 死因是否在第一幕揭露
- 薇蕾塔本人知道多少
- 教会是否直接参与
- 该事件是否与女巫线直接相连

## 对后续剧情的影响

该事件可以作为后续调查线索，但 Stage 1 不决定其具体剧情展开。

## 证据链

| 结论 | 来源 | 行号 | 置信度 |
|---|---|---:|---|
| 丈夫之死影响商会继承 | sources/characters/薇蕾塔.md | 25-31 | high |
| 死因可能与异常货物有关 | sources/notes/灰血货箱.md | 2-9 | medium |
```

---

## 8. 剧情发展文档格式

示例：`剧情发展/main_conflicts.md`

```md
# 主要剧情冲突

## 冲突 1：契约权利 vs 教会净化权威

### 描述

薇蕾塔代表商会契约和私人财产权，教会代表净化、封存和代管权威。双方冲突不只是财产争夺，而是解释权和资源控制权的争夺。

### 相关角色

- 薇蕾塔
- 奥斯蒙德
- 玛丽安
- 主角

### 相关背景

- 商会财产
- 魔法素材流通
- 教会净化权威

### 可发展方向

- 公开审判
- 仓库封存
- 货物调查
- 契约谈判

### 注意

本文件只描述剧情冲突，不生成具体剧情阶段。具体蓝图由 Stage 2 生成。

## 冲突 2：魔法真相 vs 普通信仰秩序

### 描述

第一幕中，普通人无法完整理解魔法真相，教会则掌握部分解释权。玩家需要在未知中行动。
```

---

## 9. 冲突与疑问文档格式

示例：`冲突与疑问/conflicts.md`

```md
# 冲突报告

## 冲突 1：薇蕾塔是否能自由求助

### 冲突描述

旧草稿中，薇蕾塔似乎可以主动向主角求助。
但角色设定中，她已经被教会控制，不应像普通求助者一样自由行动。

### 涉及材料

| 来源 | 内容 | 可信度 |
|---|---|---|
| old_lua/F1_violetta_help.lua | 薇蕾塔主动求助 | legacy |
| characters/薇蕾塔.md | 她被教会压制和控制 | canon |

### 推荐解决

以角色设定为准。
可以改为：薇蕾塔通过货单、口信或残余伙计间接求助，第一次实体出场放在公开净化审判现场。

### 状态

resolved

### 最终决策

薇蕾塔第一次实体出场在公开净化审判现场；此前只通过货单和口信间接出现。
```

---

## 10. open_questions.md

```md
# 待澄清问题

## 问题 1：薇蕾塔丈夫之死是否在第一幕揭露？

### 推荐答案

建议第一幕只暗示，不完全揭露。

### 理由

这可以保留后续调查空间，同时避免第一幕过早解释魔法素材和女巫体系。

### 影响范围

- 历史事件/薇蕾塔丈夫之死
- 剧情发展/主要剧情冲突
- 后续 Stage 2 蓝图生成

### 状态

pending
```

---

## 11. resolved_decisions.md

```md
# 已确认决策

## 决策 1：薇蕾塔第一次实体出场

### 原问题

薇蕾塔第一次真正出现在玩家面前时，应该处于什么状态？

### 用户回答

接受公开净化审判现场，但审判现场不能完整谈判，真正谈判放在救出后。

### 最终记录

薇蕾塔第一次实体出场在公开净化审判现场；F1 通过货单和口信间接出现；正式交易谈判放在救出后。

### 写入位置

- 角色定义/npc_violetta.md
- 剧情发展/main_conflicts.md
- 冲突与疑问/conflicts.md
```

---

## 12. 证据链格式

`证据链/source_map.md` 用于集中追溯。

```md
# 证据链索引

| ID | 结论 | 来源 | 行号 | 置信度 | 使用位置 |
|---|---|---|---:|---|---|
| fact_violetta_not_helpless | 薇蕾塔不能被写成普通求救者 | sources/characters/薇蕾塔.md | 12-18 | high | 角色定义/npc_violetta.md |
| fact_church_public_logic | 教会公开理由是净化、封存、代管 | sources/world/教会.md | 8-15 | high | 故事背景/church.md |
```

同时保留机器可读版本：

```text
证据链/evidence_index.json
```

---

## 13. 输出设计原则

Stage 1 输出应遵守：

```text
Markdown 给人读
JSON 给程序索引
每个结论必须有证据链
每个冲突必须有状态
每个用户回答必须进入 resolved_decisions.md
旧材料必须标记为 legacy
Stage 1 不直接生成 Stage 2 蓝图
```

最终 Stage 2 应从这些文件读取：

```text
角色定义/
故事背景/
历史事件/
剧情发展/
阵营与势力/
地点与场景/
世界规则/
关系网络/
主题与风格/
冲突与疑问/
证据链/
```
