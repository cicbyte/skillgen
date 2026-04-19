package ui

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/lipgloss"
)

const (
	spinnerChars = "⣾⣽⣻⢿⡿⣟⣯⣷"
	spinnerRate  = 200 * time.Millisecond
)

var (
	brand   = lipgloss.Color("#7D56F4")
	gray    = lipgloss.Color("#888888")
	dimGray = lipgloss.Color("#666666")
	green   = lipgloss.Color("#2ECC71")
	red     = lipgloss.Color("#E74C3C")
	yellow  = lipgloss.Color("#F39C12")
	blue    = lipgloss.Color("#3498DB")

	infoStyle = lipgloss.NewStyle().
			Foreground(gray).
			PaddingLeft(4)

	sessionNewStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#16A085")).
				PaddingLeft(4)

	sessionReuseStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#2980B9")).
				PaddingLeft(4)

	toolReadStyle = lipgloss.NewStyle().
			Foreground(blue).
			PaddingLeft(4)

	toolWriteStyle = lipgloss.NewStyle().
			Foreground(green).
			PaddingLeft(4)

	toolEditStyle = lipgloss.NewStyle().
			Foreground(yellow).
			PaddingLeft(4)

	toolSearchStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#9B59B6")).
			PaddingLeft(4)

	toolBashStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E67E22")).
			PaddingLeft(4)

	toolDefaultStyle = lipgloss.NewStyle().
			Foreground(dimGray).
			PaddingLeft(4)

	successStyle = lipgloss.NewStyle().
			Foreground(green).
			Bold(true).
			PaddingLeft(2)

	errorStyle = lipgloss.NewStyle().
			Foreground(red).
			Bold(true).
			PaddingLeft(2)

	warnStyle = lipgloss.NewStyle().
			Foreground(yellow).
			PaddingLeft(2)

	detailStyle = lipgloss.NewStyle().
			Foreground(gray).
			PaddingLeft(4)

	spinnerTextStyle = lipgloss.NewStyle().
				Foreground(brand)
)

type Renderer struct {
	mu       sync.Mutex
	frame    int
	spinning bool
	done     chan struct{}
	header   string
	cleared  bool
}

func New() *Renderer {
	return &Renderer{
		done: make(chan struct{}),
	}
}

func (r *Renderer) StartHeader(skillName, mode, language, project, sessionStatus string) {
	fmt.Print("\033[?25l")
	r.header = fmt.Sprintf("生成 Skill: %s", skillName)
	r.spinning = true
	go r.spin()

	r.mu.Lock()
	defer r.mu.Unlock()
	fmt.Println()
	fmt.Println(spinnerTextStyle.Render(fmt.Sprintf("  ⣾ %s", r.header)))
	fmt.Println(infoStyle.Render(fmt.Sprintf("模式: %s · 语言: %s · 项目: %s", mode, language, project)))
	if sessionStatus != "" {
		fmt.Println(sessionStatus)
	}
	fmt.Println()
}

func (r *Renderer) ToolUse(name, target string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.clearLine()
	icon, detail := formatToolUse(name, target)
	style := toolStyleFor(name)
	fmt.Println(style.Render(fmt.Sprintf("%s %s", icon, detail)))
}

func (r *Renderer) StopSuccess(skillName, files, link string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.stop()
	fmt.Println()
	fmt.Println(successStyle.Render(fmt.Sprintf("✅ %s 生成完成！", skillName)))
	fmt.Println(detailStyle.Render(fmt.Sprintf("文件: %s", files)))
	fmt.Println(detailStyle.Render(fmt.Sprintf("链接: %s", link)))
	fmt.Println()
}

func (r *Renderer) StopError(err string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.stop()
	fmt.Println()
	fmt.Println(errorStyle.Render(fmt.Sprintf("❌ 生成失败: %s", err)))
	fmt.Println()
}

func (r *Renderer) StopWarn(msg string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.stop()
	fmt.Println()
	fmt.Println(warnStyle.Render(msg))
	fmt.Println()
}

func (r *Renderer) stop() {
	r.spinning = false
	close(r.done)
	r.clearLine()
	fmt.Print("\033[?25h")
}

func (r *Renderer) spin() {
	ticker := time.NewTicker(spinnerRate)
	defer ticker.Stop()

	for {
		select {
		case <-r.done:
			return
		case <-ticker.C:
			r.mu.Lock()
			if !r.spinning {
				r.mu.Unlock()
				return
			}
			char := string(spinnerChars[r.frame%len(spinnerChars)])
			r.frame++
			r.clearLine()
			fmt.Print(spinnerTextStyle.Render(fmt.Sprintf("  %s %s", char, r.header)))
			r.mu.Unlock()
		}
	}
}

func (r *Renderer) clearLine() {
	width := 80
	if w, err := getTerminalWidth(); err == nil && w > 0 {
		width = w
	}
	fmt.Printf("\r%s\r", strings.Repeat(" ", width))
	r.cleared = true
}

func SessionStatusLine(sessionID string) string {
	if sessionID != "" {
		return sessionReuseStyle.Render(fmt.Sprintf("♻ 复用会话: %s", sessionID[:12]))
	}
	return sessionNewStyle.Render("✦ 新建会话")
}

func truncate(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return "..." + string(runes[len(runes)-(max-3):])
}

func formatToolUse(name, target string) (icon, detail string) {
	target = truncate(target, 60)
	switch name {
	case "Read":
		return "📖", fmt.Sprintf("读取 %s", target)
	case "Write":
		return "✏️", fmt.Sprintf("写入 %s", target)
	case "Edit":
		return "✏️", fmt.Sprintf("编辑 %s", target)
	case "Glob":
		return "🔍", fmt.Sprintf("搜索 %s", target)
	case "Grep":
		return "🔍", fmt.Sprintf("搜索 %s", target)
	case "Bash":
		return "▶", fmt.Sprintf("执行 %s", target)
	default:
		return "⚙", name
	}
}

func toolStyleFor(name string) lipgloss.Style {
	switch name {
	case "Read":
		return toolReadStyle
	case "Write":
		return toolWriteStyle
	case "Edit":
		return toolEditStyle
	case "Glob", "Grep":
		return toolSearchStyle
	case "Bash":
		return toolBashStyle
	default:
		return toolDefaultStyle
	}
}
