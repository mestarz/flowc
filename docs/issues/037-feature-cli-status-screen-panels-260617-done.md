# CLI 状态界面按 Agent 面板展示

| 字段 | 内容 |
| --- | --- |
| 编号 | 037 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-17 |

## 背景

Stage 1 chunk 并行后，多个 Agent 会同时输出 PROC/TOOL/DONE 事件。旧 screen 只是把 stderr 流式追加到终端，导致多个分析过程混在一起，前端也会保留大量过期 PROC 状态。

## 目标

- 前端按 Agent scope 分面板展示当前状态。
- PROC/TOOL/DONE 事件保留 Codex session 归属。
- 前端只显示当前状态，不保留旧 PROC。
- 完整 UI 事件追加写入日志，便于后续定位问题。

## 实现内容

- Codex event writer 新增结构化 `EventSink` 输出，保留 `sessionID`、事件标签和文本。
- screen 新增 scoped writer，按 scope 维护状态面板并重绘当前屏幕。
- screen 将所有 UI 事件追加写入 `.storyc/logs/ui_events.log`。
- 默认 Codex Agent 在 screen 下使用 scoped writer，使 `stage1:chunk_XXX` 等并行任务自动分面板。
- 更新 CLI 设计文档和项目规则。

## 修改文件清单

- `rules/cli-status-screen.md`
- `src/core/agent/codex/events.go`
- `src/core/agent/codex/events_test.go`
- `src/core/cmd/app.go`
- `src/core/cmd/docs/DESIGN.md`
- `src/core/cmd/screen.go`
- `src/core/cmd/screen_test.go`

## 验证结果

- `gofmt` 已执行
- 在 `src/` 下执行 `GOCACHE=/tmp/storyc/go-build go test ./...` 通过
