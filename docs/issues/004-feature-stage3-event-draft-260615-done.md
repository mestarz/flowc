# 实现 Stage 3 剧情图与事件草稿生成

| 字段 | 内容 |
| --- | --- |
| 编号 | 004 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

Stage 3 需要将 Stage 2 蓝图拆分为可浏览剧情图和事件节点草稿，供后续导出适配器使用。

## 目标

- 只读取 Stage 2 产物。
- 为每个蓝图生成事件节点组。
- 为每个蓝图出口生成对应结果节点。
- 写出 graph view、event drafts、单事件 YAML、验证报告、分支证据报告和问题队列。

## 实现内容

- 新增 Stage 3 核心数据结构和编排器。
- 新增本地 Agent 基线拆分实现。
- 新增 Stage 2 蓝图 YAML 子集解析和 Stage 3 输出写入。
- 新增 CLI 入口：`stage1`、`stage2`、`stage3`。
- 新增单元测试覆盖事件生成、出口继承和 graph view 跨蓝图边。

## 修改文件清单

- `src/main.go`
- `src/core/agent/stages/stage3/docs/DESIGN.md`
- `src/core/stages/stage3/types.go`
- `src/core/stages/stage3/orchestrator.go`
- `src/core/stages/stage3/prompts.go`
- `src/core/stages/stage3/io.go`
- `src/core/stages/stage3/local_agents.go`
- `src/core/stages/stage3/orchestrator_test.go`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过。
- 临时 CLI 样例链路 `stage1 -> stage2 -> stage3` 通过。
