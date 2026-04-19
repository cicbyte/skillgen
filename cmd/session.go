package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/cicbyte/skillgen/internal/logic"
	"github.com/spf13/cobra"
)

var sessionCmd = &cobra.Command{
	Use:   "session",
	Short: "管理 skillgen 会话",
	Long: `管理 skillgen 与 Claude Code 的会话记录。

用法:
  skillgen session              列出当前项目的会话
  skillgen session delete       删除最近会话
  skillgen session clean        清理所有会话`,
	Args: cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		listSessions("")
	},
}

var sessionDeleteCmd = &cobra.Command{
	Use:   "delete [session-id]",
	Short: "删除指定会话",
	Long: `删除指定会话记录。不传 session-id 时，删除当前项目最近的会话。`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) > 0 {
			deleteBySID(args[0])
			return
		}
		sessions, err := logic.ListSessions()
		if err != nil || len(sessions) == 0 {
			fmt.Println("暂无会话记录")
			return
		}
		s := sessions[0]
		if err := logic.DeleteSession(s.Project); err != nil {
			fmt.Printf("删除失败: %v\n", err)
			return
		}
		fmt.Printf("已删除: %s (%s/%s)\n", s.SessionID[:8], filepath.Base(s.Project), s.Mode)
	},
}

var sessionCleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "清理所有会话记录",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		count, err := logic.CleanSessions()
		if err != nil {
			fmt.Printf("清理失败: %v\n", err)
			return
		}
		if count == 0 {
			fmt.Println("无需清理")
			return
		}
		fmt.Printf("已清理 %d 个会话记录\n", count)
	},
}

var resumeCmd = &cobra.Command{
	Use:   "resume [project-dir | session-id]",
	Short: "用 Claude Code 接管会话",
	Long: `使用 Claude Code 接管 skillgen 会话，等同于 claude --resume <session-id>。

不传参数时，自动选择当前项目最近的会话。
传入目录时，查找该目录最近的会话。
传入 session-id 时，直接恢复指定会话。

示例:
  skillgen resume                    继续当前项目最近的会话
  skillgen resume /path/to/project   继续指定项目的最近会话
  skillgen resume abc12345           继续指定会话`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var sid string
		if len(args) > 0 {
			arg := args[0]
			if info, err := os.Stat(arg); err == nil && info.IsDir() {
				sid = findSessionByProject(arg)
			} else {
				sid = arg
			}
		} else {
			sid = findRecentSession()
		}
		if sid == "" {
			fmt.Println("未找到会话记录，请先运行 skillgen 生成 Skill")
			return
		}

		fmt.Printf("接管会话: %s\n", sid)
		claudeCmd := exec.Command("claude", "--resume", sid)
		claudeCmd.Stdin = os.Stdin
		claudeCmd.Stdout = os.Stdout
		claudeCmd.Stderr = os.Stderr
		claudeCmd.Run()
	},
}

func listSessions(projectDir string) {
	sessions, err := logic.ListSessions()
	if err != nil {
		fmt.Printf("获取会话列表失败: %v\n", err)
		return
	}

	var filtered []logic.SessionRecord
	for _, s := range sessions {
		if projectDir == "" || strings.EqualFold(filepath.Clean(s.Project), filepath.Clean(projectDir)) {
			filtered = append(filtered, s)
		}
	}

	if len(filtered) == 0 {
		if projectDir != "" {
			fmt.Printf("项目 %s 暂无会话记录\n", filepath.Base(projectDir))
		} else {
			fmt.Println("暂无会话记录")
		}
		return
	}

	fmt.Printf("共 %d 个会话：\n\n", len(filtered))
	for _, s := range filtered {
		fmt.Printf("  %s  %s/%s  创建: %s  更新: %s\n",
			s.SessionID[:8], filepath.Base(s.Project), s.Mode, s.CreatedAt, s.UpdatedAt)
	}
	fmt.Println()
}

func findRecentSession() string {
	absDir, err := os.Getwd()
	if err != nil {
		return ""
	}
	return findSessionByProject(absDir)
}

func findSessionByProject(projectDir string) string {
	absDir, err := filepath.Abs(projectDir)
	if err != nil {
		return ""
	}
	sessions, err := logic.ListSessions()
	if err != nil {
		return ""
	}
	for _, s := range sessions {
		if strings.EqualFold(filepath.Clean(s.Project), filepath.Clean(absDir)) {
			return s.SessionID
		}
	}
	return ""
}

func deleteBySID(sid string) {
	sessions, err := logic.ListSessions()
	if err != nil {
		fmt.Printf("获取会话列表失败: %v\n", err)
		return
	}
	for _, s := range sessions {
		if strings.HasPrefix(s.SessionID, sid) {
			if err := logic.DeleteSession(s.Project); err != nil {
				fmt.Printf("删除失败: %v\n", err)
				return
			}
			fmt.Printf("已删除: %s (%s/%s)\n", s.SessionID, filepath.Base(s.Project), s.Mode)
			return
		}
	}
	fmt.Printf("未找到匹配的会话: %s\n", sid)
}

func init() {
	rootCmd.AddCommand(sessionCmd)
	rootCmd.AddCommand(resumeCmd)
	sessionCmd.AddCommand(sessionDeleteCmd)
	sessionCmd.AddCommand(sessionCleanCmd)
}
