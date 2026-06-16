package stage1

import "storyc/core/loop"

const WorkflowID = "stage1_material_pack"

func IsDone(action loop.LoopAction) bool {
	return action == loop.LoopActionDone
}
