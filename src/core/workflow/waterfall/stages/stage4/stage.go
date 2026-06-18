package stage4

import (
	"context"

	"storyc/core/workflow/waterfall/stages/common"
)

const WorkflowID = "waterfall_stage4_implementation"

// Run 执行 Stage 4，按任务清单实施编码。
func Run(ctx context.Context, req common.Request) (*common.Result, error) {
	return common.Run(ctx, definition(), req)
}

func definition() common.Definition {
	return common.Definition{
		StageID:      "stage4",
		WorkflowID:   WorkflowID,
		Name:         "Stage 4 Implementation",
		Purpose:      "按任务拆解实施源码修改并记录实现结果。",
		OutputSubdir: "implementation",
		ArtifactName: "实现记录",
		ArtifactFile: "implementation.md",
		InputPaths: []string{
			".storyc/waterfall/stage1/requirements/requirements.md",
			".storyc/waterfall/stage2/design/design.md",
			".storyc/waterfall/stage3/task_plan/task_plan.md",
		},
		Instructions: []string{
			"先读取任务拆解，再按顺序修改源码。",
			"只修改任务目标直接相关文件，主动清理废弃变量、函数和导入。",
			"实现完成后写入修改文件清单、关键实现说明和未完成事项。",
		},
		Completion: []string{
			"源码修改与任务拆解一致。",
			"实现记录真实列出修改文件和未完成事项。",
			"产物可作为 Stage 5 验证输入。",
		},
	}
}
