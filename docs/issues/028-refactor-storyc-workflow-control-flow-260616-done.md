# 引入 storyc 控制流架构

| 字段 | 内容 |
| --- | --- |
| 编号 | 028 |
| 类型 | refactor |
| 状态 | done |
| 时间 | 2026-06-16 |

## 背景

原 CLI 直接暴露并调用 `stage1`、`stage2`、`stage3`。开发者确认固定剧情生成流程应由 `storyc` 控制流统一启动，Stage 作为 workflow 内部阶段顺序执行。

## 目标

- 新增 `core/workflow/storyc` 控制流层。
- 将 Stage 包迁移到 `core/workflow/storyc/stages/`。
- CLI 改为通过 `--workflow storyc --source <source...>` 启动完整流程。
- 同步更新 README 与 DESIGN 文档。
- 修正 Stage 1 Agent 输出 schema 提示，避免真实运行时生成宽松 JSON。
- 优化 Codex 事件界面，不打印工具执行结果。

## 实现内容

- 新增 `ControlFlow`、`StageID`、`storyc.Run` 编排入口。
- `storyc` 控制流按 `stage1 -> stage2 -> stage3` 串行执行，Stage 2 使用 workflow 内置蓝图目标。
- CLI 删除独立 Stage 命令入口，参数解析新增 `--workflow` 与 `--source`。
- Stage 1 schema prompt 明确 `StoryMaterialPack` 字段、`project` 字符串类型、`evidence` 对象数组和禁止的宽松结构。
- Codex tool 完成事件只显示退出码，不显示 `aggregated_output`。
- 新增 README 与 workflow 设计文档，更新 cmd 与 Stage 设计说明。

## 修改文件清单

- `README.md`
- `src/core/agent/codex/events.go`
- `src/core/agent/codex/events_test.go`
- `src/core/cmd/app.go`
- `src/core/cmd/app_test.go`
- `src/core/cmd/config.go`
- `src/core/cmd/config_test.go`
- `src/core/cmd/docs/DESIGN.md`
- `src/core/workflow/storyc/control_flow.go`
- `src/core/workflow/storyc/control_flow_test.go`
- `src/core/workflow/storyc/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage1/*`
- `src/core/workflow/storyc/stages/stage2/*`
- `src/core/workflow/storyc/stages/stage3/*`
- 删除旧路径 `src/core/stages/*`

## 验证结果

```bash
env GOCACHE=/tmp/storyc-go-cache go test ./...
env GOCACHE=/tmp/storyc-go-cache ./build.sh
```

验证通过。
