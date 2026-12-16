package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/sevenam/gitraffe/internal/theme"
)

// renderStatusLine renders the bottom line: the update prompt or notice when one
// is pending, otherwise the usual key help. Sharing the single line keeps the
// height arithmetic in View() unchanged.
func (m *model) renderStatusLine() string {
	noticeStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Current.Tag))

	// The search prompt takes the line while it is open: it is where you are
	// typing, so nothing else on it could be read anyway.
	if m.search.active {
		return m.renderSearchPrompt()
	}

	if m.copying {
		return truncateLines(noticeStyle.Render(copyPrompt), m.windowWidth)
	}
	if m.push.asking {
		return truncateLines(noticeStyle.Render(m.pushQuestion()), m.windowWidth)
	}
	if m.updateState == updateConfirming {
		return truncateLines(noticeStyle.Render(
			fmt.Sprintf("Update v%s → %s? This replaces the binary and quits. (y/n)", Version, m.latestVersion)),
			m.windowWidth)
	}
	if m.updateMessage != "" {
		return truncateLines(noticeStyle.Render(m.updateMessage), m.windowWidth)
	}
	// Ahead of the notice: a fetch, a pull or a push keeps running after
	// the key that started it, so the line has to say it is still going.
	if running := m.remoteRunning(); running != "" {
		return truncateLines(noticeStyle.Render(running), m.windowWidth)
	}
	if m.notice != "" {
		return truncateLines(noticeStyle.Render(m.notice), m.windowWidth)
	}

	// What gitraffe can do, not how to move in it: arrows, tab and q are tried
	// unprompted, while nobody guesses that p pulls. "?" lists the rest, and
	// leads so truncation never hides the way to find everything else; the
	// others are in the order they would be missed.
	help := "?: help • space: open • enter: details • /: search • p: pull • P: push • c: checkout • b: branch"
	if m.updateAvailable() {
		// Leads rather than trails: the line is already near a typical terminal's
		// width, so a trailing hint is the first thing truncation eats.
		help = "U: update to " + m.latestVersion + " • " + help
	}
	if n := len(m.picked); n > 0 {
		// Leads: picks are drawn as a thin mark, and the line is what says
		// what they are for and how to let go of them.
		hint := fmt.Sprintf("%d picked: z: squash • esc: let go", n)
		if n == 1 {
			hint = "1 picked: a/A: pick more • esc: let go"
		}
		help = hint + " • " + help
	} else if !m.filter.IsZero() {
		// Leads for the same reason: a filtered graph that gave no hint of
		// the way out would look like a repository with three commits.
		help = "esc: clear filter • " + help
	}

	return pinRight(help, m.graphPosition(), m.windowWidth)
}

// remoteRunning is what the bottom line says while a fetch, pull, push or
// delete started by a key is still going, "" when none is. One answer for the
// graph screen and the commit view, since all of these can be started from
// either (issue #267) and outlast the screen they were started on.
func (m model) remoteRunning() string {
	switch {
	case m.pulling:
		return "Pulling from the remote..."
	case m.pushing:
		return "Pushing to the remote..."
	case m.deleting:
		return "Deleting..."
	case m.fetching:
		return "Fetching from the remote..."
	}
	return ""
}

// pinRight is a status line of key help with a position against the right
// edge. The help gives way to the position: help is there once, while the
// position changes with every keypress.
func pinRight(help, pos string, width int) string {
	if pos == "" || width <= 0 || ansi.StringWidth(pos)+2 > width {
		return truncateLines(helpStyle.Render(help), width)
	}
	room := width - ansi.StringWidth(pos) - 2
	help = ansi.Truncate(help, room, "")
	gap := width - ansi.StringWidth(help) - ansi.StringWidth(pos)
	return helpStyle.Render(help + strings.Repeat(" ", gap) + pos)
}

// graphPosition says where the selection is in the history, e.g.
// "1,234/5,000 · 24%". Only real commits are counted: the uncommitted-changes
// row sits above them as position 0, so the newest commit is always 1.
//
// A history cut short at commitLimit is counted against the whole history once
// that has been counted in the background (see countHistory). Until then it
// shows "5,000+" and no percentage, because the percentage would be of what
// happens to be loaded — 100% at a bottom that isn't one.
func (m *model) graphPosition() string {
	if !m.ready || m.err != nil || m.selected < 0 || m.selected >= len(m.commits) {
		return ""
	}
	pos, total := m.selected+1, len(m.commits)
	if m.commits[0].WorkingTree {
		pos, total = pos-1, total-1
	}
	if total <= 0 {
		return ""
	}
	if m.moreCommits {
		counted := m.countedTotal(total)
		if counted == 0 {
			return thousands(pos) + "/" + thousands(total) + "+"
		}
		total = counted
	}
	return fmt.Sprintf("%s/%s · %d%%", thousands(pos), thousands(total), pos*100/total)
}
