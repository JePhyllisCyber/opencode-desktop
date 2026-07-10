package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/JePhyllisCyber/AutoAgent/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGrepTool_Info(t *testing.T) {
	tool := NewGrepTool(nil)
	info := tool.Info()

	assert.Equal(t, GrepToolName, info.Name)
	assert.NotEmpty(t, info.Description)
	assert.Contains(t, info.Parameters, "pattern")
	assert.Contains(t, info.Required, "pattern")
}

func TestGrepTool_Run_BasicSearch(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "main.go"), []byte("package main\n\nfunc main() {\n\tfmt.Println(\"hello\")\n}\n"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "util.go"), []byte("package main\n\nfunc helper() {\n\treturn\n}\n"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "readme.txt"), []byte("This is a readme\n"), 0644))

	tool := NewGrepTool(nil)
	params := GrepParams{Pattern: "package main", Path: tempDir}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: GrepToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "main.go")
	assert.Contains(t, resp.Content, "util.go")
}

func TestGrepTool_Run_EmptyPattern(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	tool := NewGrepTool(nil)
	params := GrepParams{Pattern: "", Path: tempDir}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: GrepToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "pattern is required")
}

func TestGrepTool_Run_NoMatches(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "main.go"), []byte("package main\n"), 0644))

	tool := NewGrepTool(nil)
	params := GrepParams{Pattern: "nonexistent_pattern_xyz", Path: tempDir}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: GrepToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "No files found")
}

func TestGrepTool_Run_LiteralText(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "test.go"), []byte("func test() { x.y.z() }\n"), 0644))

	tool := NewGrepTool(nil)
	params := GrepParams{Pattern: "x.y.z", Path: tempDir, LiteralText: true}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: GrepToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "test.go")
}

func TestGrepTool_Run_IncludeFilter(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "main.go"), []byte("import \"fmt\"\n"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "main.js"), []byte("import \"fmt\"\n"), 0644))

	tool := NewGrepTool(nil)
	params := GrepParams{Pattern: "import", Path: tempDir, Include: "*.go"}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: GrepToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "main.go")
	assert.NotContains(t, resp.Content, "main.js")
}

func TestGrepTool_Run_InvalidJSON(t *testing.T) {
	tool := NewGrepTool(nil)
	resp, err := tool.Run(context.Background(), ToolCall{Name: GrepToolName, Input: "bad json"})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "error parsing parameters")
}

func TestEscapeRegexPattern(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "hello"},
		{"x.y", `x\.y`},
		{"a+b", `a\+b`},
		{"a*b", `a\*b`},
		{"(test)", `\(test\)`},
		{"[0-9]", `\[0-9\]`},
		{"a|b", `a\|b`},
		{"^start", `\^start`},
		{"end$", `end\$`},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := escapeRegexPattern(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGlobToRegex(t *testing.T) {
	tests := []struct {
		input    string
		contains string
	}{
		{"*.go", `.*\.` + "go"},
		{"*.{ts,tsx}", `(ts|tsx)`},
		{"test?.txt", `test.` + `\.` + "txt"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := globToRegex(tt.input)
			assert.Contains(t, result, tt.contains)
		})
	}
}
