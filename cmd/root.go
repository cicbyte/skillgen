package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/cicbyte/skillgen/internal/log"
	"github.com/cicbyte/skillgen/internal/logic"
	"github.com/cicbyte/skillgen/internal/utils"
	"github.com/spf13/cobra"
)

var (
	flagName  string
	flagModel string
	flagMode  string
	flagLang  string
	flagFresh bool
)

var rootCmd = &cobra.Command{
	Use:   "skillgen [project-path]",
	Short: "为项目自动生成 Claude Code Skill",
	Long: `分析项目目录，调用 Claude Code 自动生成项目专属的 Skill。

Skill 将生成到项目根目录下的 skills/<skill-name>/ 子目录中，
并在 .claude/skills/ 中创建链接。

可用模式（--mode）：
  docs        项目使用指南（默认）
  dev-rules   开发规范
  api         API 参考
  cli         CLI 操作脚本
  onboarding  项目上手指南

用户可在 ~/.cicbyte/skillgen/prompts/ 中添加自定义 .tmpl 文件来扩展模式。`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		projectDir := "."
		if len(args) > 0 {
			projectDir = args[0]
		}

		absDir, err := filepath.Abs(projectDir)
		if err != nil {
			fmt.Printf("解析路径失败: %v\n", err)
			os.Exit(1)
		}
		if isRootDir(absDir) {
			fmt.Printf("不能在根目录 %s 运行 skillgen，请指定项目目录\n", absDir)
			os.Exit(1)
		}

		if flagMode == "list" {
			promptsDir := logic.GetPromptsDir()
			_ = logic.InitPrompts(promptsDir)
			modes, err := logic.ListModes(promptsDir)
			if err != nil {
				fmt.Printf("获取模式列表失败: %v\n", err)
				return
			}
			fmt.Println("可用模式：")
			for _, m := range modes {
				marker := ""
				if m == "docs" {
					marker = " (默认)"
				}
				fmt.Printf("  %s%s\n", m, marker)
			}
			return
		}

		if err := logic.GenerateSkill(projectDir, flagName, flagMode, flagModel, flagLang, flagFresh); err != nil {
			fmt.Printf("生成失败: %v\n", err)
		}
	},
}

func isRootDir(absPath string) bool {
	if runtime.GOOS == "windows" {
		volume := filepath.VolumeName(absPath)
		return absPath == volume || absPath == volume+string(filepath.Separator)
	}
	return absPath == string(filepath.Separator)
}

func Execute() {
	defer log.Sync()
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	if err := utils.InitAppDirs(); err != nil {
		fmt.Printf("初始化目录失败: %v\n", err)
		os.Exit(1)
	}
	log.Init(utils.ConfigInstance.GetLogPath())

	rootCmd.Flags().StringVarP(&flagName, "name", "n", "", "自定义项目名（默认从项目自动检测）")
	rootCmd.Flags().StringVarP(&flagModel, "model", "m", "", "使用的 Claude 模型（默认由 Claude Code 决定）")
	rootCmd.Flags().StringVarP(&flagMode, "mode", "", "docs", "生成模式（docs/dev-rules/api/onboarding/自定义）")
	rootCmd.Flags().StringVarP(&flagLang, "lang", "l", "zh-CN", "生成语言（zh-CN/en/ja 等）")
	rootCmd.Flags().BoolVarP(&flagFresh, "fresh", "f", false, "强制新建会话，不复用上次上下文")
	_ = rootCmd.RegisterFlagCompletionFunc("mode", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		promptsDir := logic.GetPromptsDir()
		_ = logic.InitPrompts(promptsDir)
		modes, err := logic.ListModes(promptsDir)
		if err != nil {
			return nil, cobra.ShellCompDirectiveDefault
		}
		var filtered []string
		for _, m := range modes {
			if strings.HasPrefix(m, toComplete) {
				filtered = append(filtered, m)
			}
		}
		return filtered, cobra.ShellCompDirectiveNoFileComp
	})
}
