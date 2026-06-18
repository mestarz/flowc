# Core Agent Loop 设计

## 1. 设计目标

`core/loop` 用来抽象所有 Stage 都会用到的公共执行逻辑：

```text
目标 Goal
  ↓
执行 Agent
  ↓
产物 Draft
  ↓
验证 Evaluation
  ↓
循环决策 Loop
  ↓
继续生成 / 重新生成 / 询问开发者 / 完成
```

每次 Agent 执行的 prompt 都会包含当前 `run_id`、`workflow_id`、Agent 角色和执行记录文件路径。Agent 在完成任务前需要写入一份简短 Markdown 执行记录，便于后续 Agent 追溯同一次程序执行中的上下文。

Stage1、Stage2、Stage3 不应该各自实现一套生成、审查、循环逻辑，而是只提供自己的目标描述、输入材料、输出目录和提示词约束。

---

## 2. 目录职责

```text
core/
  agent/
    agent.go

  loop/
    engine.go
    goal.go
    evaluation.go
    loop.go
```

### agent

`agent` 只负责执行任务。

它不知道 Stage，不知道 Pass，也不知道业务含义。

```go
type Agent interface {
	Run(ctx context.Context, req TaskRequest) (*TaskResult, error)
	Status(ctx context.Context, req StatusRequest) (*AgentStatus, error)
}
```

### goal.go

`goal.go` 描述一次循环要完成的目标。

Goal 的核心职责是生成自然语言 Prompt，而不是承载复杂业务结构。

它需要说明：

```text
本轮要做什么
可使用哪些输入
输出写到哪里
有哪些约束和禁止项
完成标准是什么
```

建议接口：

```go
type Goal interface {
	Name() string
	BuildPrompt(ctx GoalContext) string
}
```

Goal 由业务层实现，Loop Engine 只负责执行，不关心具体领域或产物类型。

例如：

```text
请基于当前输入材料生成目标产物。

要求：
- 保持与已有内容一致
- 不引入未经支持的新事实
- 保留证据来源
- 遵循当前工程目录结构
- 所有输出写入指定产物路径
- 产物格式必须符合目标阶段要求（Markdown、JSON、YAML 等）
- 引用文件时保留相对路径
- 重要结论需附带证据链或来源说明
- 不修改未授权的已有产物

工程信息：
- 工程目录：{{PROJECT_DIR}}
- 工作目录：{{WORK_DIR}}
- 输出目录：{{OUTPUT_DIR}}
- 本次程序执行 run_id：{{RUN_ID}}
- 当前 workflow_id：{{WORKFLOW_ID}}
- 当前 Agent 执行记录文件：{{AGENT_RECORD_PATH}}

产物要求：
- 产物路径：{{ARTIFACT_PATH}}
- 产物格式：{{ARTIFACT_FORMAT}}
- 产物名称：{{ARTIFACT_NAME}}

完成标准：
- 满足目标要求
- 产物写入正确目录
- 产物格式合法且可被后续阶段读取
- 保留必要证据链与来源信息
- 通过后续验证
```

执行记录路径由 Loop Engine 注入，默认位于：

```text
.flowc/agent_records/<run_id>/<workflow_id>_round_<NNN>_<role>.md
```

执行记录是追溯辅助材料，不替代正式阶段产物，也不作为业务素材来源。

因此，无论是材料整理、知识提取、蓝图生成、节点拆分还是代码生成，都可以通过实现不同 Goal 接入同一套循环机制。

---

## 3. evaluation.go

`evaluation.go` 负责定义验证逻辑。

验证不等于程序字段校验。
对于 LLM 语义判断，优先使用自然语言审查。

Evaluation 回答：

```text
产物是否满足 Goal？
证据链是否成立？
是否存在冲突、幻觉、遗漏？
是否需要重新生成？
是否需要向开发者提问？
```

建议接口：

```go
type Evaluation interface {
	Name() string
	BuildPrompt(ctx EvaluationContext) string
	Metrics() []ValidationMetric
}
```

Evaluation 可以调用验证 Agent。

例如对应 Goal 的验证 prompt：

```text
请审查当前产物是否满足 Goal 的目标要求。
检查输出内容是否完整、一致、可追溯，并符合 Goal 中定义的约束条件。
检查是否存在逻辑缺失、证据不足、过度推断、内部冲突或偏离目标的问题。
如果无法判断，请列出需要开发者澄清的问题。
```

输出建议使用 Markdown：

```text
## 审查结论

通过 / 需要修正 / 需要开发者澄清

## 发现的问题

## 冲突

## 建议修正

## 需要提问
```

只有当程序需要判断状态时，保留极小机器可读标记，例如：

```text
RESULT: pass
```

或：

```text
RESULT: needs_revision
```

不需要把完整审查结论 JSON 化。

---

## 4. loop.go

`loop.go` 负责判断循环是否继续。

它本质上是一个决策 Agent 或规则决策器。

输入：

```text
Goal 描述
当前产物
Evaluation 审查结果
历史轮次记录
开发者回答，若存在
```

输出：

```text
继续生成
重新生成
局部修正
进入开发者提问
完成
失败
```

建议决策结果只保留最小结构化字段：

```go
type LoopAction string

const (
	LoopActionContinue LoopAction = "continue"
	LoopActionRevise   LoopAction = "revise"
	LoopActionAskUser  LoopAction = "ask_user"
	LoopActionDone     LoopAction = "done"
	LoopActionFailed   LoopAction = "failed"
)
```

Loop Agent 的自然语言输出可以是：

```text
DECISION: ask_user

REASON:
当前冲突无法从证据链自动解决。旧草稿中角色主动求助，但角色定义显示她已被控制。

QUESTION:
薇蕾塔第一次实体出场是否应放在公开净化审判现场？

RECOMMENDED_ANSWER:
建议放在公开净化审判现场，前置事件只通过口信或货单间接出现她。
```

程序只解析 `DECISION`，其余内容作为 Markdown 保存。

---

## 5. engine.go

`engine.go` 是通用循环引擎。

它不关心具体 Stage，只负责执行：

```text
1. 准备运行目录
2. 调用 Goal 生成任务 prompt
3. 调用执行 Agent
4. 保存 draft
5. 调用 Evaluation Agent
6. 保存 review
7. 调用 Loop 决策
8. 如果决策为 continue 或 revise，则将最终执行目标（Goal）、当前执行产物（draft）、验证结果（review）、历史轮次记录以及修正建议重新组装为新的上下文，发送给第一个 Goal Agent 继续执行下一轮任务
9. 如果决策为 ask_user，则生成 grill-to 问题并等待开发者回答；开发者回答后，将问题、回答和历史上下文一并发送给 Goal Agent 继续执行
10. 如果决策为 done，则结束循环并输出最终产物
11. 如果决策为 failed，则记录失败原因并终止执行
```

推荐运行目录：

```text
.flowc/
  runs/
    {workflow_id}/
      round_001/
        goal.md
        draft.md
        evaluation.md
        loop_decision.md
        agent_raw_output.txt
      round_002/
```

其中：

```text
workflow_id
```

由上层业务自行定义，例如：

```text
material_extract
blueprint_generate
event_expand
custom_workflow
```

Loop Engine 不感知 Stage、Pass 或具体业务类型，只负责管理一次目标驱动的循环执行过程。

正式产物目录由调用方决定：

```text
output_dir
```

Loop Engine 只负责将运行过程记录到当前 workflow 运行目录的 `runs/` 下，不负责决定最终产物写入位置。默认运行目录是 `.flowc`，workflow 可以通过 `GoalContext.RuntimeDir` 覆盖，例如 `storyc` 使用 `.storyc`，`waterfall` 使用 `.waterfall`。

`runs/` 用于调试、审查、回放和问题定位，能够完整追踪每一轮 Goal、Draft、Evaluation 和 Loop Decision 的变化过程。

当前实现边界：

```text
Engine.Run(ctx, RunRequest)
```

由调用方提供：

```text
Goal
Evaluation
WorkflowID
GoalContext
Agent
EvaluationAgent（可选）
DecisionAgent（可选）
UserInputFunc（可选）
AskUser（可选）
```

执行 Agent 负责写入正式产物目录；Engine 负责写入每轮过程文件：

```text
goal.md
draft.md
evaluation.md
loop_decision.md
agent_raw_output.txt
```

Engine 会在 Goal、Evaluation、Loop Decision prompt 前统一加入 flowc 运行上下文，明确当前 Agent 由 flowc CLI 调度，当前 workflow 运行目录是程序输出与运行记录目录，不应被当作用户原始输入或业务素材目录。

Loop Decision 是必经步骤。Engine 每轮都会在 Evaluation 后调用 Loop Agent，由 Loop Agent 判断是否继续循环。

如果未提供单独的 `DecisionAgent`，Engine 会复用 `Agent` 执行 Loop Decision Prompt；这表示同一个底层 Agent 扮演第三个角色，而不是跳过第三个角色。

Loop Decision Agent 只负责判断下一步循环动作，不负责修复业务产物。它不得修改、创建或删除阶段产物，也不得重新读取业务文件做细节核对。如果审查结果需要修正，Loop Decision 应输出 `DECISION: revise`，由下一轮 Goal Agent 根据修订上下文执行修改。

Agent 执行错误属于 Loop 内可恢复问题，不直接中断流程：

```text
Goal Agent 执行失败       -> 写入 draft/evaluation/loop_decision，决策 revise，下一轮 Goal Agent 修复
Evaluation Agent 执行失败 -> 写入 evaluation/loop_decision，决策 revise，下一轮 Goal Agent 修复
Loop Decision Agent 失败  -> 写入 loop_decision，决策 revise，下一轮 Goal Agent 修复
```

这类错误会被转换为：

```text
RESULT: needs_revision
DECISION: revise
```

文件系统写入失败、配置缺失、开发者空回答、正式产物缺失或解析失败仍然是程序级错误，由调用方接收并暴露。

Evaluation 的 `RESULT` 标记只作为 Loop Agent 的输入材料：

```text
RESULT: pass            -> 验证意见为通过
RESULT: needs_revision  -> 验证意见为需要修正
RESULT: ask_user        -> 验证意见为需要开发者确认
RESULT: failed          -> 验证意见为失败
```

最终循环动作只以 Loop Agent 输出的 `DECISION` 为准。

如果决策为 `continue` 或 `revise`，且仍有剩余轮次，Engine 会在下一轮 Goal Prompt 前追加“循环修订上下文”：

```text
1. 明确当前不是首次执行，而是第 N 轮修订
2. 提醒 Agent 基于既有目标产物修正，不要当作全新任务重复生成
3. 写入目标产物路径
4. 写入上一轮 Loop Decision
5. 写入上一轮 Evaluation 原文，即审查发现的问题
6. 写入上一轮生成 Agent 输出摘要
7. 如有开发者回答，一并写入修订上下文
```

该上下文会和原始 Goal 一起传给第一个 Goal Agent，使修订轮同时看到“目标”和“检查发现的问题”。

如果决策为 `ask_user`，且调用方提供了 `UserInputFunc` 并仍有剩余轮次，Engine 会：

```text
1. 将 reason、question、recommended answer 交给 UserInputFunc
2. 等待开发者输入回答
3. 空回答是错误输入，Engine 会返回错误；CLI 实现会在返回 Engine 前重新询问开发者
4. 将非空回答写入下一轮 GoalContext.DeveloperAnswer
5. 将非空回答写入下一轮 Decision Prompt
6. 继续下一轮 loop
```

如果未提供 `UserInputFunc`，或已达到最大轮次，Engine 保持原行为：返回 `ask_user` 决策，由调用方自行处理。

如果 Evaluation 已明确返回 `RESULT: ask_user`，Engine 仍会先调用 Loop Agent。只有 Loop Agent 最终输出 `DECISION: ask_user` 时，Engine 才进入 `UserInputFunc`。

如果启用 `AskUser`，Engine 会在每次 Evaluation prompt 后追加人工澄清要求：

```text
存在疑问、冲突、不确定信息、证据不足、需求边界不清或无法自动确定的取舍时，必须返回 RESULT: ask_user，并提供 QUESTION 与 RECOMMENDED_ANSWER。QUESTION 必须控制在 500 字以内，展示当前场景、卡住原因和唯一决策点，不使用开发者无法感知的内部阶段编号表述。RECOMMENDED_ANSWER 必须给出可直接采用的建议，并说明主要优点和代价。
```

该模式用于需要开发者清理所有疑问的场景，避免 Agent 静默替开发者做取舍。Engine 会兼容 `QUESTION:`、`问题：`、`疑问：` 等常见标签；如果验证 Agent 只返回 ask_user 但未提供问题，Engine 会基于验证文本生成一个简短确认问题。CLI 展示时会从问题文本中提取 `<summary>...</summary>`，以 `[SUMMARY]` 形式放到 `ASK_USER` 标记行，并用 `[REASON]`、`[QUESTION]`、`[SUGGEST]` 分块展示正文。

---

## 6. 信息传递原则

Agent 之间优先通过 Markdown 文档进行协作和传递信息，保证开发者能够直接阅读、审查和修改中间产物。

推荐格式：

```text
draft.md
evaluation.md
decision.md
question.md
review.md
conflict_report.md
```

所有 Agent 输出默认写入对应阶段目录或当前 workflow 运行目录的 `runs/` 中，作为可追溯的工作记录。

不推荐将 Agent 的语义分析结果全部转换为复杂结构体，因为这会降低可读性，并增加 Prompt 与代码之间的耦合。

只有以下场景使用 JSON：

```text
程序需要索引文件列表
程序需要保存目录清单
程序需要维护图结构关系
程序需要记录稳定状态
程序需要供下一阶段自动读取
程序需要执行字段级校验
```

例如：

```text
manifest.json
evidence_index.json
blueprint_graph.json
event_graph.json
stage_status.json
```

其中：

```text
Markdown 面向开发者阅读与审查
JSON 面向程序索引与自动处理
```

LLM 审查、证据链分析、冲突判断、推理链验证、问题生成等内容应优先使用 Markdown 保存，避免丢失上下文信息。

---

## 7. 对 Stage1/2/3 的映射

### Stage1

```text
Goal:
拆分原始输入，提取故事要素和证据链。

Evaluation:
审查证据链、冲突、过度推断。

Loop:
通过则合并材料包；失败则修正；无法判断则 grill-to 开发者。
```

### Stage2

```text
Goal:
从故事材料包生成大粒度蓝图，形成单进多出的阶段文件。

Evaluation:
验证蓝图是否有证据、连接关系是否成立、推理链条是否合理。

Loop:
通过则输出蓝图图谱；缺失则扩写；冲突则提问。
```

### Stage3

```text
Goal:
从蓝图拆分事件节点和多分支图。

Evaluation:
验证是否忠实于 Stage2，是否每个出口都有节点，额外事件是否不影响主分支。

Loop:
通过则输出 graph/event draft；不通过则修正或提问。
```

---

## 8. 核心约束

1. Agent 是执行器，不是业务接口。
2. Pass / Stage 通过 Goal、Evaluation、Loop 注入业务含义。
3. 大量业务约束放入 prompt，不塞进结构体参数。
4. 中间产物优先 Markdown，方便开发者检查。
5. JSON 只用于程序化索引、状态判断和最终稳定输出。
6. 所有 round 输出写入当前 workflow 运行目录的 `runs/`，正式阶段产物写入对应 workflow 的阶段目录。
7. Loop 决策必须允许 `ask_user`，无法自动解决的问题进入 grill-to。
