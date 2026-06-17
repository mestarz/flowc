方向：Loop Engine 中 Agent 执行失败的处理边界。
范围：Goal Agent、Evaluation Agent、Loop Decision Agent 的运行错误。
目的：避免 Agent 工具或命令失败直接中断 workflow，保证问题进入下一轮修复。

# Loop 可恢复 Agent 错误

- Agent 执行错误必须写入当前 round 的运行记录。
- Goal、Evaluation、Loop Decision 的 Agent 执行错误应转换为 `RESULT: needs_revision` 和 `DECISION: revise`。
- 下一轮修复必须由 Goal Agent 执行，Loop Decision Agent 不得直接修改业务产物。
- 文件系统、配置、开发者输入和正式产物读写解析错误仍按程序级错误暴露。
