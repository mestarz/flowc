package stage1

import (
	"fmt"
	"strings"

	"storyc/core/loop"
)

// MaterialPackGoal 定义 Stage 1 的唯一生成目标。
type MaterialPackGoal struct {
	Chunk SourceChunk
}

type MaterialPackMergeGoal struct {
	Chunks []SourceChunk
}

func (g MaterialPackGoal) Name() string {
	return "Stage 1 Story Material Pack"
}

func (g MaterialPackGoal) BuildPrompt(ctx loop.GoalContext) string {
	var builder strings.Builder
	builder.WriteString("你是 Stage 1 材料整理 Agent。请读取本 chunk 输入源，生成局部 Story Material Pack。\n\n")
	builder.WriteString("输出要求：\n")
	builder.WriteString("- 只向输出目录写入 chunk_material_pack.json。\n")
	builder.WriteString("- JSON 必须符合 Stage 1 StoryMaterialPack 结构。\n")
	builder.WriteString("- 只整理 characters、world 和 events 三类 Markdown 文档。\n")
	builder.WriteString("- 原始输入不限制文件类型，但最终 documents 只能是 Markdown 材料文档。\n")
	builder.WriteString("- events 必须从原始材料中提取具体故事、剧情片段、关键经历和已发生冲突；即使这些内容写在人物或世界背景里，也要整理成 events 文档。\n")
	builder.WriteString("- events 文档要写清事件经过、参与者、背景、结果影响、后续线索和 evidence。\n")
	builder.WriteString("- 所有文档和问题都必须保留 evidence。\n")
	builder.WriteString("- 不生成 Stage 2 蓝图、Stage 3 事件或代码。\n")
	builder.WriteString("- 无法确认的内容写入 openQuestions，不要伪造结论。\n\n")
	builder.WriteString(storyMaterialPackSchemaPrompt())
	builder.WriteByte('\n')
	builder.WriteString("Chunk：")
	builder.WriteString(g.Chunk.ID)
	builder.WriteString("\n")
	builder.WriteString("输出目录：")
	builder.WriteString(ctx.OutputDir)
	builder.WriteString("\n产物路径：")
	builder.WriteString(ctx.Artifact.Path)
	builder.WriteString("\n\n输入源：\n")
	for _, source := range g.Chunk.Sources {
		builder.WriteString(fmt.Sprintf("- %s: %s", source.ID, source.Path))
		if source.StartLine > 0 && source.EndLine > 0 {
			builder.WriteString(fmt.Sprintf(" lines %d-%d", source.StartLine, source.EndLine))
		}
		builder.WriteString(fmt.Sprintf("，估算 token %d\n", source.EstimatedTokens))
	}
	return builder.String()
}

func (g MaterialPackMergeGoal) Name() string {
	return "Stage 1 Story Material Pack Merge"
}

func (g MaterialPackMergeGoal) BuildPrompt(ctx loop.GoalContext) string {
	var builder strings.Builder
	builder.WriteString("你是 Stage 1 材料整理 Agent。请合并所有 chunk 产物，生成最终 Story Material Pack。\n\n")
	builder.WriteString("输出要求：\n")
	builder.WriteString("- 只向输出目录写入 story_material_pack.json。\n")
	builder.WriteString("- JSON 必须符合 Stage 1 StoryMaterialPack 结构。\n")
	builder.WriteString("- 合并同名 documents，去重重复内容，保留更完整的 Markdown 章节。\n")
	builder.WriteString("- 只输出 characters、world 和 events 三类 Markdown 文档。\n")
	builder.WriteString("- 不要为原始 data、lua、json 等输入类型创建最终分类；它们只能作为 evidence 来源。\n")
	builder.WriteString("- 如果 chunk 中存在具体故事、剧情片段、关键经历或已发生冲突，最终材料包必须保留为 events 文档。\n")
	builder.WriteString("- events 文档要保留事件经过、参与者、背景、结果影响、后续线索和 evidence。\n")
	builder.WriteString("- 所有合并后的文档必须保留 evidence。\n\n")
	builder.WriteString(storyMaterialPackSchemaPrompt())
	builder.WriteByte('\n')
	builder.WriteString("输出目录：")
	builder.WriteString(ctx.OutputDir)
	builder.WriteString("\n产物路径：")
	builder.WriteString(ctx.Artifact.Path)
	builder.WriteString("\n\nChunk 产物：\n")
	for _, chunk := range g.Chunks {
		builder.WriteString(fmt.Sprintf("- %s: %s\n", chunk.ID, chunk.OutputPath))
	}
	return builder.String()
}
