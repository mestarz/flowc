CLI 状态界面方向。
约束 flowc 命令行前端状态展示、事件归属和排查日志。
适用于 `src/core/cmd/` 与 Codex 事件打印链路。

- 前端状态界面按 Agent scope 分窗口展示，每个窗口保留 PROC 历史。
- 状态界面必须使用普通终端增量绘制，不进入 alternate screen，不清屏整屏重画，保留 scrollback 以支持上下滚动查看。
- 执行期间只支持两次 `Ctrl+C` 强制退出；第一次只在界面底部提示再次按下才退出，第二次才取消当前执行。
- 同一窗口内的 PROC 历史必须按生成、验证、Loop 决策分组展示，避免小循环输出堆叠在一起。
- 每个窗口标题必须展示 stage 标识和 stage 名称，格式为 `[stagex] 名称`，有 scope 子任务时追加子任务名。
- 完整 UI 事件必须追加写入 `.flowc/logs/ui_events.log`，用于排查问题。
- Codex PROC/TOOL/DONE 事件必须保留 session 归属，再交给 screen 分面板展示。
- 并行 Agent 必须按 scope 或 session 隔离状态面板，避免输出互相覆盖。
