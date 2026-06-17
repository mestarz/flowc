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
	builder.WriteString("- JSON 必须包含 events 和 questions。\n")
	builder.WriteString("- 每个 event 必须包含 id/blueprintId/title/type/summary/playerQuestion/exits/status/evidence。\n")
	builder.WriteString("- 不修改 Stage 2 蓝图，不生成代码。\n")
	builder.WriteString("- 额外事件不得破坏主分支。\n\n")
	builder.WriteString("读取要求：\n")
	builder.WriteString("- 自行读取 .storyc/stage2/blueprints/narrative_blueprint.md，先获得蓝图总览和事件索引。\n")
	builder.WriteString("- 自行读取 .storyc/stage2/blueprints/events/ 下的每个蓝图事件 Markdown 文档。\n")
	builder.WriteString("- narrative_blueprint.md 不是唯一蓝图正文来源；每个事件的详细约束以 events/ 下的独立事件文档为准。\n")
	builder.WriteString("- 不读取旧版 .storyc/stage2/mainline_blueprint.yaml、.storyc/stage2/blueprint_graph.json 或 .storyc/stage2/decisions/。\n")
	builder.WriteString("- 每个蓝图事件文档应拆成一个自闭环事件组，事件组可以是单入单出或单入多出。\n")
	builder.WriteString("- 先按蓝图事件文档的大事件范围、entry、成功/失败走向拆分事件节点，再补充玩家问题、分支出口、失败走向和 evidence。\n\n")
	builder.WriteString("输出目录：")
	builder.WriteString(ctx.OutputDir)
	builder.WriteString("\n产物路径：")
	builder.WriteString(ctx.Artifact.Path)
	return builder.String()
}
