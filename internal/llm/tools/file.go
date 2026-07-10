package tools

import (
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// File record to track when files were read/written
type fileRecord struct {
	path      string
	readTime  time.Time
	writeTime time.Time
}

var (
	fileRecords     = make(map[string]fileRecord)
	fileRecordMutex sync.RWMutex
)

func recordFileRead(path string) {
	fileRecordMutex.Lock()
	defer fileRecordMutex.Unlock()

	record, exists := fileRecords[path]
	if !exists {
		record = fileRecord{path: path}
	}
	record.readTime = time.Now()
	fileRecords[path] = record
}

func getLastReadTime(path string) time.Time {
	fileRecordMutex.RLock()
	defer fileRecordMutex.RUnlock()

	record, exists := fileRecords[path]
	if !exists {
		return time.Time{}
	}
	return record.readTime
}

func recordFileWrite(path string) {
	fileRecordMutex.Lock()
	defer fileRecordMutex.Unlock()

	record, exists := fileRecords[path]
	if !exists {
		record = fileRecord{path: path}
	}
	record.writeTime = time.Now()
	fileRecords[path] = record
}

// isPathInDir reports whether filePath is rootDir itself or nested inside it.
//
// This is a proper containment check, NOT strings.HasPrefix. HasPrefix is
// path-unsafe: with rootDir "/foo", the sibling directory "/foobar" also has
// the prefix "/foo" and would be wrongly treated as in-project — letting a
// project-scoped (persistent) permission grant for "/foo" silently cover edits
// to "/foobar/secret", and letting out-of-project reads of "/foobar/secret"
// bypass the view permission gate entirely.
//
// Both inputs are absolutized and cleaned first, so relative working dirs are
// handled. Returns false if rootDir is empty or resolution fails.
func isPathInDir(filePath, rootDir string) bool {
	if rootDir == "" {
		return false
	}
	abs, err := filepath.Abs(filePath)
	if err != nil {
		abs = filePath
	}
	root, err := filepath.Abs(rootDir)
	if err != nil {
		root = rootDir
	}
	abs = filepath.Clean(abs)
	root = filepath.Clean(root)
	// Resolve symlinks so an in-project link whose target is OUTSIDE the
	// project (e.g. configs/id_rsa -> ~/.ssh/id_rsa) is not falsely treated as
	// in-project — which would skip the view out-of-project approval gate and
	// scope a project-wide permission grant onto the external target. Fall back
	// to the lexical path if resolution fails (dangling link / target not yet
	// existing) so ordinary reads/writes are unaffected.
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return false
	}
	rel = filepath.ToSlash(rel)
	return rel == "." || !strings.HasPrefix(rel, "../")
}
