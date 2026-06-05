package tools

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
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
