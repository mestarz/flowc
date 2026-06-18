package stage5

import (
	"context"

	"storyc/core/workflow/waterfall/stages/common"
)

const WorkflowID = "waterfall_stage5_verification"

// Run 执行 Stage 5，验证实现结果。
func Run(ctx context.Context, req common.Request) (*common.Result, error) {
	return common.Run(ctx, definition(), req)
}

func definition() common.Definition {
	return common.Definition{
		StageID:      "stage5",
		WorkflowID:   WorkflowID,
		Name:         "Stage 5 Verification",
		Purpose:      "执行必要验证并记录真实结果。",
		OutputSubdir: "verification",
		ArtifactName: "验证报告",
		ArtifactFile: "verification.md",
		InputPaths: []string{
			".storyc/waterfall/stage1/requirements/requirements.md",
			".storyc/waterfall/stage4/implementation/implementation.md",
		},
		Instructions: []string{
			"根据项目类型选择必要的格式检查、类型检查、单测或构建命令。",
			"记录实际执行的命令、退出结果和关键输出摘要。",
			"验证失败时说明失败原因和建议修正范围，不伪造通过结果。",
		},
		Completion: []string{
			"验证命令和结果真实可追溯。",
			"失败项有明确原因和后续修正建议。",
			"产物可作为 Stage 6 交付输入。",
		},
	}
}
