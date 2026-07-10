package tools

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFetchTool_Info(t *testing.T) {
	tool := NewFetchTool(nil)
	info := tool.Info()

	assert.Equal(t, FetchToolName, info.Name)
	assert.NotEmpty(t, info.Description)
	assert.Contains(t, info.Parameters, "url")
	assert.Contains(t, info.Parameters, "format")
	assert.Contains(t, info.Required, "url")
	assert.Contains(t, info.Required, "format")
}

func TestFetchTool_Run_InvalidURL(t *testing.T) {
	tool := NewFetchTool(nil)

	tests := []struct {
		name   string
		params FetchParams
		errMsg string
	}{
		{
			name:   "empty URL",
			params: FetchParams{URL: "", Format: "text"},
			errMsg: "required",
		},
		{
			name:   "ftp URL",
			params: FetchParams{URL: "ftp://example.com", Format: "text"},
			errMsg: "http:// or https://",
		},
		{
			name:   "invalid format",
			params: FetchParams{URL: "https://example.com", Format: "xml"},
			errMsg: "text, markdown, html",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paramsJSON, _ := json.Marshal(tt.params)
			resp, err := tool.Run(context.Background(), ToolCall{Name: FetchToolName, Input: string(paramsJSON)})
			assert.NoError(t, err)
			assert.Contains(t, resp.Content, tt.errMsg)
		})
	}
}

func TestFetchTool_Run_InvalidJSON(t *testing.T) {
	tool := NewFetchTool(nil)
	resp, err := tool.Run(context.Background(), ToolCall{Name: FetchToolName, Input: "bad json"})
	assert.NoError(t, err)
	assert.Contains(t, resp.Content, "Failed to parse")
}

// TestFetchTool_Run_BlockedSSRF confirms the SSRF guard refuses cloud-metadata
// and loopback hosts before any request is sent (and before the permission
// prompt), so neither leaks into the LLM context.
func TestFetchTool_Run_BlockedSSRF(t *testing.T) {
	tool := NewFetchTool(nil)
	for _, u := range []string{
		"http://169.254.169.254/latest/meta-data/", // cloud metadata (link-local)
		"http://127.0.0.1:47891/",                  // loopback
	} {
		paramsJSON, _ := json.Marshal(FetchParams{URL: u, Format: "text"})
		resp, err := tool.Run(context.Background(), ToolCall{Name: FetchToolName, Input: string(paramsJSON)})
		assert.NoError(t, err)
		assert.Contains(t, resp.Content, "blocked", "URL %s must be refused by the SSRF guard", u)
	}
}
