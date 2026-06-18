# 按小循环阶段分组展示 CLI 状态

| 字段 | 内容 |
| --- | --- |
| 编号 | 050 |
| 类型 | fix |
| 状态 | done |
| 时间 | 2026-06-18 |

## 背景

CLI 独占状态界面会按 Agent scope 展示 PROC 历史，但生成、验证和 Loop 决策过程混在同一个列表里。执行轮次较多时，开发者很难看清当前卡在哪个小循环环节。

## 目标

- 在同一 scope 面板内按生成、验证、Loop 决策分组展示 PROC 历史。
- 保持现有 Codex 事件格式和日志写入方式不变。
- 同步更新 CLI 状态界面设计说明和项目规则。

## 实现内容

- screen 根据 statusAgent 写入的 `[EXEC]`、`[CHECK]`、`[LOOP]` 行记录当前分组。
- PROC 写入时绑定当前分组，渲染时按 `[生成]`、`[验证]`、`[Loop]` 展示。
- ask_user 接收非空输入后以 `[ANSWER]` 标记回显开发者回答。
- 更新 screen 单元测试，覆盖分组内容和展示顺序。
- 更新 `src/core/cmd/docs/DESIGN.md` 和 `rules/cli-status-screen.md`。

## 修改文件清单

- `src/core/cmd/screen.go`
- `src/core/cmd/screen_test.go`
- `src/core/cmd/app.go`
- `src/core/cmd/app_test.go`
- `src/core/cmd/docs/DESIGN.md`
- `rules/cli-status-screen.md`
- `docs/issues/050-fix-cli-loop-phase-display-260618-done.md`

## 验证结果

- `cd src && env GOCACHE=/tmp/storyc-go-build go test ./core/cmd` 通过。
