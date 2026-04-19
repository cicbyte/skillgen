package logic

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/cicbyte/skillgen/embeddata"
	"github.com/cicbyte/skillgen/internal/log"
	"github.com/cicbyte/skillgen/internal/ui"
	"go.uber.org/zap"
)

const defaultMode = "docs"

type promptData struct {
	SkillName           string
	OutputDir           string
	SkillCreatorContent string
	Language            string
}

func getSkillCreatorContent() string {
	return embeddata.SkillCreatorContent +
		"\n\n## Output Patterns\n\n" + embeddata.OutputPatternsContent +
		"\n\n## Workflow Patterns\n\n" + embeddata.WorkflowsContent
}

func GetPromptsDir() string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".cicbyte", "skillgen", "prompts")
	}
	return filepath.Join(os.Getenv("USERPROFILE"), ".cicbyte", "skillgen", "prompts")
}

func InitPrompts(promptsDir string) error {
	if err := os.MkdirAll(promptsDir, 0755); err != nil {
		return fmt.Errorf("创建 prompts 目录失败: %w", err)
	}
	entries, err := os.ReadDir(promptsDir)
	if err != nil {
		return fmt.Errorf("读取 prompts 目录失败: %w", err)
	}
	hasTmpl := false
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".tmpl") {
			hasTmpl = true
			break
		}
	}
	if hasTmpl {
		return nil
	}
	efs := embeddata.GetPromptsFS()
	return fs.WalkDir(efs, "prompts", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(efs, path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(promptsDir, filepath.Base(path)), data, 0644)
	})
}

func ListModes(promptsDir string) ([]string, error) {
	entries, err := os.ReadDir(promptsDir)
	if err != nil {
		return nil, err
	}
	var modes []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".tmpl") {
			modes = append(modes, strings.TrimSuffix(e.Name(), ".tmpl"))
		}
	}
	return modes, nil
}

func LoadPrompt(promptsDir, mode string) (string, error) {
	data, err := os.ReadFile(filepath.Join(promptsDir, mode+".tmpl"))
	if err != nil {
		return "", fmt.Errorf("模式 '%s' 不存在（未找到 %s）", mode, filepath.Join(promptsDir, mode+".tmpl"))
	}
	return string(data), nil
}

func buildPrompt(skillName, outputDir, tmplContent, language string) (string, error) {
	tmpl, err := template.New("prompt").Parse(tmplContent)
	if err != nil {
		return "", fmt.Errorf("解析 Prompt 模板失败: %w", err)
	}
	var buf strings.Builder
	if err := tmpl.Execute(&buf, promptData{
		SkillName:           skillName,
		OutputDir:           outputDir,
		SkillCreatorContent: getSkillCreatorContent(),
		Language:            language,
	}); err != nil {
		return "", fmt.Errorf("渲染 Prompt 失败: %w", err)
	}
	return buf.String(), nil
}

func GenerateSkill(projectDir, customSkillName, mode, model, language string, fresh bool) error {
	absDir, err := filepath.Abs(projectDir)
	if err != nil {
		return fmt.Errorf("解析项目路径失败: %w", err)
	}
	if _, err := os.Stat(absDir); os.IsNotExist(err) {
		return fmt.Errorf("项目目录不存在: %s", absDir)
	}
	if mode == "" {
		mode = defaultMode
	}

	promptsDir := GetPromptsDir()
	if err := InitPrompts(promptsDir); err != nil {
		log.Warn("初始化默认 prompts 失败", zap.Error(err))
	}
	tmplContent, err := LoadPrompt(promptsDir, mode)
	if err != nil {
		return err
	}

	info := ScanProject(absDir)
	baseName := info.Name
	if baseName == "" {
		baseName = info.DirName
	}
	baseName = toKebabCase(baseName)
	if customSkillName != "" {
		baseName = toKebabCase(customSkillName)
	}

	var skillName string
	if mode == defaultMode {
		skillName = baseName
	} else {
		skillName = baseName + "-" + mode
	}

	skillsDir := filepath.Join(absDir, "skills")
	if err := os.MkdirAll(skillsDir, 0755); err != nil {
		return fmt.Errorf("创建 skills 目录失败: %w", err)
	}
	outputDir := filepath.Join(skillsDir, skillName)

	r := ui.New()
	var existingSID string
	if !fresh {
		existingSID = loadSession(absDir)
	}
	sessionStatus := ui.SessionStatusLine(existingSID)
	r.StartHeader(skillName, mode, language, filepath.Base(absDir), sessionStatus)

	prompt, err := buildPrompt(skillName, outputDir, tmplContent, language)
	if err != nil {
		r.StopError(err.Error())
		return err
	}

	args := []string{
		"--output-format", "stream-json",
		"--verbose",
		"--dangerously-skip-permissions",
	}

	if !fresh {
		if sid := loadSession(absDir); sid != "" {
			args = append(args, "--resume", sid)
		}
	}
	args = append(args, "-p", prompt)
	if model != "" {
		args = append(args, "--model", model)
	}

	cmd := exec.Command("claude", args...)
	cmd.Dir = absDir
	stderrFile, err := os.CreateTemp("", "skillgen-stderr-*.log")
	if err == nil {
		cmd.Stderr = stderrFile
		defer os.Remove(stderrFile.Name())
		defer stderrFile.Close()
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		r.StopError(fmt.Sprintf("创建管道失败: %v", err))
		return fmt.Errorf("创建 stdout 管道失败: %w", err)
	}

	if err := cmd.Start(); err != nil {
		r.StopError(fmt.Sprintf("启动失败: %v", err))
		return fmt.Errorf("启动 Claude Code 失败: %w", err)
	}

	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	hasError := false
	sessionID := ""

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var msg map[string]any
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			continue
		}

		msgType, _ := msg["type"].(string)

		switch msgType {
		case "system":
			if sid, ok := msg["session_id"].(string); ok {
				sessionID = sid
			}
		case "assistant":
			if assistant, ok := msg["message"].(map[string]any); ok {
				if content, ok := assistant["content"].([]any); ok {
					for _, block := range content {
						if b, ok := block.(map[string]any); ok {
							blockType, _ := b["type"].(string)
							if blockType == "tool_use" {
								name, _ := b["name"].(string)
								input, _ := b["input"].(map[string]any)
								target := getToolTarget(name, input)
								r.ToolUse(name, target)
							}
						}
					}
				}
			}

		case "result":
			if isError, _ := msg["is_error"].(bool); isError {
				hasError = true
			}
		}
	}

	if err := cmd.Wait(); err != nil {
		r.StopError(fmt.Sprintf("Claude Code 执行出错: %v", err))
		return fmt.Errorf("Claude Code 执行出错: %w", err)
	}

	if hasError {
		r.StopError("Claude Code 报错")
		return fmt.Errorf("Claude Code 报错")
	}

	if sessionID != "" {
		updateSession(absDir, mode, sessionID)
	}

	skillFile := filepath.Join(outputDir, "SKILL.md")
	if _, err := os.Stat(skillFile); os.IsNotExist(err) {
		r.StopWarn("⚠ SKILL.md 未生成，跳过链接创建")
		return nil
	}

	if err := CreateSymlink(absDir, skillName); err != nil {
		r.StopError(fmt.Sprintf("创建链接失败: %v", err))
		return fmt.Errorf("创建链接失败: %w", err)
	}

	r.StopSuccess(skillName, fmt.Sprintf("skills/%s/", skillName), fmt.Sprintf(".claude/skills/%s", skillName))
	return nil
}

func getToolTarget(name string, input map[string]any) string {
	if input == nil {
		return name
	}
	switch name {
	case "Read", "Write", "Edit":
		if p, ok := input["file_path"].(string); ok {
			return p
		}
	case "Glob", "Grep":
		if p, ok := input["pattern"].(string); ok {
			return p
		}
	case "Bash":
		if c, ok := input["command"].(string); ok {
			return c
		}
	}
	return name
}
