package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/sevenam/gitraffe/internal/theme"
)

// keyBinding is one row of the help overlay.
type keyBinding struct {
	keys, desc string
}

// helpSection groups bindings by where they apply. The same letter means
// different things per panel (j moves the selection in the graph but scrolls the
// details), so a flat list would have to repeat keys with qualifiers.
type helpSection struct {
	title    string
	bindings []keyBinding
}

// helpSections is written by hand rather than derived from Update's switch, so
// it has to be kept in step with it: a key added there and not here is a key
// nobody finds.
var helpSections = []helpSection{
	{"General", []keyBinding{
		{"?", "toggle this help"},
		{"1 / 2", "focus graph / details"},
		{"enter", "one panel or both"},
		{"space", "open the commit view"},
		{"p", "pull: fetch, then fast-forward, or offer a merge"},
		{"P", "push this branch, or this commit's unpushed tag"},
		{"c", "check out this commit's branch"},
		{"b", "new branch at this commit, and switch to it"},
		{"C", "cherry-pick this commit onto your branch, after asking"},
		{"m", "merge or squash this commit's branch into yours"},
		{"a / A", "pick this commit / every commit from the last picked to here"},
		{"z", "squash the picked commits into one, if unpushed"},
		{"d", "delete this commit's branch: local, remote or both"},
		{"D", "discard all unstaged changes, after asking"},
		{"S", "stash uncommitted changes: name it, untick files"},
		{"s", "list the stashes, on this one if it is a stash; enter pops"},
		{"o", "open this commit's pull request in a browser, or start one"},
		{"y", "copy this commit's hash (y), subject (s) or diff (d)"},
		{"B", "jump to a branch or tag"},
		{"tab / shift+tab", "cycle focus"},
		{"/", "search messages, authors and hashes"},
		{"n / N", "next / previous match"},
		{"h", "pick a file or directory and show only its history"},
		{"esc", "let go of picked commits, then clear the filter"},
		{"L", "toggle graph lane colours"},
		{"w", "show or hide whitespace in diffs"},
		{"t", "choose a colour theme"},
		{"O", "open another repository"},
		{"r / f5", "reload this repository, and fetch behind it"},
		{"f", "fetch from the remote, then reload"},
		{"U", "update to the latest release"},
		{"mouse wheel", "scroll the panel under the pointer"},
		{"click", "select the commit under the pointer"},
		{"q / ctrl+c", "quit"},
	}},
	{"[1] git graph", []keyBinding{
		{"↑ / ↓  k / j", "previous / next commit"},
		{"ctrl+u / ctrl+d  pgup / pgdn", "move 10 commits"},
		{"home / end", "top / bottom of the screen"},
		{"g / ctrl+home", "first commit"},
		{"G / ctrl+end", "last commit"},
	}},
	{"[2] commit details", []keyBinding{
		{"↑ / ↓  k / j", "scroll one line"},
		{"ctrl+u / ctrl+d  pgup / pgdn", "scroll 10 lines"},
		{"g / home", "back to the top"},
	}},
}

// commitViewHelp is what "?" shows while the commit view is open: that
// screen's own keys rather than the graph's.
//
// The full reference is long enough to be clipped on a short terminal, and a
// section below the fold is no help to someone reading the screen it belongs
// to. The graph's list says what space does; the rest is here.
var commitViewHelp = []helpSection{
	{"Commit view", []keyBinding{
		{"1 / 2 / 3", "focus commit / files / diff"},
		{"tab / shift+tab", "cycle focus"},
		{"↑ / ↓  k / j", "move in the focused box"},
		{"pgup/pgdn  ctrl+u / ctrl+d", "move by ten"},
		{"home / end", "files: top / bottom of the screen; text: start / end"},
		{"g / G  ctrl+home / ctrl+end", "first / last"},
		{"mouse wheel", "scroll the box under the pointer"},
		{"click", "select the file under the pointer"},
		{"?", "toggle this help"},
		{"o", "open this commit's pull request in a browser, or start one"},
		{"y", "copy this commit's hash (y), subject (s) or diff (d)"},
		{"w", "show or hide whitespace in the diff"},
		{"#", "line numbers in one column, or two: old and new"},
		{"h", "files: show the selected file's history in the graph"},
		{"f / p", "fetch / pull, as on the graph"},
		{"P", "push your branch, or this commit's unpushed tag"},
		{"space / esc / q", "back to the graph"},
		{"ctrl+c", "quit"},
	}},
}

// stagingViewHelp is commitViewHelp for the uncommitted changes, where the
// view has keys a commit has no use for. It is a list of its own rather than
// a section added to the other, and what only applies to a commit is left
// out. It leads with the keys this screen adds: the list is taller than a
// 24-row terminal and scrolls there, as any help does in a window too short
// for it, and what is under the fold should be the keys every screen has.
var stagingViewHelp = []helpSection{
	{"Uncommitted changes", []keyBinding{
		{"a", "files: stage or unstage the file"},
		{"a", "diff: on a hunk's @@ line the hunk, below it the line"},
		{"v", "diff: pick lines for a, from here to where you move; esc lets go"},
		{"A", "files: stage or unstage everything; diff: this file"},
		{"d / D", "discard what a / A would stage, after asking"},
		{"s / S", "stash: the selected file / every file ticked, then a name"},
		{"c", "commit what is staged, or everything when nothing is"},
		{"e", "open the selected file in your editor; read again when it closes"},
		{"1 / 2 / 3  tab", "focus commit / files / diff, or cycle"},
		{"↑ / ↓  k / j", "move in the focused box"},
		{"pgup/pgdn  g / G", "move by ten; first / last"},
		{"wheel / click", "move in, or select, what is under the pointer"},
		{"y", "copy the diff (d)"},
		{"w", "show or hide whitespace in the diff"},
		{"#", "line numbers in one column, or two: old and new"},
		{"h", "files: show the selected file's history in the graph"},
		{"f / p / P", "fetch / pull / push your branch, as on the graph"},
		{"?", "toggle this help"},
		{"space / esc / q", "back to the graph"},
		{"ctrl+c", "quit"},
	}},
}

// conflictViewHelp is stagingViewHelp while a merge or cherry-pick is
// stopped in conflicts, where the keys that stage are put aside: a file is
// resolved whole, by taking a side or as edited, and then the merge ended.
// The status line names the sides by their branches.
var conflictViewHelp = []helpSection{
	{"Merge in progress", []keyBinding{
		{"✗ / ✓", "files: still in conflict / resolved"},
		{"o", "take the branch checked out's version of the file (or its deletion)"},
		{"t", "take the incoming branch's version of the file (or its deletion)"},
		{"n / N", "diff: to the next / previous conflict block, on to the next file"},
		{"o / t (diff)", "on a block: keep the checked-out branch's lines / take the incoming"},
		{"b / B (diff)", "on a block: keep both, the checked-out branch's first / the incoming"},
		{"e", "open the file in your editor, to resolve it by hand"},
		{"a", "mark the file resolved as it is on disk, once its markers are gone"},
		{"u", "undo the last block choice; or put a file resolved with o or t back in conflict"},
		{"c", "commit the merge, once nothing is left in conflict"},
		{"A", "abort the merge, after asking: all goes back to how it was"},
		{"space / esc / q", "back to the graph, the merge still in progress"},
		{"1 / 2 / 3  tab", "focus commit / files / diff, or cycle"},
		{"↑ / ↓  k / j", "move in the focused box"},
		{"pgup/pgdn  g / G", "move by ten; first / last"},
		{"wheel / click", "move in, or select, what is under the pointer"},
		{"y", "copy the diff (d)"},
		{"w", "show or hide whitespace in the diff"},
		{"#", "line numbers in one column, or two: old and new"},
		{"h", "files: show the selected file's history in the graph"},
		{"f / p / P", "fetch / pull / push your branch, as on the graph"},
		{"?", "toggle this help"},
		{"ctrl+c", "quit"},
	}},
}

// The help is a box over the screen, and a window shorter than the list
// would cut it off at the bottom with no way to reach the rest. So the list
// scrolls inside the box, between a title and a footer that stay put, and the
// box is never taller than the window.

// helpChromeRows is what the box draws around the list: the border, the
// padding, the title and the footer, and the blank line under one and over
// the other.
const helpChromeRows = 8

// helpChromeCols is the border and the padding on both sides.
const helpChromeCols = 6

// currentHelp is the sections "?" shows on the screen that is open: each
// screen lists the keys it answers to.
func (m model) currentHelp() []helpSection {
	switch {
	case m.inConflict():
		return conflictViewHelp
	case m.commitView.open && m.commitView.workingTree:
		return stagingViewHelp
	case m.commitView.open:
		return commitViewHelp
	}
	return helpSections
}

// helpLines is the list itself, a line per section title and binding, with a
// blank line between sections.
func helpLines(sections []helpSection) []string {
	keyWidth := 0
	for _, s := range sections {
		for _, b := range s.bindings {
			keyWidth = max(keyWidth, ansi.StringWidth(b.keys))
		}
	}

	sectionStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Current.SectionHeader))
	keyStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Current.Branch))

	var lines []string
	for i, s := range sections {
		if i > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, sectionStyle.Render(s.title))
		for _, b := range s.bindings {
			// Pad before styling: the escape codes would otherwise count toward
			// the width and misalign the descriptions.
			lines = append(lines, "  "+
				keyStyle.Render(b.keys+strings.Repeat(" ", keyWidth-ansi.StringWidth(b.keys)))+
				"   "+b.desc)
		}
	}
	return lines
}

// helpRows is how many lines of the list a window this tall has room for.
func helpRows(windowHeight int) int {
	return max(1, windowHeight-helpChromeRows)
}

// helpMaxScroll is how far the list on screen can be scrolled: nothing, when
// the window holds all of it. The renderer, the keys and the wheel all ask
// here, so none can scroll past what another would draw.
func (m model) helpMaxScroll() int {
	return max(0, len(helpLines(m.currentHelp()))-helpRows(m.windowHeight))
}

// scrollHelp moves the list by delta lines and stops at its ends.
func (m model) scrollHelp(delta int) model {
	m.helpScroll = max(0, min(m.helpScroll+delta, m.helpMaxScroll()))
	return m
}

// helpKey is the keyboard while the help is open: the keys that scroll a box
// anywhere else scroll this one. The last result is false for a key that is
// not one of them.
func (m model) helpKey(key string) (model, bool) {
	page := max(1, helpRows(m.windowHeight)-1)
	switch key {
	case "j", "down":
		return m.scrollHelp(1), true
	case "k", "up":
		return m.scrollHelp(-1), true
	case "ctrl+d", "pgdown":
		return m.scrollHelp(page), true
	case "ctrl+u", "pgup":
		return m.scrollHelp(-page), true
	case "g", "home", "ctrl+home":
		return m.scrollHelp(-m.helpScroll), true
	case "G", "end", "ctrl+end":
		return m.scrollHelp(m.helpMaxScroll()), true
	}
	return m, false
}

// renderHelp draws the key reference for the screen that is open, as a
// bordered box no larger than the window.
func (m model) renderHelp() string {
	return renderHelpSections(m.currentHelp(), m.helpScroll, m.windowWidth, m.windowHeight)
}

// renderHelpSections renders one or more sections of the reference, so a
// screen can show only the keys it answers to. In a window too short for the
// list it draws the part from scroll on, and marks the border at whichever
// end has more, as the commit view's boxes do; in one too narrow it cuts the
// lines short. A window of no size is taken to have room for everything.
func renderHelpSections(sections []helpSection, scroll, windowWidth, windowHeight int) string {
	lines := helpLines(sections)
	footer := "? / esc / q: close"
	// As wide as the widest line of the whole list, not of the part on
	// screen: a box sized to what it shows would grow and shrink as the list
	// was scrolled, and jump about the screen it is centred on.
	width := 0
	for _, line := range lines {
		width = max(width, ansi.StringWidth(line))
	}
	var marks scrollMarks
	if windowHeight > 0 && len(lines) > helpRows(windowHeight) {
		rows := helpRows(windowHeight)
		scroll = max(0, min(scroll, len(lines)-rows))
		marks = marksFor(len(lines), scroll, rows)
		lines = lines[scroll : scroll+rows]
		// Only when there is something to scroll: the hint is one more thing
		// to read on a screen that is already short of room.
		footer = "↑/↓: scroll • " + footer
	}

	content := append([]string{titleStyle.Padding(0).Render("Keyboard shortcuts"), ""}, lines...)
	content = append(content, "", helpStyle.Render(footer))
	width = max(width, ansi.StringWidth(footer))
	if room := max(1, windowWidth-helpChromeCols); windowWidth > 0 {
		width = min(width, room)
		for i, line := range content {
			content[i] = ansi.Truncate(line, room, "…")
		}
	}

	border := lipgloss.Color(theme.Current.BorderActive)
	box := lipgloss.NewStyle().
		// The width lipgloss is given takes in the padding on both sides.
		Width(width+helpChromeCols-2).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Padding(1, 2).
		Render(strings.Join(content, "\n"))
	return markScroll(box, marks, border)
}
