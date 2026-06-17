package stage3

import (
	"strings"

	"storyc/core/loop"
)

// EventGraphGoal 定义 Stage 3 的唯一生成目标。
type EventGraphGoal struct{}

func (g EventGraphGoal) Name() string {
	return "Stage 3 Event Graph"
}

func (g EventGraphGoal) BuildPrompt(ctx loop.GoalContext) string {
	var builder strings.Builder
	builder.WriteString("你是 Stage 3 事件图生成 Agent。请基于 Stage 2 蓝图生成事件草稿和分支图节点。\n\n")
	builder.WriteString("输出要求：\n")
	builder.WriteString("- 只向输出目录写入 event_output.json。\n")
	builder.WriteString("- JSON 必须包含 eventGroups 和 questions。\n")
	builder.WriteString("- 每个 Stage 2 蓝图事件生成一个 eventGroup；eventGroup 是可导出到游戏事件文件的中间层，不是最终 Lua。\n")
	builder.WriteString("- 每个 eventGroup 必须包含 id/blueprintId/title/type/summary/entryNodeId/participants/nodes/randomBranches/status/evidence。\n")
	builder.WriteString("- 每个 node 必须包含 id/title/type/summary/playerQuestion/participants/slots/outcomes/status/evidence。\n")
	builder.WriteString("- 每个 node 的 outcomes 固定包含 greatSuccess、success、failure、greatFailure 四档；不适用的结果用 enabled=false 明确标记。\n")
	builder.WriteString("- outcomes 的 nextNodeId 表示走向哪个节点；必定推进的节点允许四档结果指向同一个 nextNodeId。\n")
	builder.WriteString("- 人物好感、忠诚、状态、资源、线索等变化先写入 effectText 文本，不要提前结构化为数值字段。\n")
	builder.WriteString("- slots 描述玩家可放置或必须放置的人物卡和检定要求，字段贴近后续 Lua cardslots，但不要输出 Lua。\n")
	builder.WriteString("- randomBranches 描述事件群内 2 到 3 个可随机插入的候选节点；候选节点仍必须出现在 nodes 中。\n")
	builder.WriteString("- 不修改 Stage 2 蓝图，不生成代码。\n")
	builder.WriteString("- 额外事件不得破坏主分支。\n\n")
	builder.WriteString("读取要求：\n")
	builder.WriteString("- 自行读取 .storyc/stage2/blueprints/narrative_blueprint.md，先获得蓝图总览和事件索引。\n")
	builder.WriteString("- 自行读取 .storyc/stage2/blueprints/events/ 下的每个蓝图事件 Markdown 文档。\n")
	builder.WriteString("- narrative_blueprint.md 不是唯一蓝图正文来源；每个事件的详细约束以 events/ 下的独立事件文档为准。\n")
	builder.WriteString("- 不读取旧版 .storyc/stage2/mainline_blueprint.yaml、.storyc/stage2/blueprint_graph.json 或 .storyc/stage2/decisions/。\n")
	builder.WriteString("- 每个蓝图事件文档应拆成一个自闭环事件组，事件组可以是单入单出或单入多出。\n")
	builder.WriteString("- 先按蓝图事件文档的大事件范围、entry、成功/失败走向拆分事件节点，再补充参与人物、卡槽、四档结果、随机候选分支和 evidence。\n\n")
	builder.WriteString("event_output.json 示例骨架：\n")
	builder.WriteString("{\n")
	builder.WriteString("  \"eventGroups\": [\n")
	builder.WriteString("    {\n")
	builder.WriteString("      \"id\": \"EG_BP_001_public_trial\",\n")
	builder.WriteString("      \"blueprintId\": \"BP_001_public_trial\",\n")
	builder.WriteString("      \"title\": \"公开审判事件群\",\n")
	builder.WriteString("      \"type\": \"major_event\",\n")
	builder.WriteString("      \"summary\": \"基于蓝图拆出的自闭环事件群。\",\n")
	builder.WriteString("      \"entryNodeId\": \"EV_BP_001_01_opening\",\n")
	builder.WriteString("      \"participants\": [{\"id\":\"npc_violetta\",\"name\":\"薇蕾塔\",\"role\":\"被审判者\",\"required\":true}],\n")
	builder.WriteString("      \"nodes\": [\n")
	builder.WriteString("        {\n")
	builder.WriteString("          \"id\": \"EV_BP_001_01_opening\",\n")
	builder.WriteString("          \"title\": \"审判开场\",\n")
	builder.WriteString("          \"type\": \"entry\",\n")
	builder.WriteString("          \"summary\": \"玩家进入审判现场。\",\n")
	builder.WriteString("          \"playerQuestion\": \"是否介入审判？\",\n")
	builder.WriteString("          \"participants\": [\"npc_violetta\"],\n")
	builder.WriteString("          \"slots\": [],\n")
	builder.WriteString("          \"outcomes\": {\n")
	builder.WriteString("            \"greatSuccess\": {\"enabled\":true,\"nextNodeId\":\"EV_BP_001_02_evidence\",\"effectText\":\"获得额外信任。\",\"branchMeaning\":\"强势介入\"},\n")
	builder.WriteString("            \"success\": {\"enabled\":true,\"nextNodeId\":\"EV_BP_001_02_evidence\",\"effectText\":\"正常推进。\",\"branchMeaning\":\"介入成功\"},\n")
	builder.WriteString("            \"failure\": {\"enabled\":true,\"nextNodeId\":\"EV_BP_001_02_evidence\",\"effectText\":\"教会开始怀疑玩家。\",\"branchMeaning\":\"带着代价推进\"},\n")
	builder.WriteString("            \"greatFailure\": {\"enabled\":false,\"nextNodeId\":\"\",\"effectText\":\"本节点不会大失败。\",\"branchMeaning\":\"\"}\n")
	builder.WriteString("          },\n")
	builder.WriteString("          \"optional\": false,\n")
	builder.WriteString("          \"impact\": \"建立主冲突\",\n")
	builder.WriteString("          \"status\": \"ready\",\n")
	builder.WriteString("          \"evidence\": []\n")
	builder.WriteString("        }\n")
	builder.WriteString("      ],\n")
	builder.WriteString("      \"randomBranches\": [{\"id\":\"RB_BP_001_witness_wavers\",\"nodeId\":\"EV_BP_001_R1_witness_wavers\",\"weight\":1,\"triggerText\":\"证人临阵退缩。\"}],\n")
	builder.WriteString("      \"successOutcomeText\": \"审判向玩家有利方向推进。\",\n")
	builder.WriteString("      \"failureOutcomeText\": \"审判仍推进，但留下信任或资源代价。\",\n")
	builder.WriteString("      \"status\": \"ready\",\n")
	builder.WriteString("      \"evidence\": [],\n")
	builder.WriteString("      \"affectsMainBranch\": true,\n")
	builder.WriteString("      \"sourceBlueprintPath\": \".storyc/stage2/blueprints/events/BP_001_public_trial.md\"\n")
	builder.WriteString("    }\n")
	builder.WriteString("  ],\n")
	builder.WriteString("  \"questions\": []\n")
	builder.WriteString("}\n\n")
	builder.WriteString("输出目录：")
	builder.WriteString(ctx.OutputDir)
	builder.WriteString("\n产物路径：")
	builder.WriteString(ctx.Artifact.Path)
	return builder.String()
}
