package tools

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBannedCommands(t *testing.T) {
	tests := []struct {
		command  string
		isBanned bool
	}{
		{"curl http://example.com", true},
		{"wget http://example.com", true},
		{"nc -l 8080", true},
		{"CURL http://example.com", true}, // case insensitive
		{"ls -la", false},
		{"echo hello", false},
		{"go test ./...", false},
		{"git status", false},
	}

	for _, tt := range tests {
		t.Run(tt.command, func(t *testing.T) {
			assert.Equal(t, tt.isBanned, isBannedCommand(tt.command))
		})
	}
}

func isBannedCommand(cmd string) bool {
	baseCmd := cmd
	for i, r := range cmd {
		if r == ' ' {
			baseCmd = cmd[:i]
			break
		}
	}
	for _, banned := range bannedCommands {
		if strings.EqualFold(baseCmd, banned) {
			return true
		}
	}
	return false
}

func TestSafeReadOnlyCommands(t *testing.T) {
	tests := []struct {
		command string
		isSafe  bool
	}{
		{"ls", true},
		{"echo hello", true},
		{"pwd", true},
		{"git status", true},
		{"git log --oneline", true},
		{"go version", true},
		{"go test ./...", true},
		{"rm -rf /", false},
		{"curl example.com", false},
		{"npm install", false},
		{"python script.py", false},
	}

	for _, tt := range tests {
		t.Run(tt.command, func(t *testing.T) {
			assert.Equal(t, tt.isSafe, isSafeReadOnlyCmd(tt.command))
		})
	}
}

func isSafeReadOnlyCmd(cmd string) bool {
	cmdLower := strings.ToLower(cmd)
	for _, safe := range safeReadOnlyCommands {
		if strings.HasPrefix(cmdLower, strings.ToLower(safe)) {
			if len(cmdLower) == len(safe) || cmdLower[len(safe)] == ' ' || cmdLower[len(safe)] == '-' {
				return true
			}
		}
	}
	return false
}

func TestTruncateOutput_ShortContent(t *testing.T) {
	content := "short output"
	result := truncateOutput(content)
	assert.Equal(t, content, result)
}

func TestTruncateOutput_LongContent(t *testing.T) {
	content := ""
	for i := 0; i < MaxOutputLength+1000; i++ {
		content += "x"
	}
	result := truncateOutput(content)
	assert.Contains(t, result, "truncated")
	assert.LessOrEqual(t, len(result), MaxOutputLength+100)
}

func TestTruncateOutput_ExactLimit(t *testing.T) {
	content := ""
	for i := 0; i < MaxOutputLength; i++ {
		content += "x"
	}
	result := truncateOutput(content)
	assert.Equal(t, content, result)
	assert.NotContains(t, result, "truncated")
}

func TestBashTool_Info(t *testing.T) {
	tool := NewBashTool(nil)
	info := tool.Info()

	assert.Equal(t, BashToolName, info.Name)
	assert.NotEmpty(t, info.Description)
	assert.Contains(t, info.Parameters, "command")
	assert.Contains(t, info.Required, "command")
}
