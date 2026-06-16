package stage2

import (
	"fmt"
	"strings"

	"storyc/core/loop"
)

// BlueprintGoal 定义 Stage 2 的唯一生成目标。
type BlueprintGoal struct {
	Goal string
	Pack StoryMaterialPack
}

func (g BlueprintGoal) Name() string {
	return "Stage 2 Narrative Blueprint"
}

func (g BlueprintGoal) BuildPrompt(ctx loop.GoalContext) string {
	var builder strings.Builder
	builder.WriteString("你是 Stage 2 蓝图生成 Agent。请基于 Stage 1 Story Material Pack 生成大粒度 Narrative Blueprint。\n\n")
	builder.WriteString("主线目标：")
	builder.WriteString(g.Goal)
	builder.WriteString("\n\n输出要求：\n")
	builder.WriteString("- 只向输出目录写入 blueprint_output.json。\n")
	builder.WriteString("- JSON 必须包含 blueprints 和 questions。\n")
	builder.WriteString("- 每个 blueprint 必须包含 id/title/type/entry/purpose/coreConflict/inputs/exits/status/evidence。\n")
	builder.WriteString("- 只生成蓝图，不生成 Stage 3 事件节点或代码。\n")
	builder.WriteString("- 证据不足的问题写入 questions。\n\n")
	builder.WriteString("输出目录：")
	builder.WriteString(ctx.OutputDir)
	builder.WriteString("\n产物路径：")
	builder.WriteString(ctx.Artifact.Path)
	builder.WriteString("\n\n材料摘要：\n")
	builder.WriteString(fmt.Sprintf("- canonFacts: %d\n", len(g.Pack.CanonFacts)))
	builder.WriteString(fmt.Sprintf("- inferredFacts: %d\n", len(g.Pack.InferredFacts)))
	builder.WriteString(fmt.Sprintf("- legacyFacts: %d\n", len(g.Pack.LegacyFacts)))
	builder.WriteString(fmt.Sprintf("- confirmedDecisions: %d\n", len(g.Pack.ConfirmedDecisions)))
	return builder.String()
}
