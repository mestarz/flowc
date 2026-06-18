package common

import (
	"strings"

	"storyc/core/loop"
)

// Goal 生成单个瀑布阶段的执行 Prompt。
type Goal struct {
	Definition Definition
	Sources    []string
}

func (g Goal) Name() string {
	return g.Definition.Name
}

func (g Goal) BuildPrompt(ctx loop.GoalContext) string {
	var builder strings.Builder
	builder.WriteString("你是瀑布模型编码流程的阶段执行 Agent。\n\n")
	builder.WriteString("当前阶段：")
	builder.WriteString(g.Definition.Name)
	builder.WriteString("\n阶段目标：")
	builder.WriteString(g.Definition.Purpose)
	builder.WriteString("\n\n执行要求：\n")
	for _, item := range g.Definition.Instructions {
		builder.WriteString("- ")
		builder.WriteString(item)
		builder.WriteString("\n")
	}
	builder.WriteString("\n输入材料：\n")
	for _, source := range g.Sources {
		builder.WriteString("- 开发者输入：")
		builder.WriteString(source)
		builder.WriteString("\n")
	}
	for _, path := range g.Definition.InputPaths {
		builder.WriteString("- 上游阶段产物：")
		builder.WriteString(path)
		builder.WriteString("\n")
	}
	builder.WriteString("\n输出要求：\n")
	builder.WriteString("- 必须写入目标产物文件：")
	builder.WriteString(ctx.Artifact.Path)
	builder.WriteString("\n")
	builder.WriteString("- 产物格式为 Markdown，内容以中文为主。\n")
	builder.WriteString("- 不要伪造已完成的源码修改、验证命令或测试结果。\n")
	builder.WriteString("- 证据不足、需求不清或需要开发者决策时，明确写入“待确认问题”。\n")
	builder.WriteString("- 每次完成前必须写入当前 Agent 执行记录：")
	builder.WriteString(ctx.AgentRecordPath)
	builder.WriteString("\n\n完成标准：\n")
	for _, item := range g.Definition.Completion {
		builder.WriteString("- ")
		builder.WriteString(item)
		builder.WriteString("\n")
	}
	builder.WriteString("\n项目目录：")
	builder.WriteString(ctx.WorkDir)
	builder.WriteString("\n输出目录：")
	builder.WriteString(ctx.OutputDir)
	builder.WriteString("\n")
	if ctx.DeveloperAnswer != "" {
		builder.WriteString("\n开发者补充回答：\n")
		builder.WriteString(ctx.DeveloperAnswer)
		builder.WriteString("\n")
	}
	return builder.String()
}
