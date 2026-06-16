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
	builder.WriteString("蓝图风格参考：\n")
	builder.WriteString("以下样式只用于指导蓝图粒度和字段含义，不是 Go 结构定义；最终仍写入 blueprint_output.json。\n")
	builder.WriteString("参考中的 entry.purpose 在 JSON 输出中写入顶层 purpose 字段，以兼容当前产物读取。\n\n")
	builder.WriteString("```yaml\n")
	builder.WriteString("id: BP_002_public_trial\n")
	builder.WriteString("title: 公开净化审判\n")
	builder.WriteString("type: major_event\n")
	builder.WriteString("entry:\n")
	builder.WriteString("  from:\n")
	builder.WriteString("    - BP_001_rescue_message\n")
	builder.WriteString("  purpose: 玩家第一次正面面对教会净化话术\n")
	builder.WriteString("coreConflict: 救人、保契约、对抗教会解释权\n")
	builder.WriteString("mustReveal:\n")
	builder.WriteString("  - 薇蕾塔已被教会控制\n")
	builder.WriteString("mustNotReveal:\n")
	builder.WriteString("  - 女巫体系完整真相\n")
	builder.WriteString("inputs:\n")
	builder.WriteString("  requiredFacts:\n")
	builder.WriteString("    - fact_church_public_logic\n")
	builder.WriteString("    - fact_violetta_not_helpless\n")
	builder.WriteString("exits:\n")
	builder.WriteString("  - id: full_success\n")
	builder.WriteString("    to: BP_003_after_rescue_contract\n")
	builder.WriteString("    meaning: 薇蕾塔获救且契约主动权保住\n")
	builder.WriteString("  - id: partial_success\n")
	builder.WriteString("    to: BP_004_church_seizes_assets\n")
	builder.WriteString("    meaning: 薇蕾塔获救但仓库被封存\n")
	builder.WriteString("  - id: fail\n")
	builder.WriteString("    to: BP_004_church_seizes_assets\n")
	builder.WriteString("    meaning: 教会取得舆论优势\n")
	builder.WriteString("```\n\n")
	builder.WriteString("格式要求：\n")
	builder.WriteString("- id 使用 BP_数字_短语，短语使用英文 snake_case。\n")
	builder.WriteString("- title/type/purpose/coreConflict 必须直指当前蓝图的叙事功能。\n")
	builder.WriteString("- entry.from 只放前置蓝图 ID；起点蓝图可为空数组。\n")
	builder.WriteString("- mustReveal/mustNotReveal 只写本蓝图必须揭示或必须保留的信息。\n")
	builder.WriteString("- inputs.requiredFacts 写支撑本蓝图成立的材料事实或文档锚点 ID。\n")
	builder.WriteString("- exits 至少包含一个可继续推进主线的出口，每个出口必须有 id/to/meaning。\n\n")
	builder.WriteString("输出目录：")
	builder.WriteString(ctx.OutputDir)
	builder.WriteString("\n产物路径：")
	builder.WriteString(ctx.Artifact.Path)
	builder.WriteString("\n\n材料摘要：\n")
	builder.WriteString(fmt.Sprintf("- documents: %d\n", len(g.Pack.Documents)))
	builder.WriteString(fmt.Sprintf("- confirmedDecisions: %d\n", len(g.Pack.ConfirmedDecisions)))
	builder.WriteString("\n请优先读取 Stage 1 稳定材料文档：\n")
	builder.WriteString("- .storyc/stage1/material_pack/characters/\n")
	builder.WriteString("- .storyc/stage1/material_pack/world/\n")
	builder.WriteString("- .storyc/stage1/material_pack/evidence/evidence_index.json\n\n")
	builder.WriteString("文档索引：\n")
	for _, document := range g.Pack.Documents {
		builder.WriteString(fmt.Sprintf("- %s/%s：%s\n", document.Category, document.FileName, document.Name))
	}
	return builder.String()
}
