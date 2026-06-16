package stage1

import (
	"fmt"
	"strings"

	"storyc/core/loop"
)

// MaterialPackGoal 定义 Stage 1 的唯一生成目标。
type MaterialPackGoal struct {
	Sources []SourceInfo
}

func (g MaterialPackGoal) Name() string {
	return "Stage 1 Story Material Pack"
}

func (g MaterialPackGoal) BuildPrompt(ctx loop.GoalContext) string {
	var builder strings.Builder
	builder.WriteString("你是 Stage 1 材料整理 Agent。请读取输入源，生成 Story Material Pack。\n\n")
	builder.WriteString("输出要求：\n")
	builder.WriteString("- 只向输出目录写入 story_material_pack.json。\n")
	builder.WriteString("- JSON 必须符合 Stage 1 StoryMaterialPack 结构。\n")
	builder.WriteString("- 所有事实、角色、阵营、地点、规则、主题和问题都必须保留 evidence。\n")
	builder.WriteString("- 不生成 Stage 2 蓝图、Stage 3 事件或代码。\n")
	builder.WriteString("- 无法确认的内容写入 openQuestions，不要伪造结论。\n\n")
	builder.WriteString(storyMaterialPackSchemaPrompt())
	builder.WriteByte('\n')
	builder.WriteString("输出目录：")
	builder.WriteString(ctx.OutputDir)
	builder.WriteString("\n产物路径：")
	builder.WriteString(ctx.Artifact.Path)
	builder.WriteString("\n\n输入源：\n")
	for _, source := range g.Sources {
		builder.WriteString(fmt.Sprintf("- %s: %s\n", source.ID, source.Path))
	}
	return builder.String()
}
