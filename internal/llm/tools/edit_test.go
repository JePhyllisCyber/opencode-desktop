package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/JePhyllisCyber/AutoAgent/internal/config"
	"github.com/JePhyllisCyber/AutoAgent/internal/history"
	"github.com/JePhyllisCyber/AutoAgent/internal/permission"
	"github.com/JePhyllisCyber/AutoAgent/internal/pubsub"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// editFakePerm auto-approves every request (no UI block) for edit unit tests.
type editFakePerm struct{}

func (editFakePerm) Subscribe(context.Context) <-chan pubsub.Event[permission.PermissionRequest] {
	return make(chan pubsub.Event[permission.PermissionRequest])
}
func (editFakePerm) Request(permission.CreatePermissionRequest) bool { return true }
func (editFakePerm) GrantPersistant(permission.PermissionRequest)    {}
func (editFakePerm) Grant(permission.PermissionRequest)              {}
func (editFakePerm) Deny(permission.PermissionRequest)               {}
func (editFakePerm) AutoApproveSession(string)                       {}

// editFakeHistory satisfies history.Service for edit tests.
type editFakeHistory struct{}

func (editFakeHistory) Subscribe(context.Context) <-chan pubsub.Event[history.File] {
	return make(chan pubsub.Event[history.File])
}
func (editFakeHistory) Create(_ context.Context, _, path, content string) (history.File, error) {
	return history.File{Path: path, Content: content}, nil
}
func (editFakeHistory) CreateVersion(_ context.Context, _, path, content string) (history.File, error) {
	return history.File{Path: path, Content: content, Version: "v1"}, nil
}
func (editFakeHistory) Get(context.Context, string) (history.File, error) {
	return history.File{}, os.ErrNotExist
}
func (editFakeHistory) GetByPathAndSession(context.Context, string, string) (history.File, error) {
	return history.File{}, os.ErrNotExist
}
func (editFakeHistory) ListBySession(context.Context, string) ([]history.File, error) {
	return nil, nil
}
func (editFakeHistory) ListLatestSessionFiles(context.Context, string) ([]history.File, error) {
	return nil, nil
}
func (editFakeHistory) Update(_ context.Context, file history.File) (history.File, error) {
	return file, nil
}
func (editFakeHistory) Delete(context.Context, string) error    { return nil }
func (editFakeHistory) DeleteSessionFiles(context.Context, string) error { return nil }

// TestEditTool_CreateNewFile_NoSpuriousError guards the #7 fix: the documented
// create-file special case (old_string empty) must write the file and return
// success, not fall through into replaceContent and report "appears multiple
// times".
func TestEditTool_CreateNewFile_NoSpuriousError(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = config.Load(tempDir, false)

	tool := NewEditTool(nil, editFakePerm{}, editFakeHistory{})
	filePath := filepath.Join(tempDir, "new.txt")
	paramsJSON, _ := json.Marshal(EditParams{FilePath: filePath, OldString: "", NewString: "hello world\n"})

	ctx := context.WithValue(context.Background(), SessionIDContextKey, "sess-1")
	ctx = context.WithValue(ctx, MessageIDContextKey, "msg-1")

	resp, err := tool.Run(ctx, ToolCall{Name: EditToolName, Input: string(paramsJSON)})
	require.NoError(t, err)
	assert.False(t, resp.IsError, "create-file must not report an error; got: %s", resp.Content)
	assert.NotContains(t, resp.Content, "appears multiple times")

	data, rerr := os.ReadFile(filePath)
	require.NoError(t, rerr, "file should have been written")
	assert.Equal(t, "hello world\n", string(data))
	assert.Contains(t, resp.Content, "File created")
}
