package store

import (
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type LogStore struct {
	baseDir string
	mu      sync.Mutex
}

func NewLogStore(baseDir string) *LogStore {
	_ = os.MkdirAll(baseDir, 0o755)
	return &LogStore{baseDir: baseDir}
}

func (l *LogStore) safePath(relPath string) (string, bool) {
	cleaned := filepath.Clean(filepath.FromSlash(relPath))
	if filepath.IsAbs(cleaned) || strings.HasPrefix(cleaned, "..") {
		return "", false
	}
	full := filepath.Join(l.baseDir, cleaned)
	baseClean := filepath.Clean(l.baseDir) + string(os.PathSeparator)
	if !strings.HasPrefix(full, baseClean) {
		return "", false
	}
	return full, true
}

func (l *LogStore) Append(relPath, data string) error {
	full, ok := l.safePath(relPath)
	if !ok {
		return os.ErrPermission
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(full, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(data)
	return err
}

func (l *LogStore) Read(relPath string, maxBytes int64) (string, bool, error) {
	full, ok := l.safePath(relPath)
	if !ok {
		return "", false, os.ErrPermission
	}
	f, err := os.Open(full)
	if err != nil {
		if os.IsNotExist(err) {
			return "", false, nil
		}
		return "", false, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return "", false, err
	}
	truncated := false
	if maxBytes > 0 && info.Size() > maxBytes {
		if _, err := f.Seek(info.Size()-maxBytes, io.SeekStart); err == nil {
			truncated = true
		}
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return "", false, err
	}
	return string(data), truncated, nil
}

func (l *LogStore) RemoveExecutionLogs(execID string) error {
	if execID == "" || strings.Contains(execID, "/") || strings.Contains(execID, "\\") || strings.Contains(execID, "..") {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return os.RemoveAll(filepath.Join(l.baseDir, execID))
}

func (l *LogStore) UsedBytes() int64 {
	var total int64
	_ = filepath.WalkDir(l.baseDir, func(_ string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

type dirStat struct {
	path    string
	size    int64
	modTime time.Time
}

// Cleanup deletes execution log directories older than retentionDays, then oldest directories until total size <= maxTotalMB.
func (l *LogStore) Cleanup(retentionDays int, maxTotalMB int64) (removed int, freedBytes int64) {
	l.mu.Lock()
	defer l.mu.Unlock()

	entries, err := os.ReadDir(l.baseDir)
	if err != nil {
		return 0, 0
	}
	cutoff := time.Now().AddDate(0, 0, -retentionDays)
	var dirs []dirStat
	var totalSize int64

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		p := filepath.Join(l.baseDir, e.Name())
		info, err := e.Info()
		if err != nil {
			continue
		}
		var sz int64
		latest := info.ModTime()
		_ = filepath.WalkDir(p, func(_ string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if fi, err := d.Info(); err == nil {
				sz += fi.Size()
				if fi.ModTime().After(latest) {
					latest = fi.ModTime()
				}
			}
			return nil
		})
		if retentionDays > 0 && latest.Before(cutoff) {
			_ = os.RemoveAll(p)
			removed++
			freedBytes += sz
			continue
		}
		dirs = append(dirs, dirStat{path: p, size: sz, modTime: latest})
		totalSize += sz
	}

	limit := maxTotalMB * 1024 * 1024
	if limit > 0 && totalSize > limit {
		sort.Slice(dirs, func(i, j int) bool {
			return dirs[i].modTime.Before(dirs[j].modTime)
		})
		for _, ds := range dirs {
			if totalSize <= limit {
				break
			}
			_ = os.RemoveAll(ds.path)
			totalSize -= ds.size
			removed++
			freedBytes += ds.size
		}
	}
	return removed, freedBytes
}
