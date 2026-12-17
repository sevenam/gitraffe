package config

import (
	"os"
	"sync"
)

// LogLimit is the size at which gitraffe.log is moved to gitraffe.log.1 and
// started again, so the two files together never hold much more than twice
// this. Size rather than age: a heavy day is still bounded, and a light user's
// only record of a problem is not thrown away just for being old.
const LogLimit = 1 << 20

// Log is the log file, rotated by size: once it reaches its limit it is
// renamed to the same name with ".1" on the end, replacing any older one, and
// a new file is started. It checks at open as well as while writing, so a log
// left large by an older version shrinks on the first run of this one, and a
// session left open for days stays under the cap.
//
// Rotation never stops gitraffe or loses its log. Several instances can share
// the file, and on Windows a file another process holds open cannot be
// renamed; then the current file is kept and appended to, and the rename is
// tried again at the next write. Nothing is ever truncated, since the file may
// be another instance's too.
type Log struct {
	mu    sync.Mutex
	path  string
	limit int64
	file  *os.File // nil once reopening has failed: writes then go nowhere
	size  int64
}

// OpenLog opens the log at path for appending, rotating it first if it is
// already at limit. The error is from opening the file; with it, there is no
// log to write to.
func OpenLog(path string, limit int64) (*Log, error) {
	l := &Log{path: path, limit: limit}
	if info, err := os.Stat(path); err == nil && info.Size() >= limit {
		_ = os.Rename(path, path+".1")
	}
	if err := l.open(); err != nil {
		return nil, err
	}
	return l, nil
}

func (l *Log) open() error {
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o666)
	if err != nil {
		l.file, l.size = nil, 0
		return err
	}
	l.file, l.size = f, 0
	if info, err := f.Stat(); err == nil {
		l.size = info.Size()
	}
	return nil
}

// Write appends p, then rotates if the file has reached its limit. It always
// reports p as written: a log that cannot be written is no reason for the
// caller to fail.
func (l *Log) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return len(p), nil
	}
	n, _ := l.file.Write(p)
	l.size += int64(n)
	if l.size >= l.limit {
		l.rotate()
	}
	return len(p), nil
}

// rotate moves the full file aside and starts a new one. The file is closed
// first because Windows will not rename a file that is open.
func (l *Log) rotate() {
	// Another instance may have rotated already, leaving this one writing to
	// what is now the ".1" file; then there is nothing to move, only a new
	// file to follow.
	if info, err := os.Stat(l.path); err == nil && info.Size() < l.limit {
		l.reopen()
		return
	}
	l.file.Close()
	// A failed rename (another instance holds the file) keeps the current file:
	// reopened for appending, it is tried again at the next write.
	_ = os.Rename(l.path, l.path+".1")
	_ = l.open()
}

func (l *Log) reopen() {
	l.file.Close()
	_ = l.open()
}

// Close closes the file. Later writes go nowhere.
func (l *Log) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	err := l.file.Close()
	l.file = nil
	return err
}
