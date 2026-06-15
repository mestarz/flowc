# Core Cmd 设计

## 1. 设计目标

`core/cmd` 是 `storyc` 二进制的命令入口层，负责解析 CLI 参数、创建 Agent、调用固定 Stage 或自定义 Loop 功能。

`main.go` 只负责把 `os.Args`、`stdin`、`stdout`、`stderr` 传入 `cmd.Execute`。

## 2. 入口模式

命令入口有两种互斥模式：

```text
固定 Stage 模式：
storyc [--agent codex] [--model <模型>] [-ask] stage1 <source...>
storyc [--agent codex] [--model <模型>] [-ask] stage2 <主线目标>
storyc [--agent codex] [--model <模型>] [-ask] stage3

自定义 Loop 功能模式：
storyc [--agent codex] [--model <模型>] [-ask] --goal <目标> --validation <验证目标>
```

传入 `--goal` 或 `--validation` 时，必须两者同时存在，且不能再传入 `stage1`、`stage2`、`stage3`。

不传 `--goal` 和 `--validation` 时，只执行固定 Stage。每个 Stage 使用代码中定义好的 Goal 和 Evaluation，不接收外部覆盖。

`--model` 用于指定 Codex 执行模型。未显式传入时，默认使用 `gpt-5.4-mini`。

`-ask` 用于增强所有 Evaluation prompt：如果验证中发现疑问、冲突、证据不足、需求边界不清或无法自动确定的取舍，必须返回 `RESULT: ask_user`，并提供 `QUESTION` 与 `RECOMMENDED_ANSWER`。`QUESTION` 必须控制在 500 字以内，只聚焦需要开发者决策的核心问题。

## 3. 自定义 Loop 功能

自定义 Loop 功能通过 `core/loop.Engine` 执行：

```text
customGoal       使用 --goal 生成执行 Prompt
customEvaluation 使用 --validation 生成审查 Prompt
workflow_id      custom_loop
output_dir       .storyc/custom_loop/
artifact         .storyc/custom_loop/custom_result.md
```

该功能是正式能力，不是测试入口。它允许开发者直接以自然语言定义一次目标和验证标准，并复用公共 loop 的生成、审查、决策和运行记录。

## 4. ask_user 交互

`core/cmd` 为 loop 提供 `UserInputFunc`。

当 loop 决策为 `ask_user` 且仍有剩余轮次时，命令行会输出原因、问题和建议答案，然后从 stdin 读取开发者输入。回答会传入下一轮 Goal 和 Decision Prompt。

空输入属于无效输入，命令行会提示开发者重新输入，不会把空回答传给 Loop Engine。

固定 Stage 和自定义 Loop 功能共用同一套 stdin 交互逻辑。

## 5. 终端界面

`cmd.Execute` 启动时会清空当前 shell 画面，进入 storyc 独占执行界面。

界面信息写入 stderr，主要包括：

```text
storyc 标题
执行时间
运行模式
EXEC/CHECK/LOOP 三类 Agent 调用区块
PROC/TOOL/OUT/DONE 等事件标签
当前处理摘要、工具调用、工具输出摘要、回复、完成和失败状态
ask_user 问题与输入提示
```

业务结果仍按命令语义写入 stdout，便于后续脚本组合。`App.Run` 单元测试不会默认启用清屏界面。

Codex Agent 会在每次非工具回复开头输出：

```text
<summary>当前正在做什么</summary>
```

界面只截取该 summary 作为当前处理内容。工具调用则从 Codex JSONL 的 `item.type=command_execution` 事件中读取命令、退出码和输出摘要。

`ask_user` 进入人工输入时，若问题文本中包含 summary，命令界面会将其提升到 `ASK_USER` 标记行并去掉 XML 标签；正文按块展示开发者需要决策的问题：

```text
ASK_USER [SUMMARY] 正在确认需要人工决策的问题。
  [REASON]
    验证阶段需要开发者确认。
  [QUESTION]
    需要开发者决策的核心问题。
  [SUGGEST]
    建议答案或可选方案。
  [INPUT] >
```

界面使用 ANSI 颜色和短标签保持清晰，不使用 emoji：

```text
[EXEC] 目标生成 Agent
[CHECK] 验证 Agent
[LOOP] 循环决策 Agent
  [PROC] 当前处理摘要
  [TOOL] 当前工具调用
  [OUT] 工具输出摘要
  [DONE] 本轮结束
```

`TOOL` 和 `OUT` 内容较长时自动改为多行块，后续行使用统一缩进，避免长命令撑开终端宽度。
