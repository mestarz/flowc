# 优化 CLI PROC 与 Stage 命名展示

| 字段 | 内容 |
| --- | --- |
| 编号 | 048 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-18 |

## 背景

CLI 独占执行界面在并行 Agent 输出时会展示 TOOL、DONE、session 和更新时间等辅助信息，用户关注的处理过程被稀释；同时 stage 窗口只显示原始 scope，缺少阶段名称。

## 目标

- 界面只展示 PROC 处理历史。
- 每个 PROC 保留在对应窗口中，处理中和完成状态用前缀区分。
- 每个 stage 展示名称，标题格式为 `[stagex] 名称`，有子任务时继续保留子任务标识。

## 实现内容

- screen 按 scope 保留 PROC 列表，隐藏 TOOL、DONE、session 和更新时间。
- 新 PROC 到来时将旧 PROC 标记为完成，DONE 事件将当前 PROC 标记为完成。
- App 在 storyc、waterfall 和 custom loop 入口注入 stage 名称映射。
- screen 标题按 stage 标识、stage 名称和 scope 子任务渲染。
- 同步更新 CLI 状态界面设计文档和项目规则。

## 修改文件清单

- `rules/cli-status-screen.md`
- `src/core/cmd/app.go`
- `src/core/cmd/app_test.go`
- `src/core/cmd/docs/DESIGN.md`
- `src/core/cmd/screen.go`
- `src/core/cmd/screen_test.go`

## 验证结果

- `GOCACHE=/tmp/storyc-go-build go test ./core/cmd ./core/agent/codex` 通过。
