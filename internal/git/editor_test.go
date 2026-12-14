package git

import (
	"errors"
	"os"
	"os/exec"
	"reflect"
	"testing"

	"github.com/sevenam/gitraffe/internal/gittest"
)

// The editor git would use is the one asked for: GIT_EDITOR above
// core.editor, and core.editor above EDITOR.
func TestEditorFollowsGit(t *testing.T) {
	dir := gittest.NewRepo(t)
	// Set first so that each is put back afterwards; unset, since git takes
	// an empty GIT_EDITOR as one set to nothing.
	for _, name := range []string{"GIT_EDITOR", "VISUAL"} {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}
	t.Setenv("EDITOR", "nano -w")
	// The machine's own core.editor would come first otherwise.
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")

	cmd := func(args ...string) {
		t.Helper()
		if _, err := Run(dir, args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	if got, err := Editor(dir); err != nil || got != "nano -w" {
		t.Fatalf("with EDITOR: got %q, %v; want nano -w", got, err)
	}
	cmd("config", "core.editor", "code --wait")
	if got, err := Editor(dir); err != nil || got != "code --wait" {
		t.Fatalf("with core.editor: got %q, %v; want code --wait", got, err)
	}
	t.Setenv("GIT_EDITOR", "zed --wait")
	if got, err := Editor(dir); err != nil || got != "zed --wait" {
		t.Fatalf("with GIT_EDITOR: got %q, %v; want zed --wait", got, err)
	}
}

// With no editor named anywhere it is nvim when nvim is installed, rather
// than git's own vi; anything named, even set to nothing, still wins.
func TestEditorDefaultsToNvim(t *testing.T) {
	dir := gittest.NewRepo(t)
	for _, name := range []string{"GIT_EDITOR", "VISUAL", "EDITOR"} {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")

	installed := true
	asked := 0
	lookPath = func(file string) (string, error) {
		asked++
		if file != "nvim" {
			t.Errorf("looked for %q, want nvim", file)
		}
		if !installed {
			return "", errors.New("not found")
		}
		return "/usr/bin/nvim", nil
	}
	t.Cleanup(func() { lookPath = exec.LookPath })

	if got, err := Editor(dir); err != nil || got != "nvim" {
		t.Fatalf("nothing set, nvim installed: got %q, %v; want nvim", got, err)
	}

	// Without nvim it is git's answer: vi, or on a dumb terminal git's
	// refusal. Either way not nvim.
	installed = false
	if got, _ := Editor(dir); got == "nvim" {
		t.Fatal("nothing set, no nvim: got nvim")
	}

	installed = true
	asked = 0
	if _, err := Run(dir, "config", "core.editor", "code --wait"); err != nil {
		t.Fatal(err)
	}
	if got, err := Editor(dir); err != nil || got != "code --wait" || asked != 0 {
		t.Fatalf("with core.editor: got %q, %v, looked for nvim %d times; want code --wait", got, err, asked)
	}
	if _, err := Run(dir, "config", "--unset", "core.editor"); err != nil {
		t.Fatal(err)
	}

	t.Setenv("EDITOR", "nano")
	if got, err := Editor(dir); err != nil || got != "nano" || asked != 0 {
		t.Fatalf("with EDITOR: got %q, %v, looked for nvim %d times; want nano", got, err, asked)
	}
}

func TestSplitCommand(t *testing.T) {
	for _, c := range []struct {
		in      string
		windows bool
		want    []string
	}{
		{"vim", false, []string{"vim"}},
		{"  code   --wait ", false, []string{"code", "--wait"}},
		{"'C:/Program Files/Notepad++/notepad++.exe' -multiInst -nosession", false,
			[]string{"C:/Program Files/Notepad++/notepad++.exe", "-multiInst", "-nosession"}},
		{`"/opt/my editor/ed" -x`, false, []string{"/opt/my editor/ed", "-x"}},
		{`vim -c "set tw=\"72\""`, false, []string{"vim", "-c", `set tw="72"`}},
		{`my\ editor --wait`, false, []string{"my editor", "--wait"}},
		{`''`, false, []string{""}},
		{`a'b c'd`, false, []string{"ab cd"}},
		// A Windows path keeps its backslashes, quoted or not.
		{`C:\Tools\vim.exe -u NONE`, true, []string{`C:\Tools\vim.exe`, "-u", "NONE"}},
		{`"C:\Program Files\Microsoft VS Code\Code.exe" --wait`, true,
			[]string{`C:\Program Files\Microsoft VS Code\Code.exe`, "--wait"}},
		{"", false, nil},
	} {
		got, err := splitCommand(c.in, c.windows)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("splitCommand(%q, windows=%v) = %q, %v; want %q", c.in, c.windows, got, err, c.want)
		}
	}
	for _, in := range []string{`vim 'x`, `"code --wait`, `a "b\"`} {
		if _, err := splitCommand(in, false); !errors.Is(err, ErrUnclosedQuote) {
			t.Errorf("splitCommand(%q) err = %v; want ErrUnclosedQuote", in, err)
		}
	}
}
