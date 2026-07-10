package prompt

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/JePhyllisCyber/AutoAgent/internal/config"
	"github.com/JePhyllisCyber/AutoAgent/internal/llm/models"
	"github.com/JePhyllisCyber/AutoAgent/internal/logging"
	"github.com/JePhyllisCyber/AutoAgent/internal/skill"
)

func GetAgentPrompt(agentName config.AgentName, provider models.ModelProvider) string {
	basePrompt := ""
	switch agentName {
	case config.AgentCoder:
		basePrompt = CoderPrompt(provider)
		if section := getAvailableSkillsSection(); section != "" {
			basePrompt += "\n\n" + section
		}
	case config.AgentTitle:
		basePrompt = TitlePrompt(provider)
	case config.AgentTask:
		basePrompt = TaskPrompt(provider)
	case config.AgentSummarizer:
		basePrompt = SummarizerPrompt(provider)
	default:
		basePrompt = "You are a helpful assistant"
	}

	if agentName == config.AgentCoder || agentName == config.AgentTask {
		// Add context from project-specific instruction files if they exist
		contextContent := getContextFromPaths()
		logging.Debug("Context content", "Context", contextContent)
		if contextContent != "" {
			return fmt.Sprintf("%s\n\n# Project-Specific Context\n Make sure to follow the instructions in the context below\n%s", basePrompt, contextContent)
		}
	}
	return basePrompt
}

var (
	onceContext    sync.Once
	contextContent string
)

func getContextFromPaths() string {
	onceContext.Do(func() {
		var (
			cfg          = config.Get()
			workDir      = cfg.WorkingDir
			contextPaths = cfg.ContextPaths
		)

		contextContent = processContextPaths(workDir, contextPaths)
	})

	return contextContent
}

func processContextPaths(workDir string, paths []string) string {
	// Process sequentially in config order so the injected context is
	// DETERMINISTIC. The previous implementation raced one goroutine per path
	// into an unbuffered channel, so the order of context files in the prompt
	// depended on scheduler timing (flaky across OSes). Directory entries are
	// still visited in lexical order by WalkDir. Context loading runs once
	// (sync.Once) over a handful of files, so the loss of concurrency is
	// negligible.
	processedFiles := make(map[string]bool)
	var results []string

	process := func(fullPath string) {
		lowerPath := strings.ToLower(fullPath)
		if processedFiles[lowerPath] {
			return
		}
		processedFiles[lowerPath] = true
		if result := processFile(fullPath); result != "" {
			results = append(results, result)
		}
	}

	for _, p := range paths {
		if strings.HasSuffix(p, "/") {
			_ = filepath.WalkDir(filepath.Join(workDir, p), func(path string, d os.DirEntry, err error) error {
				if err != nil {
					return nil // skip unreadable entries (best-effort)
				}
				if !d.IsDir() {
					process(path)
				}
				return nil
			})
		} else {
			process(filepath.Join(workDir, p))
		}
	}

	return strings.Join(results, "\n")
}

func processFile(filePath string) string {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return ""
	}
	return "# From:" + filePath + "\n" + string(content)
}

func getAvailableSkillsSection() string {
	cfg := config.Get()
	if cfg == nil {
		return ""
	}
	skills, err := skill.List(cfg.Data.Directory)
	if err != nil || len(skills) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("## Available Skills\n\n")
	for _, s := range skills {
		sb.WriteString("- **")
		sb.WriteString(s.Name)
		sb.WriteString("**: ")
		sb.WriteString(s.Description)
		sb.WriteString("\n")
	}
	sb.WriteString("\nUse the `use_skill` tool with the skill name when a skill's workflow would help.")
	return sb.String()
}
