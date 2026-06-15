# Core Cmd 自定义 Loop 功能

| 字段 | 内容 |
| --- | --- |
| 编号 | 023 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

二进制入口逻辑原本集中在 `main.go`，固定 Stage 命令和公共 loop 能力没有清晰入口边界。`loop.Engine` 已支持 `ask_user` 决策，但命令行不能读取开发者输入并继续下一轮。

## 目标

- 新增 `core/cmd` 作为二进制入口层。
- 保留 `stage1`、`stage2`、`stage3` 固定流程，每个 Stage 继续使用代码内定义的 Goal 和 Evaluation。
- 新增 `--goal` 与 `--validation` 成对触发的自定义 loop 功能。
- 保证自定义 loop 功能与固定 Stage 命令互斥。
- 补齐 `ask_user` 时从 stdin 读取开发者回答并继续下一轮的能力。

## 实现内容

- `main.go` 改为调用 `cmd.Execute`。
- 新增 `src/core/cmd`，承载 CLI 参数解析、Agent 构造、Stage 调用、自定义 loop 调用和 stdin 交互。
- 新增 `customGoal` 与 `customEvaluation`，将 `--goal` 和 `--validation` 接入 `loop.Engine`。
- `loop.Engine` 新增 `UserInputFunc`，在 `ask_user` 决策后读取开发者回答并传入下一轮。
- Stage1~3 Request 增加 `MaxIteration` 与 `UserInput`，默认行为不变，CLI 可传入交互能力。
- Codex 新任务传入工作目录时附加 `--skip-git-repo-check`，支持在普通故事目录运行。
- Codex 子进程失败时返回 stderr，避免 CLI 只显示 `exit status 1`。
- Codex JSONL 事件转为可读的当前处理摘要、工具调用、工具输出、回复和完成进度输出。
- Codex prompt 注入 `<summary>...</summary>` 进度协议，用于展示非工具回复当前处理内容。
- `cmd.Execute` 启动时清空 shell 画面，提供 storyc 独占执行界面；交互仍只在 `ask_user` 阶段读取 stdin。
- 新增 `core/cmd` 设计文档，并同步更新 `core/loop` 设计文档。
- 新增单元测试覆盖互斥参数解析、自定义 loop ask_user 续跑、状态日志和 loop 续跑逻辑。

## 修改文件清单

- `src/main.go`
- `src/core/cmd/app.go`
- `src/core/cmd/app_test.go`
- `src/core/cmd/config.go`
- `src/core/cmd/config_test.go`
- `src/core/cmd/custom_loop.go`
- `src/core/cmd/status_agent.go`
- `src/core/cmd/status_agent_test.go`
- `src/core/cmd/screen.go`
- `src/core/cmd/docs/DESIGN.md`
- `src/core/agent/codex/client.go`
- `src/core/agent/codex/client_test.go`
- `src/core/agent/codex/events.go`
- `src/core/agent/codex/events_test.go`
- `src/core/agent/codex/progress_prompt.go`
- `src/core/loop/engine.go`
- `src/core/loop/engine_test.go`
- `src/core/loop/loop.go`
- `src/core/loop/docs/DESIGN.md`
- `src/core/stages/stage1/orchestrator.go`
- `src/core/stages/stage1/types.go`
- `src/core/stages/stage2/orchestrator.go`
- `src/core/stages/stage2/types.go`
- `src/core/stages/stage3/orchestrator.go`
- `src/core/stages/stage3/types.go`
- `src/main_test.go`
- `src/status_agent.go`
- `src/status_agent_test.go`

## 验证结果

- `GOCACHE=/tmp/storyc/go-build-cache go test ./...` 通过。
- `GOCACHE=/tmp/storyc/go-build-cache ./build.sh` 通过。
- `./install.sh` 已安装到 `/home/xinxia/.local/bin/storyc`。
