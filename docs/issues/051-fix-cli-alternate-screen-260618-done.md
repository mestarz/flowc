# 使用 alternate screen 避免 CLI 重复帧污染历史

| 字段 | 内容 |
| --- | --- |
| 编号 | 051 |
| 类型 | fix |
| 状态 | done |
| 时间 | 2026-06-18 |

## 背景

CLI 状态界面每次重绘都会在普通终端缓冲区输出一整屏内容。虽然画面会清屏刷新，但 scrollback 里仍会留下大量重复帧，开发者向上翻时很难找到真实历史输出。

## 目标

- 让独占状态界面的重复重绘不污染普通 scrollback。
- 保留 `.storyc/logs/ui_events.log` 作为完整 UI 事件追溯来源。
- 执行结束后回到普通终端缓冲区，并输出明确结束提示。

## 实现内容

- screen 启动时写入 `\x1b[?1049h` 进入 alternate screen。
- screen 结束时写入 `\x1b[?1049l` 退出 alternate screen，再打印 `storyc 结束`。
- 将清屏序列抽成常量，保留原有分组重绘逻辑。
- 增加单元测试覆盖进入和退出 alternate screen。
- 更新 CLI 状态界面设计文档和项目规则。

## 修改文件清单

- `src/core/cmd/screen.go`
- `src/core/cmd/screen_test.go`
- `src/core/cmd/docs/DESIGN.md`
- `rules/cli-status-screen.md`
- `docs/issues/051-fix-cli-alternate-screen-260618-done.md`

## 验证结果

- `cd src && env GOCACHE=/tmp/storyc-go-build go test ./core/cmd` 通过。
