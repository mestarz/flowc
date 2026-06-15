# Stage 3：Graph & Event Draft 生成设计

## 目标

Stage 3 负责将 Stage 2 生成的 **Narrative Blueprint** 编译成可浏览的剧情图和事件节点草稿。Stage 2 中每个蓝图文件代表一个大粒度事件/阶段；Stage 3 会把每个蓝图拆分成多个更细的事件节点，并形成多分支结构。

Stage 3 不重新读取 Stage 1 材料，不直接读取原始文档，也不直接参考旧 Lua。
**Stage 2 产物是 Stage 3 的唯一输入。**

---

## 输入

```text
.storyc/stage2/blueprints/*.yaml
.storyc/stage2/mainline_blueprint.yaml
.storyc/stage2/blueprint_graph.json
.storyc/stage2/evidence_report.md
.storyc/stage2/reasoning_validation_report.md
.storyc/stage2/decisions/confirmed_decisions.json
```

其中蓝图可能包含：

```text
阶段目标
核心冲突
入口
多个出口
成功影响
失败影响
部分成功影响
角色表现要求
必须揭露信息
禁止提前揭露信息
证据链
```

---

## Agent 选择

CLI 默认使用本地基线 Agent：

```text
storyc stage3
```

需要调用本机 Codex CLI 时，使用全局参数：

```text
storyc --agent codex stage3
```

CLI 会将 Agent 任务状态输出到 stderr，例如 event-split/event-review 的开始、完成、失败和耗时；stdout 保留最终产物路径，便于脚本读取。

Agent 的职责是执行任务并写入 Orchestrator 指定的输出目录。Orchestrator 只约束目录和 JSON 格式，不指定文件名或文件数量；Agent 可按任务需要拆成多个文件。Orchestrator 不把 Agent 最后一条回复当作业务数据，只从输出目录读取 Agent 写入的事件和审查中间产物，再生成图视图、报告和问题队列。

现阶段所有会写入输出目录的 Agent 调用串行执行，一次只运行一个 Agent，后续再优化并发。

---

## 配置

Stage 3 的可配置参数定义在：

```text
src/core/stages/stage3/config.go
```

当前配置项：

```text
GraphDir       # 可浏览图目录，默认 graph
EventsDir      # 事件草稿根目录，默认 events
EventFilesDir  # 单事件 YAML 子目录，默认 events
ReviewDir      # 审查报告目录，默认 review
QuestionsDir   # 问题队列目录，默认 questions
DecisionsDir   # 决策日志目录，默认 decisions
```

配置通过修改 `DefaultConfig` 变量并重新编译生效；运行时不读取外部 config.yaml，也不通过 Request 传入配置。

---

## 输出

```text
.storyc/stage3/graph/
  graph_view.json

.storyc/stage3/events/
  event_drafts.json
  events/*.yaml

.storyc/stage3/review/
  validation_report.md
  branch_evidence_report.md

.storyc/stage3/questions/
  open_questions.json

.storyc/stage3/decisions/
  confirmed_decisions.json
  decision_log.md
```

---

## 核心原则

Stage 3 的职责是“节点化”和“图形化”，不能修改 Stage 2 的核心剧情结论。

允许做：

```text
把一个蓝图拆成多个事件节点
把蓝图出口拆成多分支
补充节点之间的过渡
生成事件摘要、目标、玩家问题
生成额外人物事件
生成可浏览剧情图
```

不允许做：

```text
改变蓝图阶段目标
改变蓝图出口含义
新增会影响主分支的核心事件
绕过 Stage 2 证据链
提前揭露 Stage 2 禁止揭露的信息
```

---

## 蓝图到节点的拆分规则

每个蓝图文件通常拆成：

```text
入口节点
冲突展开节点
玩家决策节点
结果分歧节点
出口衔接节点
```

如果 Stage 2 蓝图包含多个出口，例如：

```text
full_success
partial_success
fail
```

Stage 3 应拆成对应多分支：

```text
BP_002_public_trial
  ├─ E_002_01_trial_opening
  ├─ E_002_02_argument_choice
  ├─ E_002_03_full_success
  ├─ E_002_04_partial_success
  └─ E_002_05_fail
```

每个结果节点必须继承 Stage 2 中对应出口的 `meaning` 和 `to`。

---

## 核心流程

### 1. 核心分支拆分 Agent

根据单个蓝图文件和 `blueprint_graph.json`，拆分主事件节点。

输出：

```text
事件节点列表
节点顺序
分支结构
节点入口
节点出口
玩家问题
成功/失败/部分成功节点
```

该 Agent 只处理主干和必要分支，不生成额外人物小事件。

---

### 2. 验证 Agent

验证拆分结果是否忠实于 Stage 2 蓝图。

检查内容：

```text
是否保留蓝图阶段目标
是否保留每个出口含义
是否存在缺失出口
是否新增了影响主分支的剧情
是否提前揭露 forbidden 信息
节点之间因果是否连续
```

发现问题后输出修正建议；无法判断的问题进入 grill-to。

---

### 3. 额外事件扩展 Agent

在主分支通过验证后，生成不影响主分支的额外事件。

用途：

```text
突出人物特点
补充回忆
展示关系变化
增加氛围
补充世界细节
提供非关键调查片段
```

限制：

```text
不能改变主分支出口
不能改变蓝图结论
不能成为主线必经条件
不能提供关键证据的唯一来源
```

额外事件应标记：

```yaml
optional: true
impact: flavor
affectsMainBranch: false
```

---

### 4. 分支证据验证

对所有主分支和额外事件进行证据链验证。

验证内容：

```text
每个主分支是否能追溯到 Stage 2 蓝图出口
每个事件是否继承蓝图证据链
额外事件是否只使用蓝图允许的人物和信息
新增内容是否为合理展开，而不是新设定
```

证据不足时标记为：

```text
needs_confirmation
```

并生成 grill-to 问题。

---

## Grill-to 逻辑

当拆分、分支、额外事件或证据链无法判断时，生成问题：

```text
问题
推荐答案
理由
影响的事件节点
对应蓝图文件
相关证据链
阻塞内容
```

一次只问开发者一个问题。回答后写入 Stage 3 decisions，并更新事件草稿。

---

## 完成标准

Stage 3 完成后应满足：

```text
每个 Stage 2 蓝图至少生成一个可浏览事件节点组
每个蓝图出口都有对应分支
主分支节点不改变 Stage 2 结论
额外事件不影响主分支
所有事件可追溯到 Stage 2 蓝图
graph_view.json 可用于浏览
event_drafts.json 可供 Export Adapter 使用
```
