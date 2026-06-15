# 补充构建与安装脚本

| 字段 | 内容 |
| --- | --- |
| 编号 | 005 |
| 类型 | chore |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

当前项目需要便捷构建 CLI，并安装到用户本地命令目录。

## 目标

- 提供根目录构建脚本。
- 提供安装到 `~/.local/bin/` 的脚本。

## 实现内容

- 新增 `build.sh`，构建 `src` 模块并输出到 `bin/storyc`。
- 新增 `install.sh`，复用构建脚本并安装到 `${HOME}/.local/bin/storyc`。
- 支持通过 `INSTALL_DIR` 覆盖安装目录。

## 修改文件清单

- `build.sh`
- `install.sh`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache ./build.sh` 通过。
- `GOCACHE=/tmp/storyc/go-cache ./install.sh` 通过，已安装到 `/root/.local/bin/storyc`。
