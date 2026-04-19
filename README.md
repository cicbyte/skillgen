# skillgen

为开源项目自动生成 [Claude Code](https://docs.anthropic.com/en/docs/claude-code) Skill 的 CLI 工具。

分析目标项目，调用 Claude Code 生成项目专属的 Skill，放入 `skills/` 目录并自动创建链接，使 Claude Code 能直接使用。

## 前置要求

- [Go](https://go.dev/) 1.23+
- [Claude Code](https://docs.anthropic.com/en/docs/claude-code) CLI（已安装并登录）

## 安装

```bash
go install github.com/cicbyte/skillgen@latest
```

或从源码编译：

```bash
git clone https://github.com/cicbyte/skillgen.git
cd skillgen
go build -o skillgen
```

## 使用

```bash
# 在当前目录生成（默认 docs 模式，中文）
skillgen

# 指定项目目录
skillgen /path/to/project

# 指定模式
skillgen --mode dev-rules
skillgen /path/to/project --mode api

# 指定语言
skillgen --lang en
skillgen -l ja

# 自定义 Skill 名称
skillgen -n my-lib

# 强制新建会话，不复用上次上下文
skillgen --fresh

# 查看所有可用模式
skillgen --mode list
```

### 模式说明

| 模式 | Skill 名称 | 用途 |
|------|-----------|------|
| `docs` (默认) | `<project>` | 项目使用指南、安装配置、功能说明 |
| `dev-rules` | `<project>-dev-rules` | 代码规范、架构约定、开发约束 |
| `api` | `<project>-api` | API 端点、参数格式、调用示例 |
| `cli` | `<project>-cli` | CLI 操作指南 + Python 脚本 |
| `onboarding` | `<project>-onboarding` | 环境搭建、开发流程、常见任务 |

### 会话管理

skillgen 自动保存 Claude Code 会话 ID，支持上下文复用和交互接管：

```bash
# 列出所有会话
skillgen session

# 删除当前项目最近会话
skillgen session delete

# 清理所有会话
skillgen session clean

# 用 Claude Code 交互模式接管上次会话，继续修改
skillgen resume                     # 当前项目
skillgen resume /path/to/project    # 指定项目
skillgen resume abc12345            # 指定 session ID
```

### 生成结果

```
your-project/
├── skills/
│   ├── your-project/           # docs 模式
│   │   └── SKILL.md
│   └── your-project-dev-rules/ # dev-rules 模式
│       └── SKILL.md
└── .claude/
    └── skills/
        ├── your-project -> ../../skills/your-project
        └── your-project-dev-rules -> ../../skills/your-project-dev-rules
```

在项目目录中启动 `claude` 即可自动识别和使用生成的 Skill。

## 自定义模式

首次运行时，skillgen 会将内置模板复制到 `~/.cicbyte/skillgen/prompts/`。直接编辑或新增 `.tmpl` 文件即可扩展模式：

```bash
# 查看已有模板
ls ~/.cicbyte/skillgen/prompts/

# 创建自定义模式
cat > ~/.cicbyte/skillgen/prompts/security-audit.tmpl << 'EOF'
你是一个安全审计专家。请为当前项目生成安全审计 Skill。
...
EOF

# 使用
skillgen /path/to/project --mode security-audit
```

模板支持以下变量：

| 变量 | 说明 |
|------|------|
| `{{.SkillName}}` | 生成的 Skill 名称 |
| `{{.OutputDir}}` | Skill 输出目录 |
| `{{.SkillCreatorContent}}` | 内嵌的 Skill Creator 规范 |
| `{{.Language}}` | 生成语言（默认 zh-CN） |

## 权限说明

为全自动生成，skillgen 以 `--dangerously-skip-permissions` 调用 Claude Code，这意味着 Claude Code 在生成过程中拥有完全权限，包括：

- 读取和写入项目中的任意文件
- 执行任意 Shell 命令
- 在项目中创建目录和符号链接

请仅对可信项目使用。如需手动审核，可在生成完成后用 `skillgen resume` 进入交互模式检查和调整。

```
skillgen /path/to/project
  │
  ├─ 1. 扫描项目，提取项目名（go.mod / package.json / Cargo.toml / ...）
  ├─ 2. 加载 prompt 模板（优先用户自定义，fallback 内置）
  ├─ 3. 调用 claude -p 分析项目并生成 SKILL.md
  ├─ 4. 在 skills/<skill-name>/ 创建 Skill 文件
  └─ 5. 在 .claude/skills/<skill-name> 创建链接
```

## License

MIT
