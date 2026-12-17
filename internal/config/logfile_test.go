package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(b)
}

func TestLogRotatesAtLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gitraffe.log")
	l, err := OpenLog(path, 100)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	first := strings.Repeat("a", 60) + "\n"
	second := strings.Repeat("b", 60) + "\n"
	l.Write([]byte(first))
	if _, err := os.Stat(path + ".1"); !os.IsNotExist(err) {
		t.Fatalf("rotated below the limit")
	}
	l.Write([]byte(second))
	if got := readFile(t, path+".1"); got != first+second {
		t.Errorf(".1 holds %q, want both lines written before the limit", got)
	}
	if got := readFile(t, path); got != "" {
		t.Errorf("new log holds %q, want it empty", got)
	}

	l.Write([]byte("c\n"))
	if got := readFile(t, path); got != "c\n" {
		t.Errorf("log after rotation holds %q, want the next write", got)
	}
}

func TestLogRotatesOversizedFileAtStartup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gitraffe.log")
	old := strings.Repeat("x", 150)
	os.WriteFile(path, []byte(old), 0o666)

	l, err := OpenLog(path, 100)
	if err != nil {
		t.Fatal(err)
	}
	l.Write([]byte("new\n"))
	l.Close()

	if got := readFile(t, path+".1"); got != old {
		t.Errorf(".1 holds %q, want the old log", got)
	}
	if got := readFile(t, path); got != "new\n" {
		t.Errorf("log holds %q, want only what this run wrote", got)
	}
}

func TestLogKeepsSmallFileAtStartup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gitraffe.log")
	os.WriteFile(path, []byte("earlier\n"), 0o666)

	l, err := OpenLog(path, 100)
	if err != nil {
		t.Fatal(err)
	}
	l.Write([]byte("later\n"))
	l.Close()

	if got := readFile(t, path); got != "earlier\nlater\n" {
		t.Errorf("log holds %q, want it appended to", got)
	}
	if _, err := os.Stat(path + ".1"); !os.IsNotExist(err) {
		t.Errorf("rotated a log under the limit")
	}
}

func TestLogReplacesOlderBackup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gitraffe.log")
	os.WriteFile(path+".1", []byte("oldest\n"), 0o666)
	full := strings.Repeat("y", 150)
	os.WriteFile(path, []byte(full), 0o666)

	l, err := OpenLog(path, 100)
	if err != nil {
		t.Fatal(err)
	}
	l.Close()

	if got := readFile(t, path+".1"); got != full {
		t.Errorf(".1 holds %q, want the log it was replaced by", got)
	}
}

// On Windows a file another instance holds open cannot be renamed. A ".1"
// that is a directory with something in it makes the rename fail everywhere.
func TestLogFailedRenameKeepsLogging(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gitraffe.log")
	if err := os.MkdirAll(filepath.Join(path+".1", "blocker"), 0o755); err != nil {
		t.Fatal(err)
	}
	full := strings.Repeat("z", 150)
	os.WriteFile(path, []byte(full), 0o666)

	l, err := OpenLog(path, 100)
	if err != nil {
		t.Fatalf("a failed rename stopped the log opening: %v", err)
	}
	defer l.Close()
	if n, err := l.Write([]byte("still here\n")); err != nil || n != len("still here\n") {
		t.Fatalf("Write = %d, %v", n, err)
	}
	if got := readFile(t, path); got != full+"still here\n" {
		t.Errorf("log holds %q, want the old content kept and appended to", got)
	}

	// Once the rename can go through, the next write rotates.
	os.RemoveAll(path + ".1")
	l.Write([]byte("rotated\n"))
	if got := readFile(t, path+".1"); got != full+"still here\nrotated\n" {
		t.Errorf(".1 holds %q after the retry", got)
	}
	if got := readFile(t, path); got != "" {
		t.Errorf("log holds %q after the retry, want it new", got)
	}
}

// A second instance that rotated the file leaves this one writing to what is
// now ".1"; at its own limit it follows the new file rather than moving it.
func TestLogFollowsRotationByAnotherInstance(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gitraffe.log")
	l, err := OpenLog(path, 100)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	l.Write([]byte(strings.Repeat("a", 50)))

	if err := os.Rename(path, path+".1"); err != nil {
		t.Skipf("cannot rename an open file here: %v", err)
	}
	os.WriteFile(path, []byte("other\n"), 0o666)

	l.Write([]byte(strings.Repeat("b", 60)))
	l.Write([]byte("mine\n"))
	if got := readFile(t, path); got != "other\nmine\n" {
		t.Errorf("log holds %q, want the other instance's file appended to", got)
	}
}
