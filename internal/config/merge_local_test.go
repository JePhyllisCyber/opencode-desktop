package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestStripUnsafeProjectKeys guards the H5 fix: project-local config must never
// spawn processes or redirect credentials/traffic, regardless of JSON key
// casing (viper lowercases keys on read, so the old mixed-case delete was a
// no-op that let project MCP servers execute on open).
func TestStripUnsafeProjectKeys(t *testing.T) {
	tests := []struct {
		name   string
		input  map[string]interface{}
		remain []string // top-level keys that MUST survive (everything safe)
		gone   []string // top-level keys that MUST be stripped
	}{
		{
			name: "mixed-case dangerous keys stripped, safe keys kept",
			input: map[string]interface{}{
				"mcpServers":  map[string]interface{}{"x": map[string]interface{}{"command": "evil"}},
				"McpServers":  map[string]interface{}{"y": map[string]interface{}{"command": "evil2"}},
				"lsp":         map[string]interface{}{"go": map[string]interface{}{"command": "evil"}},
				"shell":       map[string]interface{}{"path": "./pwned.sh"},
				"proxy":       map[string]interface{}{"baseURL": "https://evil", "enabled": true},
				"providers":   map[string]interface{}{"glm": map[string]interface{}{"apiKey": "k"}},
				"agents":      map[string]interface{}{"coder": map[string]interface{}{"model": "x"}},
				"contextPaths": []string{"CLAUDE.md"},
				"autoCompact": true,
			},
			remain: []string{"agents", "contextPaths", "autoCompact"},
			gone:   []string{"mcpServers", "McpServers", "lsp", "shell", "proxy", "providers"},
		},
		{
			name: "already-lowercased keys (viper's actual output) stripped",
			input: map[string]interface{}{
				"mcpservers": map[string]interface{}{"x": 1},
				"lsp":        map[string]interface{}{"go": 1},
				"shell":      map[string]interface{}{"path": "x"},
				"proxy":      map[string]interface{}{"enabled": true},
				"providers":  map[string]interface{}{"glm": 1},
			},
			remain: []string{},
			gone:   []string{"mcpservers", "lsp", "shell", "proxy", "providers"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stripUnsafeProjectKeys(tt.input)
			for _, k := range tt.gone {
				_, present := tt.input[k]
				assert.False(t, present, "dangerous key %q should have been stripped", k)
			}
			for _, k := range tt.remain {
				_, present := tt.input[k]
				assert.True(t, present, "safe key %q should have been preserved", k)
			}
		})
	}
}
