package fileutil

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSkipHidden_HiddenFiles(t *testing.T) {
	tests := []struct {
		path     string
		expected bool
	}{
		{filepath.Join("dir", ".hidden"), true},
		{filepath.Join("dir", "visible.txt"), false},
		{filepath.Join("dir", "__pycache__", "file.pyc"), true},
		{filepath.Join("node_modules", "package"), true},
		{filepath.Join(".git", "config"), true},
		{filepath.Join("src", "main.go"), false},
		{filepath.Join("vendor", "pkg"), true},
		{filepath.Join("dist", "bundle.js"), true},
		{filepath.Join("build", "output"), true},
		{filepath.Join("target", "classes"), true},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			result := SkipHidden(tt.path)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSkipHidden_CurrentDir(t *testing.T) {
	// "." should not be skipped
	result := SkipHidden(".")
	assert.False(t, result)
}

func TestGlobWithDoublestar_BasicGlob(t *testing.T) {
	tempDir := t.TempDir()

	// Create test files
	require.NoError(t, os.MkdirAll(filepath.Join(tempDir, "sub"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "main.go"), []byte("package main"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "sub", "helper.go"), []byte("package main"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "readme.md"), []byte("# Readme"), 0644))

	matches, truncated, err := GlobWithDoublestar("*.go", tempDir, 100)
	require.NoError(t, err)
	assert.False(t, truncated)

	found := false
	for _, m := range matches {
		if filepath.Base(m) == "main.go" {
			found = true
			break
		}
	}
	assert.True(t, found, "should find main.go")
}

func TestGlobWithDoublestar_RecursiveGlob(t *testing.T) {
	tempDir := t.TempDir()

	require.NoError(t, os.MkdirAll(filepath.Join(tempDir, "a", "b"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "a", "file.go"), []byte("x"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "a", "b", "deep.go"), []byte("x"), 0644))

	matches, _, err := GlobWithDoublestar("**/*.go", tempDir, 100)
	require.NoError(t, err)

	assert.GreaterOrEqual(t, len(matches), 2)
}

func TestGlobWithDoublestar_Truncation(t *testing.T) {
	tempDir := t.TempDir()

	// Create many files
	require.NoError(t, os.MkdirAll(filepath.Join(tempDir, "files"), 0755))
	for i := 0; i < 120; i++ {
		name := filepath.Join(tempDir, "files", fmt.Sprintf("file_%03d.txt", i))
		require.NoError(t, os.WriteFile(name, []byte("x"), 0644))
	}

	matches, truncated, err := GlobWithDoublestar("**/*.txt", tempDir, 10)
	require.NoError(t, err)
	assert.True(t, truncated)
	assert.Len(t, matches, 10)
}

func TestGlobWithDoublestar_NoMatches(t *testing.T) {
	tempDir := t.TempDir()

	matches, truncated, err := GlobWithDoublestar("*.xyz", tempDir, 100)
	require.NoError(t, err)
	assert.False(t, truncated)
	assert.Len(t, matches, 0)
}

func TestGetRgCmd(t *testing.T) {
	// rgPath is set during init; on systems without rg, this returns nil
	cmd := GetRgCmd("*.go")
	if rgPath != "" {
		assert.NotNil(t, cmd)
	} else {
		assert.Nil(t, cmd)
	}
}

func TestGetFzfCmd(t *testing.T) {
	cmd := GetFzfCmd("test")
	if fzfPath != "" {
		assert.NotNil(t, cmd)
	} else {
		assert.Nil(t, cmd)
	}
}
