package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JePhyllisCyber/AutoAgent/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestViewTool_Info(t *testing.T) {
	tool := NewViewTool(nil, nil)
	info := tool.Info()

	assert.Equal(t, ViewToolName, info.Name)
	assert.NotEmpty(t, info.Description)
	assert.Contains(t, info.Parameters, "file_path")
	assert.Contains(t, info.Required, "file_path")
}

func TestViewTool_Run_ReadFile(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	content := "line1\nline2\nline3\n"
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "test.txt"), []byte(content), 0644))

	tool := NewViewTool(nil, nil)
	params := ViewParams{FilePath: filepath.Join(tempDir, "test.txt")}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: ViewToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "line1")
	assert.Contains(t, resp.Content, "line2")
	assert.Contains(t, resp.Content, "line3")
}

func TestViewTool_Run_WithOffset(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	content := "line1\nline2\nline3\nline4\nline5\n"
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "test.txt"), []byte(content), 0644))

	tool := NewViewTool(nil, nil)
	params := ViewParams{FilePath: filepath.Join(tempDir, "test.txt"), Offset: 2}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: ViewToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.NotContains(t, resp.Content, "line1")
	assert.NotContains(t, resp.Content, "line2")
	assert.Contains(t, resp.Content, "line3")
	assert.Contains(t, resp.Content, "line4")
}

func TestViewTool_Run_WithLimit(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	var lines []string
	for i := 0; i < 100; i++ {
		lines = append(lines, "content line")
	}
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "big.txt"), []byte(strings.Join(lines, "\n")), 0644))

	tool := NewViewTool(nil, nil)
	params := ViewParams{FilePath: filepath.Join(tempDir, "big.txt"), Limit: 5}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: ViewToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "more lines")
}

func TestViewTool_Run_FileNotFound(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	tool := NewViewTool(nil, nil)
	params := ViewParams{FilePath: filepath.Join(tempDir, "nonexistent.txt")}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: ViewToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "not found")
}

func TestViewTool_Run_DirectoryPath(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	tool := NewViewTool(nil, nil)
	params := ViewParams{FilePath: tempDir}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: ViewToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "directory")
}

func TestViewTool_Run_EmptyPath(t *testing.T) {
	tool := NewViewTool(nil, nil)
	params := ViewParams{FilePath: ""}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: ViewToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "required")
}

func TestViewTool_Run_TooLarge(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	// Create a file larger than MaxReadSize (250KB)
	bigContent := strings.Repeat("x", MaxReadSize+100)
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "big.txt"), []byte(bigContent), 0644))

	tool := NewViewTool(nil, nil)
	params := ViewParams{FilePath: filepath.Join(tempDir, "big.txt")}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: ViewToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "too large")
}

func TestViewTool_Run_ImageFile(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	// Create a minimal PNG-like file
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "photo.png"), []byte("fake png data"), 0644))

	tool := NewViewTool(nil, nil)
	params := ViewParams{FilePath: filepath.Join(tempDir, "photo.png")}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: ViewToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "image")
}

func TestViewTool_Run_InvalidJSON(t *testing.T) {
	tool := NewViewTool(nil, nil)
	resp, err := tool.Run(context.Background(), ToolCall{Name: ViewToolName, Input: "bad json"})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "error parsing parameters")
}

func TestViewTool_Run_SuggestionOnTypo(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "main.go"), []byte("package main\n"), 0644))

	tool := NewViewTool(nil, nil)
	params := ViewParams{FilePath: filepath.Join(tempDir, "main.gox")}
	paramsJSON, err := json.Marshal(params)
	require.NoError(t, err)

	resp, err := tool.Run(context.Background(), ToolCall{Name: ViewToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "Did you mean")
	assert.Contains(t, resp.Content, "main.go")
}

func TestIsImageFile(t *testing.T) {
	tests := []struct {
		path     string
		expected bool
		imgType  string
	}{
		{"photo.jpg", true, "JPEG"},
		{"photo.jpeg", true, "JPEG"},
		{"icon.png", true, "PNG"},
		{"anim.gif", true, "GIF"},
		{"img.bmp", true, "BMP"},
		{"logo.svg", true, "SVG"},
		{"photo.webp", true, "WebP"},
		{"main.go", false, ""},
		{"readme.txt", false, ""},
		{"archive.zip", false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			isImg, imgType := isImageFile(tt.path)
			assert.Equal(t, tt.expected, isImg)
			if tt.expected {
				assert.Equal(t, tt.imgType, imgType)
			}
		})
	}
}

func TestAddLineNumbers(t *testing.T) {
	result := addLineNumbers("hello\nworld", 1)
	assert.Contains(t, result, "|hello")
	assert.Contains(t, result, "|world")
}

func TestAddLineNumbers_EmptyContent(t *testing.T) {
	result := addLineNumbers("", 1)
	assert.Equal(t, "", result)
}

func TestReadTextFile_LongLines(t *testing.T) {
	tempDir := t.TempDir()
	longLine := strings.Repeat("x", MaxLineLength+100)
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "long.txt"), []byte(longLine+"\nshort\n"), 0644))

	content, _, err := readTextFile(filepath.Join(tempDir, "long.txt"), 0, 10)
	require.NoError(t, err)
	assert.Contains(t, content, "...")
	assert.Contains(t, content, "short")
}
