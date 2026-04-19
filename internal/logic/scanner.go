package logic

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/cicbyte/skillgen/internal/log"
	"go.uber.org/zap"
)

type ProjectInfo struct {
	DirName string
	Name    string
}

func ScanProject(projectDir string) ProjectInfo {
	info := ProjectInfo{
		DirName: filepath.Base(projectDir),
	}

	scanners := []func(string) string{
		scanGoMod,
		scanPackageJSON,
		scanCargoToml,
		scanPyProject,
		scanSetupPy,
	}

	for _, scanner := range scanners {
		if name := scanner(projectDir); name != "" {
			info.Name = name
			break
		}
	}

	log.Info("项目扫描完成",
		zap.String("dir", info.DirName),
		zap.String("name", info.Name),
	)

	return info
}

func scanGoMod(dir string) string {
	path := filepath.Join(dir, "go.mod")
	return readFirstLineField(path, "module ", func(line string) string {
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			mod := parts[1]
			if idx := strings.LastIndex(mod, "/"); idx >= 0 {
				return mod[idx+1:]
			}
			return mod
		}
		return ""
	})
}

func scanPackageJSON(dir string) string {
	path := filepath.Join(dir, "package.json")
	return readJSONField(path, "name")
}

func scanCargoToml(dir string) string {
	path := filepath.Join(dir, "Cargo.toml")
	return readFirstLineField(path, "name", func(line string) string {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, `"`) {
			name := strings.Trim(line, `"`)
			if idx := strings.LastIndex(name, "/"); idx >= 0 {
				return name[idx+1:]
			}
			return name
		}
		if strings.HasPrefix(line, "'") {
			name := strings.Trim(line, "'")
			return name
		}
		return ""
	})
}

func scanPyProject(dir string) string {
	path := filepath.Join(dir, "pyproject.toml")
	return readTOMLField(path, "name")
}

func scanSetupPy(dir string) string {
	path := filepath.Join(dir, "setup.py")
	return readFirstLineField(path, "name", func(line string) string {
		line = strings.TrimSpace(line)
		line = strings.Trim(line, `"'`)
		if idx := strings.LastIndex(line, "/"); idx >= 0 {
			return line[idx+1:]
		}
		return line
	})
}

func readFirstLineField(path, prefix string, extract func(string) string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, prefix) {
			if result := extract(line); result != "" {
				return result
			}
		}
	}
	return ""
}

func readJSONField(path, field string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return ""
	}
	if v, ok := result[field].(string); ok {
		return v
	}
	return ""
}

func readTOMLField(path, field string) string {
	return readFirstLineField(path, field+" ", func(line string) string {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, `"`) {
			return strings.Trim(line, `"`)
		}
		if strings.HasPrefix(line, "'") {
			return strings.Trim(line, "'")
		}
		return ""
	})
}

func toKebabCase(s string) string {
	s = strings.ToLower(s)
	var result []rune
	for _, r := range s {
		if r == '_' || r == ' ' || r == '.' || r == '/' {
			if len(result) > 0 && result[len(result)-1] != '-' {
				result = append(result, '-')
			}
		} else {
			result = append(result, r)
		}
	}
	return strings.Trim(string(result), "-")
}
