package cmd

import (
	"strings"

	"storyc/core/loop"
)

type customGoal struct {
	Text string
}

func (g customGoal) Name() string {
	return "自定义目标"
}

func (g customGoal) BuildPrompt(ctx loop.GoalContext) string {
	var builder strings.Builder
	builder.WriteString("请完成以下开发者自定义目标。\n\n")
	builder.WriteString("目标：\n")
	builder.WriteString(g.Text)
	builder.WriteString("\n\n输出要求：\n")
	builder.WriteString("- 将主要结果写入产物路径。\n")
	builder.WriteString("- 保留必要的说明，便于后续审查。\n")
	builder.WriteString("\n输出目录：")
	builder.WriteString(ctx.OutputDir)
	builder.WriteString("\n产物路径：")
	builder.WriteString(ctx.Artifact.Path)
	if ctx.DeveloperAnswer != "" {
		builder.WriteString("\n\n开发者补充回答：\n")
		builder.WriteString(ctx.DeveloperAnswer)
	}
	return builder.String()
}

type customEvaluation struct {
	Text string
}

func (e customEvaluation) Name() string {
	return "自定义验证"
}

func (e customEvaluation) BuildPrompt(ctx loop.EvaluationContext) string {
	var builder strings.Builder
	builder.WriteString("请按以下开发者自定义验证目标审查本轮结果。\n\n")
	builder.WriteString("验证目标：\n")
	builder.WriteString(e.Text)
	builder.WriteString("\n\n待审查目标：\n")
	builder.WriteString(ctx.GoalPrompt)
	builder.WriteString("\n\n产物路径：")
	builder.WriteString(ctx.Artifact.Path)
	builder.WriteString("\n\n请用 Markdown 输出审查结论，并在末尾给出机器可读结果：\n")
	builder.WriteString("RESULT: pass 或 RESULT: needs_revision 或 RESULT: ask_user 或 RESULT: failed\n")
	return builder.String()
}

func (e customEvaluation) Metrics() []loop.ValidationMetric {
	return []loop.ValidationMetric{{Name: "自定义验证", Description: e.Text}}
}
