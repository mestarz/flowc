# Core Cmd 设计

## 1. 设计目标

`core/cmd` 是 `flowc` 二进制的命令入口层，负责解析 CLI 参数、创建 Agent、调用 storyc 控制流、waterfall 控制流或自定义 Loop 功能。

`main.go` 只负责把 `os.Args`、`stdin`、`stdout`、`stderr` 传入 `cmd.Execute`。

## 2. 入口模式

命令入口有两种互斥模式：

```text
workflow 控制流模式：
flowc [--agent codex] [--model <模型>] [-ask] --workflow storyc --source <source...>
flowc [--agent codex] [--model <模型>] [-ask] --workflow waterfall --source <source...>

自定义 Loop 功能模式：
flowc [--agent codex] [--model <模型>] [-ask] --goal <目标> --validation <验证目标>
```

传入 `--goal` 或 `--validation` 时，必须两者同时存在，且不能再传入 `--workflow` 或 `--source`。

不传 `--goal` 和 `--validation` 时，可以通过 `--workflow storyc` 启动剧情生成控制流，或通过 `--workflow waterfall` 启动瀑布编码控制流。`--source` 可以接收一个或多个文件、目录路径，作为 Stage 1 的原始输入。

`core/cmd` 不再直接调用 Stage 包。固定剧情生成流程统一交给 `core/workflow/storyc` 编排，CLI 只负责把参数转换为 workflow request。

`storyc` 控制流按固定顺序执行：

```text
stage1 material pack
  ↓
stage2 story structure
  ↓
stage3 blueprint
  ↓
stage4 event draft
```

Stage 3 的蓝图目标由 workflow 内置，不再从 CLI 接收主线目标参数。storyc 的阶段列表和阶段展示名由 `core/workflow/storyc` 暴露，CLI 不硬编码 storyc 阶段数量。

`waterfall` 控制流按固定顺序执行：

```text
stage1 requirements
  ↓
stage2 design
  ↓
stage3 task plan
  ↓
stage4 implementation
  ↓
stage5 verification
  ↓
stage6 delivery
```

`waterfall` 支持从 `stage1` 到 `stage6` 任一阶段开始续跑。阶段 ID 在 workflow 内部解释，`storyc` 和 `waterfall` 可以复用 `stage1`、`stage2` 等编号。

`--model` 用于指定 Codex 执行模型。未显式传入时，默认使用 `gpt-5.4-mini`。

`-ask` 用于增强所有 Evaluation prompt：如果验证中发现疑问、冲突、证据不足、需求边界不清或无法自动确定的取舍，必须返回 `RESULT: ask_user`，并提供 `QUESTION` 与 `RECOMMENDED_ANSWER`。`QUESTION` 必须控制在 500 字以内，只聚焦需要开发者决策的核心问题。

## 3. 自定义 Loop 功能

自定义 Loop 功能通过 `core/loop.Engine` 执行：

```text
customGoal       使用 --goal 生成执行 Prompt
customEvaluation 使用 --validation 生成审查 Prompt
workflow_id      custom_loop
runtime_dir      .flowc
output_dir       .flowc/custom_loop/
artifact         .flowc/custom_loop/custom_result.md
```

该功能是正式能力，不是测试入口。它允许开发者直接以自然语言定义一次目标和验证标准，并复用公共 loop 的生成、审查、决策和运行记录。

## 4. ask_user 交互

`core/cmd` 为 loop 提供 `UserInputFunc`。

当 loop 决策为 `ask_user` 且仍有剩余轮次时，命令行会输出原因、问题和建议答案，然后从 stdin 读取开发者输入。回答会传入下一轮 Goal 和 Decision Prompt。

空输入属于无效输入，命令行会提示开发者重新输入，不会把空回答传给 Loop Engine。

workflow 控制流和自定义 Loop 功能共用同一套 stdin 交互逻辑。

## 5. 终端界面

`cmd.Execute` 启动时使用普通终端屏幕承载 flowc 执行界面，不进入 alternate screen，保留终端 scrollback，便于开发者上下滚动查看较长状态内容。screen 使用增量绘制：每次只追加新的状态变化，不清屏、不整屏重画，避免 scrollback 中出现重复仪表盘帧；执行结束时打印 `flowc 结束`。

界面信息写入 stderr。screen 会按 Agent scope 维护当前状态面板；每次收到新的 PROC/DONE 事件后追加面板标题、阶段分组和处理摘要。界面只展示 PROC 历史与完成状态，不展示 TOOL/DONE 原始事件；TOOL/DONE 仍写入 `.flowc/logs/ui_events.log`，用于事后排查。窗口标题展示 stage 标识和 stage 名称，scope 中的子任务名追加在标题末尾。

执行期间只支持通过两次 `Ctrl+C` 强制退出。第一次 `Ctrl+C` 不取消任务，只在界面底部提示“再按一次 Ctrl+C 强制退出”；第二次 `Ctrl+C` 才取消当前执行上下文。其他按键不承担退出语义。

同一 scope 内的 PROC 历史会按小循环角色分组展示：

```text
[生成] Goal Agent 的生成或修正过程
[验证] Evaluation Agent 的审查过程
[Loop] Loop Decision Agent 的循环决策过程
```

screen 通过 statusAgent 写入的 `[EXEC]`、`[CHECK]`、`[LOOP]` 行确定当前分组；后续 PROC 自动归入该分组。

界面主要包括：

```text
flowc 标题
执行时间
运行模式
Agent scope 分组窗口
PROC 处理历史
ask_user 问题与输入提示
```

业务结果仍按命令语义写入 stdout，便于后续脚本组合。`App.Run` 单元测试不会默认启用状态界面。

Codex Agent 会在每次非工具回复开头输出：

```text
<summary>当前正在做什么</summary>
```

界面只截取该 summary 作为当前处理内容，并按 scope 保留每条 PROC 历史。工具调用则从 Codex JSONL 的 `item.type=command_execution` 事件中读取命令、退出码和输出摘要，并写入日志但不在界面展示。Codex JSONL 中的 `session_id` 会随 PROC/TOOL/DONE 事件传入 screen，用于把并行 Agent 的状态归入各自面板。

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
  [ANSWER] 开发者输入的回答。
```

界面使用 ANSI 颜色和短标签保持清晰，不使用 emoji：

```text
[stage1:chunk_001]
  [生成]
    [✓] 已完成处理摘要
  [验证]
    [⟳] 当前处理摘要
```

实际渲染时，标题会转换为：

```text
[stage1] 材料整理 chunk_001
```

每条新的 PROC 会将同一 scope 下已有 PROC 标记为完成；DONE 事件会将当前 PROC 标记为完成。session、工具调用和工具执行结果不打印到界面。
