package logic

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/cicbyte/skillgen/internal/log"
	"go.uber.org/zap"
)

func CreateSymlink(projectDir, skillName string) error {
	claudeSkillsDir := filepath.Join(projectDir, ".claude", "skills")
	if err := os.MkdirAll(claudeSkillsDir, 0755); err != nil {
		return fmt.Errorf("创建 .claude/skills 目录失败: %w", err)
	}

	linkPath := filepath.Join(claudeSkillsDir, skillName)
	targetPath := filepath.Join(projectDir, "skills", skillName)

	if _, err := os.Lstat(linkPath); err == nil {
		os.Remove(linkPath)
		log.Info("移除已存在的链接", zap.String("path", linkPath))
	}

	var err error
	if runtime.GOOS == "windows" {
		err = createJunction(targetPath, linkPath)
	} else {
		relTarget := filepath.Join("..", "..", "skills", skillName)
		err = os.Symlink(relTarget, linkPath)
	}

	if err != nil {
		return fmt.Errorf("创建链接失败: %w", err)
	}

	log.Info("链接创建成功",
		zap.String("link", linkPath),
		zap.String("target", skillName),
	)
	return nil
}

func createJunction(target, link string) error {
	cmd := exec.Command("cmd", "/c", "mklink", "/J", link, target)
	cmd.Stderr = nil
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("mklink /J 失败: %s: %w", string(output), err)
	}
	return nil
}
