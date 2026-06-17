CLI 状态界面方向。
约束 storyc 命令行前端状态展示、事件归属和排查日志。
适用于 `src/core/cmd/` 与 Codex 事件打印链路。

- 前端状态界面只展示每个 Agent scope 的当前状态，不追加保留历史 PROC。
- 完整 UI 事件必须追加写入 `.storyc/logs/ui_events.log`，用于排查问题。
- Codex PROC/TOOL/DONE 事件必须保留 session 归属，再交给 screen 分面板展示。
- 并行 Agent 必须按 scope 或 session 隔离状态面板，避免输出互相覆盖。
