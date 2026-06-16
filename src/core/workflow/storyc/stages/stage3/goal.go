package stage3

import (
	"fmt"
	"strings"

	"storyc/core/loop"
)

// EventGraphGoal 定义 Stage 3 的唯一生成目标。
type EventGraphGoal struct {
	Blueprints []Blueprint
	Graph      BlueprintGraph
}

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
	builder.WriteString("输出目录：")
	builder.WriteString(ctx.OutputDir)
	builder.WriteString("\n产物路径：")
	builder.WriteString(ctx.Artifact.Path)
	builder.WriteString("\n\n输入摘要：\n")
	builder.WriteString(fmt.Sprintf("- blueprints: %d\n", len(g.Blueprints)))
	builder.WriteString(fmt.Sprintf("- graphNodes: %d\n", len(g.Graph.Nodes)))
	builder.WriteString(fmt.Sprintf("- graphEdges: %d\n", len(g.Graph.Edges)))
	return builder.String()
}
