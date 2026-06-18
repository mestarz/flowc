# 新增瀑布模型编码 Workflow

| 字段 | 内容 |
| --- | --- |
| 编号 | 046 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-18 |

## 背景

项目已有 `storyc` 剧情生成 workflow，阶段编号使用 `stage1` 到 `stage3`。现在需要新增一个基于瀑布模型的编码流程，并确认不同 workflow 内部复用 `stage1` 等阶段编号不会造成 Go 包重名。

## 目标

- 新增独立 `waterfall` workflow。
- 支持 `stage1` 到 `stage6` 的瀑布编码阶段。
- CLI 支持 `--workflow waterfall` 和从任一阶段续跑。
- 同步更新设计文档和测试。

## 实现内容

- 新增 `core/workflow/waterfall` 控制流。
- 新增瀑布阶段公共 runner 和 `stage1` 到 `stage6` 阶段包。
- 阶段产物统一写入 `.storyc/waterfall/stageX/` 下的 Markdown 文件。
- CLI workflow 分发从单一 `storyc` 扩展为 `storyc` 与 `waterfall`。
- 参数校验按 workflow 分别限制可用 `start-stage`。
- 修复 `screen_test` 对 Go 1.22 不支持 `t.Chdir` 的兼容问题。

## 修改文件清单

- `src/core/cmd/app.go`
- `src/core/cmd/config.go`
- `src/core/cmd/app_test.go`
- `src/core/cmd/config_test.go`
- `src/core/cmd/screen_test.go`
- `src/core/cmd/docs/DESIGN.md`
- `src/core/workflow/waterfall/control_flow.go`
- `src/core/workflow/waterfall/control_flow_test.go`
- `src/core/workflow/waterfall/docs/DESIGN.md`
- `src/core/workflow/waterfall/stages/common/*`
- `src/core/workflow/waterfall/stages/stage1/stage.go`
- `src/core/workflow/waterfall/stages/stage2/stage.go`
- `src/core/workflow/waterfall/stages/stage3/stage.go`
- `src/core/workflow/waterfall/stages/stage4/stage.go`
- `src/core/workflow/waterfall/stages/stage5/stage.go`
- `src/core/workflow/waterfall/stages/stage6/stage.go`

## 验证结果

```text
go test ./... ✅
```
