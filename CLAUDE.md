# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 项目概述

skillgen (Skill Generator) 是一个 Go CLI 工具，为开源项目自动生成 Claude Code Skill。它不调用 AI API，而是通过 `os/exec` 调用 `claude` CLI（`--output-format stream-json`）分析目标项目并生成 SKILL.md。

## 构建和开发

```bash
go build -o skillgen        # Linux/macOS
go build -o skillgen.exe    # Windows
go mod tidy                  # 整理依赖
go vet ./...                 # 静态检查
```

项目目前没有测试文件。

## 架构

### 核心数据流

`cmd/root.go` 接收参数 → `logic.Scanner` 提取项目名 → `logic.Generator` 加载模板、渲染 prompt、调用 `claude -p`、解析 stream-json 输出 → `logic.CreateSymlink` 在 `.claude/skills/` 创建链接。

### 内嵌资源系统（embeddata）

`embeddata/` 使用 Go embed 将所有 prompt 模板和 Skill Creator 规范打包进二进制。首次运行时，`InitPrompts()` 将内置 `.tmpl` 文件复制到 `~/.cicbyte/skillgen/prompts/`，后续优先从用户目录加载（不覆盖已有文件），允许用户自定义或新增模式。

模板变量：`{{.SkillName}}`、`{{.OutputDir}}`、`{{.SkillCreatorContent}}`、`{{.Language}}`

### 会话系统

`session.go` 将 Claude Code 的 session_id 持久化到 `~/.cicbyte/skillgen/sessions/<project>.json`。生成时通过 `--resume` 传递 session_id 实现上下文复用，`skillgen resume` 可用交互模式接管会话继续修改。

### 跨平台链接

`symlink.go` 在 Windows 使用 `cmd /c mklink /J`（目录 junction，无需管理员权限），Unix 使用相对路径 symlink。

### 平台相关构建

`internal/ui/` 中 `tty_windows.go` 和 `tty_unix.go` 通过 Go build tags 分离终端宽度获取逻辑。

## 关键约定

- 日志仅写文件（`~/.cicbyte/skillgen/logs/`），不输出到终端；终端输出通过 `internal/ui/renderer.go` 的 lipgloss 组件
- `embeddata/` 必须在项目根目录（Go embed 不支持 `../` 跳出包目录）
- 模式命名：docs 模式 Skill 名为纯项目名，其他模式加 `-mode` 后缀
- CI 通过 GitHub Actions 在 tag push 时触发，构建 Windows/Linux/macOS 三平台二进制
- 版本信息通过 ldflags 注入（`main.Version`, `main.GitCommit`, `main.BuildTime`），当前版本见 `VERSION` 文件

## 用户目录结构

```
~/.cicbyte/skillgen/
├── prompts/        # 用户自定义模板（.tmpl 文件）
├── sessions/       # 会话记录（JSON 文件）
└── logs/           # 运行日志（按日期轮转）
```
