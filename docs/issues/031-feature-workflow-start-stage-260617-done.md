# 支持 workflow 从指定阶段开始执行

| 字段 | 内容 |
| --- | --- |
| 编号 | 031 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-17 |

## 背景

`storyc` workflow 原本固定从 Stage 1 开始执行。开发者在已有 `.storyc` 阶段产物时，需要从 Stage 2 或 Stage 3 继续执行，避免重复生成前置阶段。

## 目标

- CLI 支持选择 workflow 开始阶段。
- 内部 workflow API 支持同等控制能力。
- 从 Stage 2 或 Stage 3 开始时可不传 `--source`。

## 实现内容

- 新增 `Request.StartStage`，控制 `storyc` workflow 的阶段调度起点。
- 新增 CLI 参数 `--start-stage stage1|stage2|stage3`。
- 默认保持从 Stage 1 开始；Stage 2/3 续跑读取已有上游稳定产物。
- 更新 README 与 workflow DESIGN 文档。
- 补充 CLI 参数、控制流和 stage3 续跑入口测试。

## 修改文件清单

- `README.md`
- `src/core/cmd/app.go`
- `src/core/cmd/app_test.go`
- `src/core/cmd/config.go`
- `src/core/cmd/config_test.go`
- `src/core/workflow/storyc/control_flow.go`
- `src/core/workflow/storyc/control_flow_test.go`
- `src/core/workflow/storyc/docs/DESIGN.md`

## 验证结果

- `GOCACHE=/tmp/storyc/go-build go test ./...` ✅
