package stage3

import (
	"context"

	"storyc/core/workflow/waterfall/stages/common"
)

const WorkflowID = "waterfall_stage3_task_plan"

// Run 执行 Stage 3，拆解编码任务。
func Run(ctx context.Context, req common.Request) (*common.Result, error) {
	return common.Run(ctx, definition(), req)
}

func definition() common.Definition {
	return common.Definition{
		StageID:      "stage3",
		WorkflowID:   WorkflowID,
		Name:         "Stage 3 Task Plan",
		Purpose:      "把实现方案拆解为按顺序执行的编码任务。",
		OutputSubdir: "task_plan",
		ArtifactName: "任务拆解",
		ArtifactFile: "task_plan.md",
		InputPaths: []string{
			".storyc/waterfall/stage1/requirements/requirements.md",
			".storyc/waterfall/stage2/design/design.md",
		},
		Instructions: []string{
			"拆解为小步任务，写清每步修改文件、输入、输出和完成标准。",
			"任务顺序必须支持串行执行。",
			"不要在本阶段修改源码。",
		},
		Completion: []string{
			"任务顺序清晰且可执行。",
			"每个任务都有明确修改范围。",
			"产物可作为 Stage 4 编码输入。",
		},
	}
}
