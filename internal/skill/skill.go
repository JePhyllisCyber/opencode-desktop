package skill

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Skill struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Builtin     bool   `json:"builtin"`
}

func skillsDir(dataDir string) string {
	return filepath.Join(dataDir, "skills")
}

func skillPath(dataDir, name string) string {
	return filepath.Join(skillsDir(dataDir), name, "SKILL.md")
}

func validateName(name string) error {
	if name == "" {
		return errors.New("skill name must not be empty")
	}
	if strings.Contains(name, "..") || strings.ContainsAny(name, "/\\") {
		return fmt.Errorf("invalid skill name: %q", name)
	}
	return nil
}

func extractDescription(content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "# ") {
			return strings.TrimPrefix(line, "# ")
		}
		return line
	}
	return ""
}

// List returns all skills: user custom (from filesystem) merged with built-in (from embed).
// Custom skills override built-in skills with the same name.
func List(dataDir string) ([]Skill, error) {
	// User custom skills (from filesystem)
	custom, _ := listCustom(dataDir)

	// Built-in skills (from embed)
	builtins, _ := builtinSkills()

	// Merge: custom overrides builtin with same name
	seen := make(map[string]bool)
	var result []Skill
	for _, s := range custom {
		seen[s.Name] = true
		result = append(result, s)
	}
	for _, s := range builtins {
		if !seen[s.Name] {
			result = append(result, s)
		}
	}
	if len(result) == 0 {
		return []Skill{}, nil
	}
	return result, nil
}

func listCustom(dataDir string) ([]Skill, error) {
	dir := skillsDir(dataDir)
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading skills directory: %w", err)
	}
	var skills []Skill
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		mdPath := filepath.Join(dir, name, "SKILL.md")
		data, err := os.ReadFile(mdPath)
		if err != nil {
			continue
		}
		skills = append(skills, Skill{
			Name:        name,
			Description: extractDescription(string(data)),
			Builtin:     false,
		})
	}
	return skills, nil
}

func builtinSkills() ([]Skill, error) {
	entries, err := fs.ReadDir(builtinFS, "builtin")
	if err != nil {
		return nil, err
	}
	var skills []Skill
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		data, err := fs.ReadFile(builtinFS, "builtin/"+name+"/SKILL.md")
		if err != nil {
			continue
		}
		skills = append(skills, Skill{
			Name:        name,
			Description: extractDescription(string(data)),
			Builtin:     true,
		})
	}
	return skills, nil
}

func builtinContent(name string) (string, error) {
	data, err := fs.ReadFile(builtinFS, "builtin/"+name+"/SKILL.md")
	if err != nil {
		return "", fmt.Errorf("builtin skill %q not found", name)
	}
	return string(data), nil
}

// Content returns the full SKILL.md content for the named skill.
// It looks up user custom skills first, falling back to built-in skills.
func Content(dataDir, name string) (string, error) {
	if err := validateName(name); err != nil {
		return "", err
	}
	// Try user custom first
	data, err := os.ReadFile(skillPath(dataDir, name))
	if err == nil {
		return string(data), nil
	}
	// Fallback to built-in
	return builtinContent(name)
}

// Delete removes a skill's directory permanently.
// Built-in skills cannot be deleted; user custom overrides of built-in skills can be deleted.
func Delete(dataDir, name string) error {
	if err := validateName(name); err != nil {
		return err
	}
	// Check if it's a builtin-only skill (no custom override)
	customPath := skillPath(dataDir, name)
	_, customErr := os.Stat(customPath)
	if os.IsNotExist(customErr) {
		// No custom version exists; check if it's builtin
		if _, err := fs.ReadFile(builtinFS, "builtin/"+name+"/SKILL.md"); err == nil {
			return fmt.Errorf("cannot delete built-in skill %q", name)
		}
		return fmt.Errorf("skill %q not found", name)
	}
	// Custom skill exists, delete it
	dir := filepath.Join(skillsDir(dataDir), name)
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("deleting skill %q: %w", name, err)
	}
	return nil
}

// Import creates or overwrites a skill's SKILL.md with the given content.
func Import(dataDir, name, content string) error {
	if err := validateName(name); err != nil {
		return err
	}
	dir := filepath.Join(skillsDir(dataDir), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating skill directory: %w", err)
	}
	return os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644)
}
