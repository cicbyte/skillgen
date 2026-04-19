package embeddata

import (
	"embed"
	"io/fs"
)

//go:embed skill-creator/SKILL.md
var SkillCreatorContent string

//go:embed skill-creator/references/output-patterns.md
var OutputPatternsContent string

//go:embed skill-creator/references/workflows.md
var WorkflowsContent string

//go:embed prompts/*.tmpl
var promptsFS embed.FS

func GetPromptsFS() fs.FS {
	return promptsFS
}
