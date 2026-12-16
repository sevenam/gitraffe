package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/sevenam/gitraffe/internal/git"
	"github.com/sevenam/gitraffe/internal/gittest"
)

// squashRepo is main with "first" to "fourth", and a branch "side" off
// "first" whose one commit is dated between main's, so it sits among them in
// the graph.
func squashRepo(t *testing.T) (dir string, run func(...string)) {
	t.Helper()
	dir, run, commit := gittest.Fixture(t)
	run("init", "-q", "-b", "main")
	gittest.Identify(run)
	commit("first")
	commit("second")
	run("switch", "-q", "-c", "side", "HEAD~1")
	commit("on side")
	run("switch", "-q", "main")
	commit("third")
	commit("fourth")
	return dir, run
}

func pickedSubjects(m model) []string {
	var out []string
	for _, c := range m.commits {
		if m.picked[c.FullHash] {
			out = append(out, c.Message)
		}
	}
	return out
}

// a picks and unpicks one commit; A picks the run from the last one picked
// down its first parents, past a commit of another branch drawn between
// them; esc lets them all go before it would clear a filter.
func TestPickingCommits(t *testing.T) {
	dir, _ := squashRepo(t)
	m := onCommit(t, loadedModel(t, dir), dir, "main")

	m = press(m, keyPress("a"))
	if got := pickedSubjects(m); len(got) != 1 || got[0] != "fourth" {
		t.Fatalf("picked %q, want fourth", got)
	}
	m = press(m, keyPress("a"))
	if len(m.picked) != 0 {
		t.Fatalf("a again left %q picked", pickedSubjects(m))
	}

	m = press(m, keyPress("a"))
	m = press(onCommit(t, m, dir, "main~2"), keyPress("A"))
	if got := strings.Join(pickedSubjects(m), ","); got != "fourth,third,second" {
		t.Errorf("A picked %q, want fourth, third and second and not side's", got)
	}
	if !strings.Contains(m.notice, "3 commits picked") {
		t.Errorf("notice = %q", m.notice)
	}
	screen := ansi.Strip(m.View())
	// The mark is the second column of the row; the graph's own commit
	// markers come later in it.
	marked := 0
	for _, line := range strings.Split(screen, "\n") {
		// The panel's border and its padding, then the head marker's
		// column and the pick's.
		_, rest, ok := strings.Cut(line, "│")
		if r := []rune(rest); ok && len(r) > 2 && string(r[2]) == pickMarkGlyph {
			marked++
		}
	}
	if marked != 3 {
		t.Errorf("%d rows marked, want 3:\n%s", marked, screen)
	}
	if !strings.Contains(screen, "3 picked: z: squash") && !strings.Contains(m.notice, "z squashes") {
		t.Errorf("nothing says what to do with the picks:\n%s", screen)
	}

	// From a commit of another branch there is no line to follow.
	m2 := press(onCommit(t, m, dir, "side"), keyPress("A"))
	if len(m2.picked) != 3 || !strings.HasPrefix(m2.notice, "Not picked") {
		t.Errorf("A on side: picked %q, notice %q", pickedSubjects(m2), m2.notice)
	}

	m = press(m, tea.KeyMsg{Type: tea.KeyEsc})
	if len(m.picked) != 0 {
		t.Errorf("esc left %q picked", pickedSubjects(m))
	}
}

// Picks are held by hash: a reload keeps them, and drops one whose commit
// is gone.
func TestPicksSurviveAReload(t *testing.T) {
	dir, run := squashRepo(t)
	m := onCommit(t, loadedModel(t, dir), dir, "main")
	m = press(m, keyPress("a"))
	m = press(onCommit(t, m, dir, "side"), keyPress("a"))
	run("branch", "-D", "side")

	next, _ := m.reloadRepo()
	m = res(next.Update(loadRepo(dir)()))
	if got := pickedSubjects(m); len(got) != 1 || got[0] != "fourth" {
		t.Errorf("after the reload %q picked, want fourth alone", got)
	}
	if len(m.picked) != 1 {
		t.Errorf("a pick of a commit no longer read was kept: %v", m.picked)
	}
}

// z opens the box with the subjects offered; enter squashes and the reload
// selects the new commit.
func TestSquashPickedCommits(t *testing.T) {
	dir, _ := squashRepo(t)
	second, _ := git.Run(dir, "rev-parse", "main~2")
	first, _ := git.Run(dir, "rev-parse", "main~3")
	m := onCommit(t, loadedModel(t, dir), dir, "main")
	m = press(m, keyPress("a"))
	m = press(onCommit(t, m, dir, second), keyPress("A"))

	next, cmd := m.Update(keyPress("z"))
	if cmd == nil {
		t.Fatalf("notice = %q; want the squash planned", next.(model).notice)
	}
	m = res(next.(model).Update(cmd()))
	if !m.squash.prompt.open {
		t.Fatalf("notice = %q; want the box", m.notice)
	}
	if got := m.squash.prompt.subject.Value(); got != "second" {
		t.Errorf("subject offered = %q, want the oldest commit's", got)
	}
	if got := m.squash.prompt.body.Value(); got != "* second\n* third\n* fourth" {
		t.Errorf("body offered = %q", got)
	}
	screen := ansi.Strip(m.View())
	for _, want := range []string{"Squash", "3 commits on main, into one", "enter: squash"} {
		if !strings.Contains(screen, want) {
			t.Errorf("the box does not say %q:\n%s", want, screen)
		}
	}

	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatalf("notice = %q; want the squash running", next.(model).notice)
	}
	next, reload := next.(model).Update(cmd())
	m = next.(model)
	head, _ := git.Run(dir, "rev-parse", "HEAD")
	if parent, _ := git.Run(dir, "rev-parse", "HEAD^"); parent != first {
		t.Errorf("HEAD^ = %s, want first %s", parent, first)
	}
	if want := "Squashed 3 commits on main into " + head[:7] + " — second"; m.notice != want {
		t.Errorf("notice = %q, want %q", m.notice, want)
	}
	if reload == nil || m.reselect != head {
		t.Errorf("reselect = %q, want the new commit %s", m.reselect, head)
	}
	if len(m.picked) != 0 {
		t.Errorf("the squashed commits are still picked: %v", m.picked)
	}
}

// Esc closes the box with nothing done and the picks kept.
func TestSquashCancelled(t *testing.T) {
	dir, _ := squashRepo(t)
	before, _ := git.Run(dir, "rev-parse", "main")
	m := onCommit(t, loadedModel(t, dir), dir, "main")
	m = press(m, keyPress("a"), keyPress("j"), keyPress("a"))
	next, cmd := m.Update(keyPress("z"))
	m = res(next.(model).Update(cmd()))
	if !m.squash.prompt.open {
		t.Fatalf("notice = %q; want the box", m.notice)
	}
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(model)
	if cmd != nil || m.squash.prompt.open || m.notice != "Nothing squashed" {
		t.Errorf("esc: open=%v notice=%q", m.squash.prompt.open, m.notice)
	}
	if len(m.picked) != 2 {
		t.Errorf("esc in the box let go of the picks: %v", m.picked)
	}
	if got, _ := git.Run(dir, "rev-parse", "main"); got != before {
		t.Error("main moved")
	}
}

// What cannot be squashed is said on the status line, with no box.
func TestSquashRefusals(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, m model, dir string, run func(...string)) model
		want  string
	}{
		{"nothing picked", func(t *testing.T, m model, dir string, run func(...string)) model {
			return m
		}, "Pick the commits to squash with a"},
		{"one picked", func(t *testing.T, m model, dir string, run func(...string)) model {
			return press(m, keyPress("a"))
		}, "Only one commit picked"},
		{"a gap", func(t *testing.T, m model, dir string, run func(...string)) model {
			m = press(m, keyPress("a"))
			return press(onCommit(t, m, dir, "main~2"), keyPress("a"))
		}, "is between the picked commits"},
		{"not at HEAD", func(t *testing.T, m model, dir string, run func(...string)) model {
			m = press(onCommit(t, m, dir, "main~1"), keyPress("a"))
			return press(onCommit(t, m, dir, "main~2"), keyPress("a"))
		}, "only commits at the top of main"},
		{"pushed", func(t *testing.T, m model, dir string, run func(...string)) model {
			run("update-ref", "refs/remotes/origin/main", "main")
			m = press(m, keyPress("a"))
			return press(onCommit(t, m, dir, "main~1"), keyPress("a"))
		}, "the commits are on origin/main too"},
		{"uncommitted changes", func(t *testing.T, m model, dir string, run func(...string)) model {
			writeFile(t, dir+"/fourth", "changed")
			m = press(m, keyPress("a"))
			return press(onCommit(t, m, dir, "main~1"), keyPress("a"))
		}, squashDirtyNotice},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir, run := squashRepo(t)
			before, _ := git.Run(dir, "rev-parse", "main")
			m := tc.setup(t, onCommit(t, loadedModel(t, dir), dir, "main"), dir, run)
			next, cmd := m.Update(keyPress("z"))
			m = next.(model)
			if cmd != nil {
				m = res(m.Update(cmd()))
			}
			if m.squash.prompt.open {
				t.Fatal("the box opened")
			}
			if !strings.Contains(m.notice, tc.want) {
				t.Errorf("notice = %q, want %q in it", m.notice, tc.want)
			}
			if got, _ := git.Run(dir, "rev-parse", "main"); got != before {
				t.Error("main moved")
			}
		})
	}
}
