Loop 决策边界方向。
约束 Loop Decision Agent 的职责、产物修改权限和修订流转。
适用于 `src/core/loop/` 与所有基于 Loop Engine 的 workflow。

- Loop Decision Agent 只判断下一步循环动作，不执行产物修复。
- Loop Decision Agent 不得修改、创建或删除业务产物文件。
- Loop Decision Agent 不得重新读取业务文件做细节核对，应基于 Goal、Evaluation、历史轮次和开发者回答决策。
- 需要修正产物时必须输出 `DECISION: revise`，由下一轮 Goal Agent 执行修正。
