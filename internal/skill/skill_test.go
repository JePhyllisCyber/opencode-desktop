package skill_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/JePhyllisCyber/AutoAgent/internal/skill"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// countBuiltinSkills returns the number of built-in skills available.
func countBuiltinSkills(t *testing.T) int {
	t.Helper()
	dir := t.TempDir()
	skills, err := skill.List(dir)
	require.NoError(t, err)
	count := 0
	for _, s := range skills {
		if s.Builtin {
			count++
		}
	}
	return count
}

func TestList_OnlyBuiltins(t *testing.T) {
	dir := t.TempDir()
	skills, err := skill.List(dir)
	require.NoError(t, err)
	assert.NotEmpty(t, skills)
	// All should be builtin
	for _, s := range skills {
		assert.True(t, s.Builtin, "expected %q to be builtin", s.Name)
	}
}

func TestList_WithCustomSkills(t *testing.T) {
	dir := t.TempDir()
	writeSkill(t, dir, "custom-skill", "# Custom Skill\nA custom skill")
	// Override a builtin skill ("brainstorming" is one of the 20 builtins)
	writeSkill(t, dir, "brainstorming", "# Custom Brainstorm\nOverrides builtin")

	builtinCount := countBuiltinSkills(t)

	skills, err := skill.List(dir)
	require.NoError(t, err)
	// builtinCount - 1 (brainstorming is overridden) + 2 custom (custom-skill + brainstorming override)
	assert.Len(t, skills, builtinCount+1)

	// Find custom-skill (only custom)
	var customSkill *skill.Skill
	var brainstormingSkill *skill.Skill
	for i := range skills {
		if skills[i].Name == "custom-skill" {
			customSkill = &skills[i]
		}
		if skills[i].Name == "brainstorming" {
			brainstormingSkill = &skills[i]
		}
	}
	require.NotNil(t, customSkill)
	assert.False(t, customSkill.Builtin)
	assert.Equal(t, "Custom Skill", customSkill.Description)

	require.NotNil(t, brainstormingSkill)
	assert.False(t, brainstormingSkill.Builtin)
	assert.Equal(t, "Custom Brainstorm", brainstormingSkill.Description)
}

func TestList_Description_ExtractedFromH1(t *testing.T) {
	dir := t.TempDir()
	writeSkill(t, dir, "myskill", "# My Skill Title\n\nsome content here")

	skills, err := skill.List(dir)
	require.NoError(t, err)
	var found *skill.Skill
	for i := range skills {
		if skills[i].Name == "myskill" {
			found = &skills[i]
		}
	}
	require.NotNil(t, found)
	assert.Equal(t, "My Skill Title", found.Description)
	assert.False(t, found.Builtin)
}

func TestContent_FoundCustom(t *testing.T) {
	dir := t.TempDir()
	writeSkill(t, dir, "myskill", "# Title\nhello world")

	content, err := skill.Content(dir, "myskill")
	require.NoError(t, err)
	assert.Contains(t, content, "hello world")
}

func TestContent_FallbackToBuiltin(t *testing.T) {
	dir := t.TempDir()
	// "brainstorming" is a builtin skill, no custom override
	content, err := skill.Content(dir, "brainstorming")
	require.NoError(t, err)
	assert.Contains(t, content, "brainstorming")
}

func TestContent_CustomOverridesBuiltin(t *testing.T) {
	dir := t.TempDir()
	writeSkill(t, dir, "brainstorming", "# Custom Override\nmy custom content")

	content, err := skill.Content(dir, "brainstorming")
	require.NoError(t, err)
	assert.Equal(t, "# Custom Override\nmy custom content", content)
}

func TestContent_NotFound(t *testing.T) {
	dir := t.TempDir()
	_, err := skill.Content(dir, "nonexistent-skill-xyz")
	assert.Error(t, err)
}

func TestDelete_CustomSkill(t *testing.T) {
	dir := t.TempDir()
	writeSkill(t, dir, "todelete", "# Delete Me")

	err := skill.Delete(dir, "todelete")
	require.NoError(t, err)

	// Should not find it anymore
	_, err = skill.Content(dir, "todelete")
	assert.Error(t, err)
}

func TestDelete_BuiltinBlocked(t *testing.T) {
	dir := t.TempDir()
	err := skill.Delete(dir, "brainstorming")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "built-in")
}

func TestDelete_NotFound(t *testing.T) {
	dir := t.TempDir()
	err := skill.Delete(dir, "nonexistent-skill-xyz")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestDelete_CustomOverrideOfBuiltin(t *testing.T) {
	dir := t.TempDir()
	writeSkill(t, dir, "brainstorming", "# Custom Override")

	// Should succeed: deleting the custom override
	err := skill.Delete(dir, "brainstorming")
	require.NoError(t, err)

	// Fallback to builtin should work now
	content, err := skill.Content(dir, "brainstorming")
	require.NoError(t, err)
	assert.NotEqual(t, "# Custom Override", content)
}

func TestImport(t *testing.T) {
	dir := t.TempDir()
	err := skill.Import(dir, "newskill", "# New Skill\ncontent here")
	require.NoError(t, err)

	content, err := skill.Content(dir, "newskill")
	require.NoError(t, err)
	assert.Equal(t, "# New Skill\ncontent here", content)
}

func TestImport_InvalidName(t *testing.T) {
	dir := t.TempDir()
	err := skill.Import(dir, "../escape", "malicious")
	assert.Error(t, err)
}

func TestBuiltinSkillsCount(t *testing.T) {
	dir := t.TempDir()
	skills, err := skill.List(dir)
	require.NoError(t, err)
	// We expect exactly 20 built-in skills
	builtinCount := 0
	for _, s := range skills {
		if s.Builtin {
			builtinCount++
		}
	}
	assert.Equal(t, 20, builtinCount)
}

func writeSkill(t *testing.T, dataDir, name, content string) {
	t.Helper()
	skillDir := filepath.Join(dataDir, "skills", name)
	require.NoError(t, os.MkdirAll(skillDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(content), 0o644))
}
