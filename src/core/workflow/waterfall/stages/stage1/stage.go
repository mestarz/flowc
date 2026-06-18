package stage1

import (
	"context"

	"storyc/core/workflow/waterfall/stages/common"
)

const WorkflowID = "waterfall_stage1_requirements"

// Run 执行 Stage 1，冻结编码需求。
func Run(ctx context.Context, req common.Request) (*common.Result, error) {
	return common.Run(ctx, definition(), req)
}

func definition() common.Definition {
	return common.Definition{
		StageID:      "stage1",
		WorkflowID:   WorkflowID,
		Name:         "Stage 1 Requirements",
		Purpose:      "基于开发者输入整理并冻结本次编码需求。",
		OutputSubdir: "requirements",
		ArtifactName: "需求说明",
		ArtifactFile: "requirements.md",
		Instructions: []string{
			"整理目标、范围、非目标、验收标准和约束条件。",
			"识别需要开发者确认的需求缺口，不要自行扩大需求范围。",
			"只形成需求产物，不编写实现方案和源码。",
		},
		Completion: []string{
			"需求目标、范围和验收标准清晰。",
			"待确认问题集中列出。",
			"产物可作为 Stage 2 设计输入。",
		},
	}
}
