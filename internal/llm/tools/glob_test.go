package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/JePhyllisCyber/AutoAgent/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGlobTool_Info(t *testing.T) {
	tool := NewGlobTool(nil)
	info := tool.Info()

	assert.Equal(t, GlobToolName, info.Name)
	assert.NotEmpty(t, info.Description)
	assert.Contains(t, info.Parameters, "pattern")
	assert.Contains(t, info.Required, "pattern")
}

func TestGlobTool_Run_BasicGlob(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	// Create test files
	files := []string{
		"main.go",
		"utils.go",
		"README.md",
		"subdir/helper.go",
		"subdir/types.go",
	}
	for _, f := range files {
		path := filepath.Join(tempDir, f)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0755))
		require.NoError(t, os.WriteFile(path, []byte("content"), 0644))
	}

	tool := NewGlobTool(nil)
	params := GlobParams{Pattern: "**/*.go", Path: tempDir}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: GlobToolName, Input: string(paramsJSON)})
	require.NoError(t, err)

	assert.Contains(t, resp.Content, "main.go")
	assert.Contains(t, resp.Content, "utils.go")
	assert.Contains(t, resp.Content, "helper.go")
	assert.Contains(t, resp.Content, "types.go")
	assert.NotContains(t, resp.Content, "README.md")
}

func TestGlobTool_Run_EmptyPattern(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	tool := NewGlobTool(nil)
	params := GlobParams{Pattern: ""}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: GlobToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "pattern is required")
}

func TestGlobTool_Run_NoMatches(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	tool := NewGlobTool(nil)
	params := GlobParams{Pattern: "*.xyz", Path: tempDir}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: GlobToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "No files found")
}

func TestGlobTool_Run_SkipsHiddenFiles(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	// Create visible and hidden files
	files := []string{
		"visible.txt",
		".hidden.txt",
	}
	for _, f := range files {
		require.NoError(t, os.WriteFile(filepath.Join(tempDir, f), []byte("x"), 0644))
	}

	tool := NewGlobTool(nil)
	params := GlobParams{Pattern: "*", Path: tempDir}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: GlobToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "visible.txt")
	assert.NotContains(t, resp.Content, ".hidden.txt")
}

func TestGlobTool_Run_InvalidJSON(t *testing.T) {
	tool := NewGlobTool(nil)
	resp, err := tool.Run(context.Background(), ToolCall{Name: GlobToolName, Input: "bad json"})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "error parsing parameters")
}

func TestGlobTool_Run_Truncation(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	// Create more than 100 files
	for i := 0; i < 120; i++ {
		name := filepath.Join(tempDir, "sub", fmt.Sprintf("file_%03d.txt", i))
		require.NoError(t, os.MkdirAll(filepath.Dir(name), 0755))
		require.NoError(t, os.WriteFile(name, []byte("x"), 0644))
	}

	tool := NewGlobTool(nil)
	params := GlobParams{Pattern: "**/*.txt", Path: tempDir}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: GlobToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "truncated")
}
