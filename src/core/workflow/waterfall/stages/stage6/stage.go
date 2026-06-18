package stage6

import (
	"context"

	"storyc/core/workflow/waterfall/stages/common"
)

const WorkflowID = "waterfall_stage6_delivery"

// Run 执行 Stage 6，整理交付材料。
func Run(ctx context.Context, req common.Request) (*common.Result, error) {
	return common.Run(ctx, definition(), req)
}

func definition() common.Definition {
	return common.Definition{
		StageID:      "stage6",
		WorkflowID:   WorkflowID,
		Name:         "Stage 6 Delivery",
		Purpose:      "汇总需求、设计、实现和验证结果，形成交付说明。",
		OutputSubdir: "delivery",
		ArtifactName: "交付说明",
		ArtifactFile: "delivery.md",
		InputPaths: []string{
			".storyc/waterfall/stage1/requirements/requirements.md",
			".storyc/waterfall/stage2/design/design.md",
			".storyc/waterfall/stage3/task_plan/task_plan.md",
			".storyc/waterfall/stage4/implementation/implementation.md",
			".storyc/waterfall/stage5/verification/verification.md",
		},
		Instructions: []string{
			"汇总本次修改背景、目标、实现内容、修改文件清单和验证结果。",
			"指出仍需开发者关注的风险或未完成事项。",
			"不要新增源码修改，除非交付文档本身需要更新。",
		},
		Completion: []string{
			"交付说明完整覆盖需求、实现和验证。",
			"风险和未完成事项明确。",
			"最终产物可作为 CLI 输出的交付入口。",
		},
	}
}
