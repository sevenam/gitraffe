package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// Issue #267: f, p and P work from the commit view as they do on the graph,
// say so on the view's own bottom line, and the reload each ends in leaves
// the view open.

// inCommitView opens the commit view on the selected commit.
func inCommitView(t *testing.T, m model) model {
	t.Helper()
	m, _ = m.openCommitView()
	if !m.commitView.open {
		t.Fatal("the commit view did not open")
	}
	return m
}

// remoteKey presses key in the commit view, checks that it started what it
// should and that the view's bottom line says so, and feeds back the answer.
func remoteKey(t *testing.T, m model, key, running string) model {
	t.Helper()
	next, cmd := m.Update(keyPress(key))
	m = next.(model)
	if cmd == nil {
		t.Fatalf("%s in the commit view started nothing; notice=%q", key, m.notice)
	}
	if !m.commitView.open {
		t.Fatalf("%s closed the commit view", key)
	}
	if line := ansi.Strip(m.commitViewStatusLine()); !strings.Contains(line, running) {
		t.Errorf("bottom line = %q while %s runs, want it to say %q", line, key, running)
	}
	return res(m.Update(cmd()))
}

func TestPullFromTheCommitView(t *testing.T) {
	dir, origin, _, _ := repoWithRemote(t)
	pushFromElsewhere(t, origin)
	m := inCommitView(t, loadedModel(t, dir))
	before := len(m.commits)

	m = remoteKey(t, m, "p", "Pulling")
	if !strings.Contains(m.notice, "Pulled 1 commit from origin/main") {
		t.Fatalf("notice = %q, want what was pulled", m.notice)
	}
	m = res(m.Update(loadRepo(dir)()))
	if len(m.commits) != before+1 {
		t.Errorf("%d commits after the pull, want %d", len(m.commits), before+1)
	}
	if !m.commitView.open {
		t.Error("the reload after the pull closed the commit view")
	}
	if line := ansi.Strip(m.commitViewStatusLine()); !strings.Contains(line, "Pulled") {
		t.Errorf("bottom line = %q, want the pull's result", line)
	}
}

func TestPushFromTheCommitView(t *testing.T) {
	dir, _, _, commit := repoWithRemote(t)
	commit("second")
	m := inCommitView(t, loadedModel(t, dir))

	m = remoteKey(t, m, "P", "Pushing")
	if !strings.Contains(m.notice, "Pushed 1 commit to origin/main") {
		t.Fatalf("notice = %q, want what was pushed", m.notice)
	}
	m = res(m.Update(loadRepo(dir)()))
	if !m.commitView.open {
		t.Error("the reload after the push closed the commit view")
	}
	if m.ahead != 0 {
		t.Errorf("ahead = %d after the push, want 0", m.ahead)
	}
}

func TestFetchFromTheCommitView(t *testing.T) {
	dir, origin, _, _ := repoWithRemote(t)
	pushFromElsewhere(t, origin)
	m := inCommitView(t, loadedModel(t, dir))

	m = remoteKey(t, m, "f", "Fetching")
	if !strings.HasPrefix(m.notice, "Fetched") {
		t.Fatalf("notice = %q, want the fetch reported", m.notice)
	}
	m = res(m.Update(loadRepo(dir)()))
	if !m.commitView.open || m.behind != 1 {
		t.Errorf("open=%v behind=%d; want the view still open and the fetched commit counted", m.commitView.open, m.behind)
	}
}

// The boxes P and a diverged p open have to be drawn over the commit view,
// since the keyboard is talking to them.
func TestRemoteBoxesShowOverTheCommitView(t *testing.T) {
	t.Run("new branch name", func(t *testing.T) {
		dir, _, git, commit := repoWithRemote(t)
		git("switch", "-q", "-c", "feature")
		commit("on feature")
		m := inCommitView(t, loadedModel(t, dir))

		m = press(m, keyPress("P"))
		if !m.push.naming {
			t.Fatal("P did not open the name box")
		}
		screen := ansi.Strip(m.View())
		if !strings.Contains(screen, "feature has no branch on a remote yet") {
			t.Errorf("the name box is not on screen:\n%s", screen)
		}
		if got := strings.Count(screen, "\n") + 1; got != m.windowHeight {
			t.Errorf("the screen is %d lines with the box open, want %d", got, m.windowHeight)
		}
	})

	t.Run("diverged pull", func(t *testing.T) {
		dir, _, m := divergedModel(t)
		m = inCommitView(t, m)
		m = remoteKey(t, m, "p", "Pulling")
		m = res(m.Update(loadRepo(dir)()))
		if !m.merge.open || !m.commitView.open {
			t.Fatalf("merge open=%v view open=%v; want the merge box over the commit view", m.merge.open, m.commitView.open)
		}
		m.windowWidth, m.windowHeight = 120, 30
		screen := ansi.Strip(m.View())
		if !strings.Contains(screen, "origin/main  into  main") {
			t.Errorf("the merge box is not on screen:\n%s", screen)
		}
		// Esc there leaves it, and the view is still where it was.
		m = press(m, tea.KeyMsg{Type: tea.KeyEsc})
		if m.merge.open || !m.commitView.open {
			t.Errorf("merge open=%v view open=%v after esc; want the box gone and the view kept", m.merge.open, m.commitView.open)
		}
	})
}
