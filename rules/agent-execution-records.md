Agent 执行记录方向。
约束同一次 flowc 程序执行中 Agent 摘要记录的写入和读取。
适用于 workflow 运行目录下的 `agent_records/`、`core/loop` 和各 workflow 编排。

- 每次 flowc 程序执行必须共享一个 `run_id`，同一 workflow 的阶段和内部 Agent 都使用同一个 `run_id`。
- Agent prompt 必须明确给出 `run_id`、`workflow_id`、Agent 角色、执行记录目录和当前 Agent 执行记录文件路径。
- Agent 执行结束前必须写入简短 Markdown 执行记录，记录完成内容、关键产物、验证/决策结果和后续提示。
- 默认执行记录目录为 `.flowc/agent_records/<run_id>/`；显式设置 `RuntimeDir` 的 workflow 使用对应运行目录，例如 storyc workflow 使用 `.storyc/agent_records/<run_id>/`。
- 执行记录只用于追溯同一次执行过程，不替代正式阶段产物，不作为 Stage 1/2/3/4 的业务材料来源。
