package diff

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTextToPatch_SimpleUpdate(t *testing.T) {
	orig := map[string]string{
		"main.go": "package main\n\nfunc main() {\n\tfmt.Println(\"hello\")\n}\n",
	}

	patchText := `*** Begin Patch
*** Update File: main.go
@@
 package main

 func main() {
-	fmt.Println("hello")
+	fmt.Println("hello, world")
 }
*** End Patch`

	patch, fuzz, err := TextToPatch(patchText, orig)
	require.NoError(t, err)
	assert.Equal(t, 0, fuzz)
	require.Len(t, patch.Actions, 1)

	action, ok := patch.Actions["main.go"]
	require.True(t, ok)
	assert.Equal(t, ActionUpdate, action.Type)
	require.Len(t, action.Chunks, 1)

	chunk := action.Chunks[0]
	assert.Equal(t, "\tfmt.Println(\"hello\")", chunk.DelLines[0])
	assert.Equal(t, "\tfmt.Println(\"hello, world\")", chunk.InsLines[0])
}

func TestTextToPatch_AddFile(t *testing.T) {
	orig := map[string]string{}

	patchText := `*** Begin Patch
*** Add File: newfile.go
+package main
+
+func hello() string {
+	return "hello"
+}
*** End Patch`

	patch, fuzz, err := TextToPatch(patchText, orig)
	require.NoError(t, err)
	assert.Equal(t, 0, fuzz)
	require.Len(t, patch.Actions, 1)

	action, ok := patch.Actions["newfile.go"]
	require.True(t, ok)
	assert.Equal(t, ActionAdd, action.Type)
	require.NotNil(t, action.NewFile)
	assert.Contains(t, *action.NewFile, "package main")
	assert.Contains(t, *action.NewFile, "func hello()")
}

func TestTextToPatch_DeleteFile(t *testing.T) {
	orig := map[string]string{
		"old.go": "package main\n",
	}

	patchText := `*** Begin Patch
*** Delete File: old.go
*** End Patch`

	patch, fuzz, err := TextToPatch(patchText, orig)
	require.NoError(t, err)
	assert.Equal(t, 0, fuzz)
	require.Len(t, patch.Actions, 1)

	action, ok := patch.Actions["old.go"]
	require.True(t, ok)
	assert.Equal(t, ActionDelete, action.Type)
}

func TestTextToPatch_InvalidPatchNoBegin(t *testing.T) {
	orig := map[string]string{}
	patchText := `*** Update File: main.go
@@
 old
+new
*** End Patch`

	_, _, err := TextToPatch(patchText, orig)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Invalid patch text")
}

func TestTextToPatch_InvalidPatchNoEnd(t *testing.T) {
	orig := map[string]string{
		"main.go": "old\n",
	}
	patchText := `*** Begin Patch
*** Update File: main.go
@@
 old
+new`

	_, _, err := TextToPatch(patchText, orig)
	assert.Error(t, err)
}

func TestTextToPatch_UpdateMissingFile(t *testing.T) {
	orig := map[string]string{}

	patchText := `*** Begin Patch
*** Update File: missing.go
@@
 old
+new
*** End Patch`

	_, _, err := TextToPatch(patchText, orig)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Missing File")
}

func TestTextToPatch_AddExistingFile(t *testing.T) {
	orig := map[string]string{
		"exists.go": "package main\n",
	}

	patchText := `*** Begin Patch
*** Add File: exists.go
+package main
*** End Patch`

	_, _, err := TextToPatch(patchText, orig)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "File already exists")
}

func TestTextToPatch_DuplicatePath(t *testing.T) {
	orig := map[string]string{
		"main.go": "old\n",
	}

	patchText := `*** Begin Patch
*** Update File: main.go
@@
 old
+new1
*** Update File: main.go
@@
 old
+new2
*** End Patch`

	_, _, err := TextToPatch(patchText, orig)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Duplicate Path")
}

func TestTextToPatch_MoveFile(t *testing.T) {
	orig := map[string]string{
		"old_path.go": "package main\n",
	}

	patchText := `*** Begin Patch
*** Update File: old_path.go
*** Move to: new_path.go
@@
 package main
*** End Patch`

	patch, _, err := TextToPatch(patchText, orig)
	require.NoError(t, err)
	action := patch.Actions["old_path.go"]
	assert.Equal(t, ActionUpdate, action.Type)
	require.NotNil(t, action.MovePath)
	assert.Equal(t, "new_path.go", *action.MovePath)
}

func TestPatchToCommit(t *testing.T) {
	orig := map[string]string{
		"main.go": "package main\n\nfunc main() {\n\tfmt.Println(\"hello\")\n}\n",
	}

	patchText := `*** Begin Patch
*** Update File: main.go
@@
 package main

 func main() {
-	fmt.Println("hello")
+	fmt.Println("world")
 }
*** End Patch`

	patch, _, err := TextToPatch(patchText, orig)
	require.NoError(t, err)

	commit, err := PatchToCommit(patch, orig)
	require.NoError(t, err)

	change, ok := commit.Changes["main.go"]
	require.True(t, ok)
	assert.Equal(t, ActionUpdate, change.Type)
	require.NotNil(t, change.OldContent)
	require.NotNil(t, change.NewContent)
	assert.Contains(t, *change.OldContent, "hello")
	assert.Contains(t, *change.NewContent, "world")
	assert.NotContains(t, *change.NewContent, "hello")
}

func TestPatchToCommit_Delete(t *testing.T) {
	orig := map[string]string{
		"delete.go": "package main\n",
	}

	patchText := `*** Begin Patch
*** Delete File: delete.go
*** End Patch`

	patch, _, err := TextToPatch(patchText, orig)
	require.NoError(t, err)

	commit, err := PatchToCommit(patch, orig)
	require.NoError(t, err)

	change := commit.Changes["delete.go"]
	assert.Equal(t, ActionDelete, change.Type)
	require.NotNil(t, change.OldContent)
	assert.Nil(t, change.NewContent)
}

func TestPatchToCommit_Add(t *testing.T) {
	orig := map[string]string{}

	patchText := `*** Begin Patch
*** Add File: fresh.go
+package main
*** End Patch`

	patch, _, err := TextToPatch(patchText, orig)
	require.NoError(t, err)

	commit, err := PatchToCommit(patch, orig)
	require.NoError(t, err)

	change := commit.Changes["fresh.go"]
	assert.Equal(t, ActionAdd, change.Type)
	assert.Nil(t, change.OldContent)
	require.NotNil(t, change.NewContent)
	assert.Equal(t, "package main", *change.NewContent)
}

func TestApplyCommit(t *testing.T) {
	t.Run("write and delete", func(t *testing.T) {
		written := map[string]string{}
		deleted := map[string]bool{}

		writeFn := func(p, c string) error {
			written[p] = c
			return nil
		}
		removeFn := func(p string) error {
			deleted[p] = true
			return nil
		}

		newContent := "package main\nfunc main() {}\n"
		commit := Commit{
			Changes: map[string]FileChange{
				"main.go": {
					Type:       ActionUpdate,
					OldContent: strPtr("old content"),
					NewContent: &newContent,
				},
				"old.go": {
					Type:       ActionDelete,
					OldContent: strPtr("deleted"),
				},
			},
		}

		err := ApplyCommit(commit, writeFn, removeFn)
		require.NoError(t, err)
		assert.Equal(t, newContent, written["main.go"])
		assert.True(t, deleted["old.go"])
	})

	t.Run("move file", func(t *testing.T) {
		written := map[string]string{}
		deleted := map[string]bool{}

		writeFn := func(p, c string) error {
			written[p] = c
			return nil
		}
		removeFn := func(p string) error {
			deleted[p] = true
			return nil
		}

		content := "moved content"
		commit := Commit{
			Changes: map[string]FileChange{
				"old.go": {
					Type:       ActionUpdate,
					OldContent: strPtr("old"),
					NewContent: &content,
					MovePath:   strPtr("new.go"),
				},
			},
		}

		err := ApplyCommit(commit, writeFn, removeFn)
		require.NoError(t, err)
		assert.Equal(t, content, written["new.go"])
		assert.True(t, deleted["old.go"])
	})
}

func TestIdentifyFilesNeeded(t *testing.T) {
	patchText := `*** Begin Patch
*** Update File: main.go
@@
 old
+new
*** Delete File: old.go
*** Add File: new.go
+content
*** End Patch`

	needed := IdentifyFilesNeeded(patchText)
	assert.Len(t, needed, 2)
	assert.Contains(t, needed, "main.go")
	assert.Contains(t, needed, "old.go")
}

func TestIdentifyFilesAdded(t *testing.T) {
	patchText := `*** Begin Patch
*** Update File: main.go
@@
 old
+new
*** Add File: new.go
+content
*** Add File: another.go
+more
*** End Patch`

	added := IdentifyFilesAdded(patchText)
	assert.Len(t, added, 2)
	assert.Contains(t, added, "new.go")
	assert.Contains(t, added, "another.go")
}

func TestValidatePatch_Valid(t *testing.T) {
	files := map[string]string{
		"main.go": "package main\n\nfunc main() {\n}\n",
	}

	patchText := `*** Begin Patch
*** Update File: main.go
@@
 package main

 func main() {
 }
*** End Patch`

	valid, msg, err := ValidatePatch(patchText, files)
	require.NoError(t, err)
	assert.True(t, valid)
	assert.Contains(t, msg, "valid")
}

func TestValidatePatch_MissingFile(t *testing.T) {
	files := map[string]string{}

	patchText := `*** Begin Patch
*** Update File: main.go
@@
 old
+new
*** End Patch`

	valid, msg, err := ValidatePatch(patchText, files)
	require.NoError(t, err)
	assert.False(t, valid)
	assert.Contains(t, msg, "File not found")
}

func TestValidatePatch_NoBeginMarker(t *testing.T) {
	files := map[string]string{}
	valid, msg, err := ValidatePatch("some random text", files)
	require.NoError(t, err)
	assert.False(t, valid)
	assert.Contains(t, msg, "*** Begin Patch")
}

func TestAssembleChanges(t *testing.T) {
	orig := map[string]string{
		"main.go": "old content",
	}

	updated := map[string]string{
		"main.go": "new content",
		"new.go":  "brand new",
	}

	commit := AssembleChanges(orig, updated)
	assert.Len(t, commit.Changes, 2)

	mainChange := commit.Changes["main.go"]
	assert.Equal(t, ActionUpdate, mainChange.Type)

	newChange := commit.Changes["new.go"]
	assert.Equal(t, ActionAdd, newChange.Type)
}

func TestAssembleChanges_SkipsUnchanged(t *testing.T) {
	orig := map[string]string{
		"main.go": "same content",
	}

	updated := map[string]string{
		"main.go": "same content",
	}

	commit := AssembleChanges(orig, updated)
	assert.Len(t, commit.Changes, 0)
}

func TestFindContextCore_ExactMatch(t *testing.T) {
	lines := []string{"aaa", "bbb", "ccc", "ddd"}
	context := []string{"bbb", "ccc"}
	idx, fuzz := findContextCore(lines, context, 0)
	assert.Equal(t, 1, idx)
	assert.Equal(t, 0, fuzz)
}

func TestFindContextCore_TrimRightMatch(t *testing.T) {
	lines := []string{"aaa", "bbb  ", "ccc"}
	context := []string{"bbb", "ccc"}
	idx, fuzz := findContextCore(lines, context, 0)
	assert.Equal(t, 1, idx)
	assert.Equal(t, 1, fuzz)
}

func TestFindContextCore_TrimSpaceMatch(t *testing.T) {
	// "  bbb  " vs "bbb" — trimRight also matches ("bbb  " -> "bbb"),
	// so fuzz is 1 (trimRight), not 100 (trimSpace)
	lines := []string{"aaa", "  bbb  ", "ccc"}
	context := []string{"bbb", "ccc"}
	idx, fuzz := findContextCore(lines, context, 0)
	assert.Equal(t, 1, idx)
	// The fuzz is 1 because trimRight match takes precedence over trimSpace
	assert.Equal(t, 1, fuzz)
}

func TestFindContextCore_NoMatch(t *testing.T) {
	lines := []string{"aaa", "bbb", "ccc"}
	context := []string{"xxx", "yyy"}
	idx, _ := findContextCore(lines, context, 0)
	assert.Equal(t, -1, idx)
}

func TestFindContext_EmptyContext(t *testing.T) {
	idx, fuzz := findContext([]string{"a", "b"}, []string{}, 0, false)
	assert.Equal(t, 0, idx)
	assert.Equal(t, 0, fuzz)
}

func TestProcessPatch_Success(t *testing.T) {
	written := map[string]string{}
	openFn := func(p string) (string, error) {
		return "old line\n", nil
	}
	writeFn := func(p, c string) error {
		written[p] = c
		return nil
	}
	removeFn := func(p string) error { return nil }

	patchText := `*** Begin Patch
*** Update File: test.txt
@@
 old line
+new line
*** End Patch`

	result, err := ProcessPatch(patchText, openFn, writeFn, removeFn)
	require.NoError(t, err)
	assert.Contains(t, result, "successfully")
	assert.Contains(t, written["test.txt"], "new line")
}

func TestProcessPatch_NoBeginMarker(t *testing.T) {
	_, err := ProcessPatch("bad patch", nil, nil, nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "*** Begin Patch")
}

// helper
func strPtr(s string) *string { return &s }
