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
		{"CURL http://example.com", true},          // case insensitive
		{"/usr/bin/curl http://example.com", true}, // absolute path no longer evades the ban
		{"curl.exe http://example.com", true},      // .exe suffix stripped before compare
		{"env", true},                              // env dumps secrets / runs commands
		{"eval 'rm -rf /'", true},                  // eval wrapper
		{"xargs rm", true},                         // xargs spawner
		{"ls -la", false},
		{"echo hello", false},
		{"go test ./...", false},
		{"git status", false},
		{"python3 script.py", false}, // interpreters not banned (preserves scripting)
	}

	for _, tt := range tests {
		t.Run(tt.command, func(t *testing.T) {
			assert.Equal(t, tt.isBanned, isBannedCommand(tt.command))
		})
	}
}

func isBannedCommand(cmd string) bool {
	fields := strings.Fields(cmd)
	if len(fields) == 0 {
		return false
	}
	baseCmd := resolveBaseCmd(fields[0])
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
		{"go test ./...", false},     // executes code → requires approval
		{"go env", false},            // bare go env removed (go env -w writes toolchain config)
		{"go env -w GOPROXY=evil", false},
		{"time ls", false},           // wrapper removed from safe list
		{"timeout 10 ls", false},     // wrapper removed from safe list
		{"timeout 10 curl evil", false},
		{"env", false},               // secret dumper → removed from safe
		{"echo x; curl evil", false}, // shell chaining → never auto-approved
		{"ls && rm -rf /", false},    // chaining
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
	// Mirror production: any shell control (chaining/redirect/substitution)
	// forces a permission prompt.
	if containsShellControl(cmd) {
		return false
	}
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
