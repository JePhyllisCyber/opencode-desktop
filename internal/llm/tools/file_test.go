package tools

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecordFileRead(t *testing.T) {
	// Reset state
	fileRecordMutex.Lock()
	fileRecords = make(map[string]fileRecord)
	fileRecordMutex.Unlock()

	path := "/test/file.go"
	recordFileRead(path)

	readTime := getLastReadTime(path)
	assert.False(t, readTime.IsZero(), "read time should be set")
}

func TestGetLastReadTime_NotRead(t *testing.T) {
	fileRecordMutex.Lock()
	fileRecords = make(map[string]fileRecord)
	fileRecordMutex.Unlock()

	readTime := getLastReadTime("/nonexistent/file.go")
	assert.True(t, readTime.IsZero(), "unread file should return zero time")
}

func TestRecordFileWrite(t *testing.T) {
	fileRecordMutex.Lock()
	fileRecords = make(map[string]fileRecord)
	fileRecordMutex.Unlock()

	path := "/test/file.go"
	recordFileWrite(path)

	fileRecordMutex.RLock()
	record, exists := fileRecords[path]
	fileRecordMutex.RUnlock()

	assert.True(t, exists)
	assert.False(t, record.writeTime.IsZero())
}

func TestRecordFileReadWrite_TrackBoth(t *testing.T) {
	fileRecordMutex.Lock()
	fileRecords = make(map[string]fileRecord)
	fileRecordMutex.Unlock()

	path := "/test/both.go"
	recordFileRead(path)
	readTime := getLastReadTime(path)
	assert.False(t, readTime.IsZero())

	recordFileWrite(path)

	fileRecordMutex.RLock()
	record := fileRecords[path]
	fileRecordMutex.RUnlock()

	// Both times should be set
	assert.False(t, record.readTime.IsZero())
	assert.False(t, record.writeTime.IsZero())
}

func TestRecordFileRead_Concurrent(t *testing.T) {
	fileRecordMutex.Lock()
	fileRecords = make(map[string]fileRecord)
	fileRecordMutex.Unlock()

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			recordFileRead("/test/concurrent.go")
		}(i)
	}
	wg.Wait()

	readTime := getLastReadTime("/test/concurrent.go")
	assert.False(t, readTime.IsZero())
}

func TestRecordFile_MultipleFiles(t *testing.T) {
	fileRecordMutex.Lock()
	fileRecords = make(map[string]fileRecord)
	fileRecordMutex.Unlock()

	recordFileRead("/test/a.go")
	recordFileRead("/test/b.go")

	assert.False(t, getLastReadTime("/test/a.go").IsZero())
	assert.False(t, getLastReadTime("/test/b.go").IsZero())
}

func TestRecordFile_ReadTimeUpdates(t *testing.T) {
	fileRecordMutex.Lock()
	fileRecords = make(map[string]fileRecord)
	fileRecordMutex.Unlock()

	path := "/test/update.go"
	recordFileRead(path)
	first := getLastReadTime(path)

	time.Sleep(1 * time.Millisecond)
	recordFileRead(path)
	second := getLastReadTime(path)

	assert.True(t, second.After(first) || second.Equal(first))
}

// TestIsPathInDir guards against the strings.HasPrefix flaw: a sibling
// directory whose name merely extends the root's name (e.g. /foo vs /foobar)
// must NOT be treated as inside the root. Built from a real temp dir so the
// regression holds identically on Windows (backslash) and Unix (slash).
func TestIsPathInDir(t *testing.T) {
	root := t.TempDir()

	// root itself and nested files are inside.
	assert.True(t, isPathInDir(root, root))
	assert.True(t, isPathInDir(filepath.Join(root, "a", "b.txt"), root))

	// The prefix-collision sibling: root + "-evil". With HasPrefix this would
	// be wrongly classified as in-project (the original bug).
	evil := root + "-evil"
	require.NoError(t, os.MkdirAll(evil, 0o755))
	assert.False(t, isPathInDir(filepath.Join(evil, "secret"), root),
		"sibling directory sharing the root's name prefix must NOT count as in-dir")

	// Symlink bypass (H4): a link INSIDE the project whose target is OUTSIDE
	// must NOT count as in-dir. Without EvalSymlinks, isPathInDir would return
	// true on the lexical link path and the view approval gate would be skipped.
	outside := t.TempDir()
	target := filepath.Join(outside, "id_rsa")
	require.NoError(t, os.WriteFile(target, []byte("secret"), 0o600))
	link := filepath.Join(root, "configs", "id_rsa")
	require.NoError(t, os.MkdirAll(filepath.Join(root, "configs"), 0o755))
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink creation not supported on this host: %v", err)
	}
	assert.False(t, isPathInDir(link, root),
		"in-project symlink to an out-of-project target must NOT count as in-dir")

	// A fully separate temp dir is outside.
	assert.False(t, isPathInDir(filepath.Join(t.TempDir(), "other.txt"), root))

	// Empty root → never in-dir.
	assert.False(t, isPathInDir("/x/y", ""))
}
