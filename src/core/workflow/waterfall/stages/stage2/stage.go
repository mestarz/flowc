package stage2

import (
	"context"

	"storyc/core/workflow/waterfall/stages/common"
)

const WorkflowID = "waterfall_stage2_design"

// Run 执行 Stage 2，生成实现方案。
func Run(ctx context.Context, req common.Request) (*common.Result, error) {
	return common.Run(ctx, definition(), req)
}

func definition() common.Definition {
	return common.Definition{
		StageID:      "stage2",
		WorkflowID:   WorkflowID,
		Name:         "Stage 2 Design",
		Purpose:      "基于冻结需求生成最小可行实现方案。",
		OutputSubdir: "design",
		ArtifactName: "实现方案",
		ArtifactFile: "design.md",
		InputPaths: []string{
			".storyc/waterfall/stage1/requirements/requirements.md",
		},
		Instructions: []string{
			"说明模块边界、文件影响范围、核心流程和关键 API。",
			"只设计完成需求所需的最小实现，不引入无关抽象。",
			"如涉及核心数据结构或 API 边界存在不确定性，明确列入待确认问题。",
		},
		Completion: []string{
			"设计能覆盖 Stage 1 验收标准。",
			"文件影响范围和模块边界明确。",
			"产物可作为 Stage 3 任务拆解输入。",
		},
	}
}
