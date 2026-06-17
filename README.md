# storyc

`storyc` 是一个面向互动叙事创作的命令行工具。它通过 Codex Agent 把原始故事材料逐步整理为材料包、主线蓝图和事件草稿，并在每个阶段保留审查记录、开放问题和确认决策。

## 功能概览

- storyc 控制流：按顺序执行 Stage 1、Stage 2、Stage 3。
- Stage 1：读取原始材料，生成 Story Material Pack。
- Stage 2：基于材料包生成 Narrative Blueprint。
- Stage 3：基于蓝图生成事件草稿和剧情图。
- 自定义 Loop：用自然语言指定目标和验证标准，复用同一套生成、审查、决策循环。
- 人工确认：通过 `-ask` 在需求边界不清、证据不足或需要取舍时进入命令行提问。

## 环境要求

- Go 1.22+
- 可用的 Codex 命令行运行环境

项目源码位于 `src/`，Go module 名称为 `storyc`。

## 构建与安装

构建二进制：

```bash
./build.sh
```

构建产物：

```text
bin/storyc
```

安装到本机：

```bash
./install.sh
```

默认安装路径为 `${HOME}/.local/bin/storyc`。可以通过 `INSTALL_DIR` 指定安装目录：

```bash
INSTALL_DIR=/usr/local/bin ./install.sh
```

## 使用方式

### storyc 控制流

```bash
storyc --workflow storyc --source <source...>
storyc --workflow storyc --start-stage stage2
storyc --workflow storyc --start-stage stage3
```

`source` 可以是文件或目录。目录会递归读取，并跳过 `.storyc`、`.git`。

该命令会依次执行：

```text
Stage 1 材料包
  ↓
Stage 2 主线蓝图
  ↓
Stage 3 事件草稿
```

Stage 2 的目标由 `storyc` 控制流内置：基于 Stage 1 材料包生成完整 Narrative Blueprint。

最终命令输出为 Stage 3 事件草稿路径：

```text
.storyc/stage3/events/event_drafts.json
```

`--start-stage` 用于从已有产物续跑。`stage2` 会让 Agent 按 prompt 读取 `.storyc/stage1/material_pack/` 稳定材料产物继续执行 Stage 2 和 Stage 3；`stage3` 会读取 `.storyc/stage2/` 产物只执行 Stage 3。

### Stage 1：材料包产物

稳定产物主要写入：

```text
.storyc/stage1/material_pack/story_material_pack.json
.storyc/stage1/material_pack/story_material_pack.yaml
.storyc/stage1/material_pack/source_map.json
.storyc/stage1/material_pack/validation_report.md
.storyc/stage1/material_pack/characters/*.md
.storyc/stage1/material_pack/world/*.md
.storyc/stage1/material_pack/events/*.md
.storyc/stage1/material_pack/evidence/evidence_index.json
.storyc/stage1/material_pack/evidence/coverage_report.md
.storyc/stage1/chunks/manifest.json
```

### Stage 2：蓝图产物

稳定产物主要写入：

```text
.storyc/stage2/mainline_blueprint.yaml
.storyc/stage2/blueprint_graph.json
.storyc/stage2/evidence_report.md
.storyc/stage2/reasoning_validation_report.md
```

### Stage 3：事件产物

稳定产物主要写入：

```text
.storyc/stage3/graph/graph_view.json
.storyc/stage3/events/event_drafts.json
.storyc/stage3/events/events/*.yaml
.storyc/stage3/review/validation_report.md
```

### 自定义 Loop

```bash
storyc --goal <目标> --validation <验证目标>
```

自定义 Loop 产物写入：

```text
.storyc/custom_loop/custom_result.md
```

## 常用参数

```text
--agent codex       指定 Agent，当前默认使用 codex
--model <模型>      指定 Codex 执行模型，默认 gpt-5.4-mini
-ask               验证阶段遇到关键不确定性时向开发者提问
--workflow storyc   启动 storyc 控制流
--start-stage <阶段> 从指定阶段开始执行，可选 stage1、stage2、stage3
--source <路径...>  指定原始材料源
```

示例：

```bash
storyc --model gpt-5.4-mini -ask --workflow storyc --source ./materials
storyc --workflow storyc --source ./chapter1.md ./chapter2.md
storyc --workflow storyc --start-stage stage2
storyc --workflow storyc --start-stage stage3
storyc --goal "整理当前项目文档" --validation "确认输出覆盖入口、命令和产物路径"
```

## 运行记录

每个 Stage 执行都会在 `.storyc/runs/` 下保留循环记录：

```text
.storyc/runs/<workflow_id>/round_001/
  goal.md
  draft.md
  evaluation.md
  loop_decision.md
  agent_raw_output.txt
```

这些文件用于追踪每轮生成、审查和决策过程。

## 开发验证

在 `src/` 目录运行测试：

```bash
cd src
go test ./...
```

也可以在仓库根目录构建验证：

```bash
./build.sh
```

## 目录结构

```text
src/main.go                 二进制入口
src/core/cmd/               CLI 参数解析、命令执行和终端交互
src/core/workflow/storyc/   storyc 控制流和阶段编排
src/core/workflow/storyc/stages/stage1/     材料包阶段
src/core/workflow/storyc/stages/stage2/     蓝图阶段
src/core/workflow/storyc/stages/stage3/     事件草稿阶段
src/core/loop/              通用生成、审查、决策循环
src/core/agent/             Agent 抽象与 Codex 实现
docs/issues/                每次提交对应的问题说明文档
rules/                      项目长期规则
```

## 设计文档

- `src/core/cmd/docs/DESIGN.md`
- `src/core/workflow/storyc/docs/DESIGN.md`
- `src/core/loop/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage1/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage2/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage3/docs/DESIGN.md`
