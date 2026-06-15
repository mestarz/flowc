# CLI Ask 人工澄清策略

| 字段 | 内容 |
| --- | --- |
| 编号 | 027 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

部分场景中，验证阶段发现的疑问、冲突或证据不足不能交给 AI 静默取舍，需要强制进入人工澄清流程。同时也需要一个 CLI 开关用于验证 `ask_user` 交互链路。

## 目标

- 增加 CLI 参数 `-ask`。
- 固定 Stage 和自定义 Loop 功能都支持该参数。
- 开启后，每个 Evaluation prompt 都要求疑问、冲突、不确定信息必须返回 `RESULT: ask_user`。
- `RESULT: ask_user` 返回的 `QUESTION` 与 `RECOMMENDED_ANSWER` 能进入 `ask_user` 交互。
- `QUESTION` 控制在 500 字以内，并聚焦需要开发者决策的核心问题。
- `ASK_USER` 展示能提取 summary，避免 summary 混入问题正文。
- Agent prompt 能感知自己由 storyc 调度，并明确 `.storyc` 是程序输出与运行记录目录。

## 实现内容

- `cliConfig` 增加 `Ask` 字段，`parseArgs` 支持 `-ask`。
- Stage1、Stage2、Stage3 Request 增加 `Ask` 字段并传入 `loop.Engine`。
- `loop.Engine` 增加 `AskUser` 字段，开启后自动追加 Evaluation 人工澄清要求。
- `decisionFromEvaluation` 解析 Evaluation 文本中的 `QUESTION` 与 `RECOMMENDED_ANSWER`。
- 兼容中文问题标签并限制 `QUESTION` 最大长度，避免调用 ask_user 时问题为空或过长。
- `askUser` 展示时把 `<summary>...</summary>` 提取为 `ASK_USER [SUMMARY]`，并清理正文中的 summary 标签与 `DECISION`/`RESULT` 机器标记。
- `askUser` 对空输入提示重新输入，不把空回答传入下一轮。
- Evaluation 返回 `RESULT: ask_user` 时，Engine 直接进入人工输入，不先调用 `DecisionAgent`。
- `loop.Engine` 在 Goal、Evaluation、Loop Decision prompt 前追加 storyc 运行上下文。
- 更新 `core/cmd` 和 `core/loop` 设计文档。
- 增加单元测试覆盖 CLI 参数、prompt 注入和 ask_user 问题传递。

## 修改文件清单

- `src/core/cmd/config.go`
- `src/core/cmd/config_test.go`
- `src/core/cmd/app.go`
- `src/core/cmd/app_test.go`
- `src/core/cmd/docs/DESIGN.md`
- `src/core/loop/engine.go`
- `src/core/loop/engine_test.go`
- `src/core/loop/loop.go`
- `src/core/loop/loop_test.go`
- `src/core/loop/docs/DESIGN.md`
- `src/core/stages/stage1/types.go`
- `src/core/stages/stage1/orchestrator.go`
- `src/core/stages/stage2/types.go`
- `src/core/stages/stage2/orchestrator.go`
- `src/core/stages/stage3/types.go`
- `src/core/stages/stage3/orchestrator.go`

## 验证结果

- `GOCACHE=/tmp/storyc/go-build-cache go test ./...` 在 `src/` 目录通过。
- `./build.sh` 通过。
- `./install.sh` 通过。
