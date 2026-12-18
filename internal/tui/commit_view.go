package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/sevenam/gitraffe/internal/theme"
)

// commitView is the whole-screen look at one commit: what it is, which files
// it touched, and one of those files' diff.
//
// It is a screen of its own rather than more boxes on the main one because the
// graph is what gitraffe is for. Splitting the details panel three ways would
// have taken room from the graph on every screen to serve the question you ask
// on some of them; here the commit has the window, and Esc gives the graph
// back untouched.
type commitView struct {
	open bool
	// commit is the index the view is open on, with the hash it had when it
	// was opened. Indexes are renumbered by every reload — a new commit at the
	// top moves them all — so the hash is what says whether the commit under
	// the file list is still the same one. See followSelectionInCommitView.
	commit      int
	hash        string
	workingTree bool
	// focus is which box the keyboard drives: see the box constants.
	focus         int
	file          int // selected file, an index into the commit's DiffFiles
	filesTop      int // first file on screen; see fileTop
	detailsScroll int
	diffScroll    int
	// The uncommitted changes can be staged from here, which gives the diff
	// box a cursor; see staging.go. None of these mean anything on a commit.
	diffCursor int  // the line of the diff the cursor is on
	selecting  bool // "v" was pressed: the lines from diffAnchor to the cursor are picked
	diffAnchor int  // where the selection started
	// commitNext says the staging under way was started by "c" with nothing
	// staged, and the message box is to open when it has finished.
	commitNext bool
	// follow is where to put the cursor once the diff has been read again
	// after "a" in the diff box; see cursorFollow.
	follow *cursorFollow
	shown  fileKey // the entry the diff box is about, to find it again in a list read anew
	// want is where the selection should go once a change has been made and
	// the list read again, in order of preference.
	want []fileKey
	// queued is the entries "a" was pressed on in the file list while a
	// change was still being made, to be moved in turn once it is done; see
	// queueStage.
	queued []fileKey
}

// The commit view's boxes, numbered as they are labelled on screen.
const (
	commitBoxDetails = 1
	commitBoxFiles   = 2
	commitBoxDiff    = 3
)

// openCommitView opens the view on the selected commit. Focus starts on the
// file list: it is the one box you steer, and the diff follows it.
func (m model) openCommitView() (model, tea.Cmd) {
	if !m.ready || m.err != nil || m.selected < 0 || m.selected >= len(m.commits) {
		return m, nil
	}
	c := m.commits[m.selected]
	m.commitView = commitView{
		open:        true,
		commit:      m.selected,
		hash:        c.FullHash,
		workingTree: c.WorkingTree,
		focus:       commitBoxFiles,
	}
	m.commitView.file = max(0, m.filteredFile(c.DiffFiles))
	m.showFile()
	// Usually already loaded, since selecting a commit asks for its diff; this
	// covers opening the view before the answer arrived.
	return m, m.maybeLoadDiff()
}

// viewedCommit is the commit the view is open on, and whether there is one.
func (m model) viewedCommit() (commit, bool) {
	if m.commitView.commit < 0 || m.commitView.commit >= len(m.commits) {
		return commit{}, false
	}
	return m.commits[m.commitView.commit], true
}

// commitOnScreen is the commit the screen is about: the one the commit view is
// open on, or else the one selected in the graph. A key that acts on "this
// commit" works on either screen, and means the same thing on both.
func (m model) commitOnScreen() (commit, bool) {
	if m.commitView.open {
		return m.viewedCommit()
	}
	if m.selected < 0 || m.selected >= len(m.commits) {
		return commit{}, false
	}
	return m.commits[m.selected], true
}

// viewedFiles are the files of the commit on screen.
func (m model) viewedFiles() []fileDiff {
	c, ok := m.viewedCommit()
	if !ok {
		return nil
	}
	return c.DiffFiles
}

// updateCommitView is the keyboard while the view is open. It owns every key
// it is given: the graph behind it is not on screen, so a key meant for it
// would move something the user cannot see.
func (m model) updateCommitView(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if next, cmd, handled := m.stagingKey(msg); handled {
		return next, cmd
	}
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc", "q", " ":
		// q closes rather than quits, as it does in the help overlay: pressed
		// on a screen you stepped into, it means "back". Space closes too, so
		// the key that opened the view also shuts it.
		m.commitView = commitView{}
		return m, nil
	case "?":
		m.showHelp, m.helpScroll = true, 0
		return m, nil
	case "o":
		return m.openPullRequest()
	// The remote keys mean what they mean on the graph (issue #267): reading
	// a commit or staging is often what comes just before a pull or a push,
	// and stepping back to the graph for one key loses the place. The reload
	// each one ends in keeps the view open; see reloadRepo.
	case "f":
		if !m.ready {
			return m, nil
		}
		return m.startFetch()
	case "p":
		if !m.ready {
			return m, nil
		}
		return m.startPull()
	case "P":
		// On the commit open here: its unpushed tags are offered, as the
		// selected commit's are on the graph.
		return m.openPush()
	case "#":
		return m.toggleLineNumberColumns(), nil
	case "w":
		return m.toggleWhitespace(), nil
	case "y":
		return m.openCopyPrompt(), nil
	case "h":
		// Only from the file list, where a file is what is selected; in the
		// other boxes the selection is not something you can see.
		if m.commitView.focus == commitBoxFiles {
			return m.showFileHistory()
		}
		return m, nil
	case "1":
		m.commitView.focus = commitBoxDetails
		return m, nil
	case "2":
		m.commitView.focus = commitBoxFiles
		return m, nil
	case "3":
		m.commitView.focus = commitBoxDiff
		return m, nil
	case "tab":
		m.commitView.focus = m.commitView.focus%commitBoxDiff + 1
		return m, nil
	case "shift+tab":
		m.commitView.focus = (m.commitView.focus+1)%commitBoxDiff + 1
		return m, nil
	}

	switch m.commitView.focus {
	case commitBoxDetails:
		m.commitView.detailsScroll = scrollBy(m.commitView.detailsScroll, msg, m.maxScroll(commitBoxDetails))
	case commitBoxFiles:
		m = m.moveFileSelection(msg)
	case commitBoxDiff:
		if m.commitView.workingTree {
			return m.moveDiffCursor(msg), nil
		}
		m.commitView.diffScroll = scrollBy(m.commitView.diffScroll, msg, m.maxScroll(commitBoxDiff))
	}
	return m, nil
}

// scrollBy applies the shared scrolling keys to an offset, never past the last
// screenful. Clamping here rather than only where the box is drawn is what
// keeps a page-down at the end of a short diff from storing an offset the eye
// cannot see: scrolling back up would then do nothing for ten presses.
func scrollBy(offset int, msg tea.KeyMsg, most int) int {
	switch msg.String() {
	case "j", "down":
		offset++
	case "k", "up":
		offset--
	case "ctrl+d", "pgdown":
		offset += 10
	case "ctrl+u", "pgup":
		offset -= 10
	// A box of text has no cursor to put at the top of the screen, so home and
	// end mean the start and end of the text, as the ctrl forms do.
	case "g", "home", "ctrl+home":
		offset = 0
	case "G", "end", "ctrl+end":
		offset = most
	}
	return max(0, min(offset, most))
}

// maxScroll is how far a box can be scrolled: far enough to bring its last
// line into the box, and no further, so the end of the content is the end of
// the scrolling.
func (m model) maxScroll(box int) int {
	c, ok := m.viewedCommit()
	if !ok {
		return 0
	}
	l := m.currentCommitViewLayout()
	switch box {
	case commitBoxDetails:
		return max(0, lineCount(m.commitViewIdentity(c))-(l.detailsRows-2))
	case commitBoxDiff:
		files := c.DiffFiles
		if len(files) == 0 {
			return 0
		}
		// The path and the blank line under it are drawn above the hunks.
		body := files[max(0, min(m.commitView.file, len(files)-1))].Body
		return max(0, lineCount(body)+2-(l.rows-2))
	}
	return 0
}

func lineCount(s string) int {
	return strings.Count(s, "\n") + 1
}

// moveFileSelection walks the file list. Changing file puts the diff back at
// its top: it is a different file, so a line count carried over from the last
// one would mean nothing.
func (m model) moveFileSelection(msg tea.KeyMsg) model {
	files := m.viewedFiles()
	if len(files) == 0 {
		return m
	}
	was := m.commitView.file
	switch msg.String() {
	case "j", "down":
		m.commitView.file++
	case "k", "up":
		m.commitView.file--
	case "ctrl+d", "pgdown":
		m.commitView.file += 10
	case "ctrl+u", "pgup":
		m.commitView.file -= 10
	case "g", "ctrl+home":
		m.commitView.file = 0
	case "G", "ctrl+end":
		m.commitView.file = len(files) - 1
	case "home":
		m.commitView.file = m.fileTop(m.fileRows())
	case "end":
		rows := m.fileRows()
		m.commitView.file = m.fileTop(rows) + rows - 1
	default:
		return m
	}
	m.commitView.file = max(0, min(m.commitView.file, len(files)-1))
	if m.commitView.file != was {
		m.showFile()
	}
	return m
}

// Sizes for the commit view. The left column carries names and short counts,
// the right one carries code, so the split is not an even one.
const (
	minCommitLeftWidth = 22
	maxCommitLeftWidth = 56
	// A diff box narrower than this says nothing useful, so the columns are
	// evened out rather than leaving a sliver.
	minCommitDiffWidth = 24
	minCommitBoxRows   = 3
)

// commitViewLayout is how the window is divided in the commit view. The
// renderer draws from it and the mouse reads it, so both ask the same
// question — the same bargain panelLayout makes on the main screen.
type commitViewLayout struct {
	leftWidth, rightWidth int
	// rows is the height of both columns, borders included: the details and
	// files boxes share it and the diff box takes it whole.
	rows                  int
	detailsRows, fileRows int
}

// commitViewLayoutFor divides a window of this size, given how many lines the
// commit's own details come to. Details take what they need up to half the
// column; the file list is the part that grows without limit, so it gets the
// rest.
func commitViewLayoutFor(width, height, detailLines int) commitViewLayout {
	var l commitViewLayout
	l.leftWidth = min(max(width/3, minCommitLeftWidth), maxCommitLeftWidth)
	l.rightWidth = width - l.leftWidth
	if l.rightWidth < minCommitDiffWidth {
		l.leftWidth = width / 2
		l.rightWidth = width - l.leftWidth
	}

	// The header box takes three rows and the status line one. What is left is
	// shared, and a window too short for comfortable boxes gets cramped ones
	// rather than boxes that would push the status line off the screen.
	l.rows = max(height-4, 4)
	room := l.rows - 4 // both left-hand boxes' borders
	// Details take the lines they need, but never so many that the file list
	// has nowhere to draw: the list is the half of the column you steer.
	l.detailsRows = min(max(detailLines, 1), max(room-minCommitBoxRows, 1)) + 2
	l.fileRows = max(l.rows-l.detailsRows, 2)
	l.detailsRows = l.rows - l.fileRows
	return l
}

// currentCommitViewLayout is the division on screen right now.
func (m model) currentCommitViewLayout() commitViewLayout {
	lines := 0
	if c, ok := m.viewedCommit(); ok {
		lines = strings.Count(m.commitViewIdentity(c), "\n") + 1
	}
	return commitViewLayoutFor(m.windowWidth, m.windowHeight, lines)
}

// renderCommitView draws the whole screen: the box it shares with the graph,
// the three boxes, and a status line of its own.
func (m model) renderCommitView() string {
	c, ok := m.viewedCommit()
	if !ok {
		return "\n  That commit is no longer here. Press esc to go back."
	}
	l := m.currentCommitViewLayout()

	header := addBoxLabel(lipgloss.NewStyle().
		Width(m.windowWidth-2).
		Height(1).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(theme.Current.BorderInactive)).
		Padding(0, 1).
		Render(m.commitViewHeader(c)), commitViewTitle)

	identity, identityMarks := scrollLines(m.commitViewIdentity(c), m.commitView.detailsScroll, l.detailsRows-2, l.leftWidth-4)
	details := commitBox(identity, identityMarks,
		l.leftWidth, l.detailsRows, "[1]-commit", m.commitView.focus == commitBoxDetails)
	fileList, fileMarks := m.renderFileList(c, l.leftWidth-4, l.fileRows-2)
	files := commitBox(fileList, fileMarks,
		l.leftWidth, l.fileRows, fileBoxLabel(c), m.commitView.focus == commitBoxFiles)
	fileDiff, diffMarks := m.renderFileDiff(c, l.rightWidth-4, l.rows-2)
	diff := commitBox(fileDiff, diffMarks,
		l.rightWidth, l.rows, "[3]-diff", m.commitView.focus == commitBoxDiff)

	body := lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.JoinVertical(lipgloss.Left, details, files), diff)
	return fitScreen(fmt.Sprintf("%s\n%s\n%s", header, body, m.commitViewStatusLine()), m.windowHeight)
}

// commitViewHeader names the commit in the row the graph screen gives the
// repository, so stepping in and out reads as the same app rather than two.
//
// The subject is cut to what is left of the row rather than wrapped: the box
// is one line tall, and a second line would push every box below it down.
//
// The app's name and version stay at the right end, as on the graph, and it
// is the subject that gives way to them. A window too narrow for both keeps
// the commit, which is what this screen is for.
func (m model) commitViewHeader(c commit) string {
	// The box's borders take two columns and its padding two more.
	width := m.windowWidth - 4
	lead := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Current.Title)).Render("Commit: ")
	subject := ""
	switch {
	case c.WorkingTree && m.conflict.Operation != "":
		// Where the merge stands is the line that matters here, and it
		// is cut before it gives way to the app's name.
		lead = m.conflictHeader()
	case c.WorkingTree:
		lead += workingTreeStyle.Render("uncommitted changes")
	default:
		lead += commitHashStyle.Render(c.Hash) + "  "
		subject, _, _ = strings.Cut(c.Message, "\n")
	}
	leadWidth := ansi.StringWidth(ansi.Strip(lead))

	title := m.appTitle()
	// A gap of two between whatever is on the left and the title.
	room := width - leadWidth - lipgloss.Width(title) - 2
	if leadWidth > width {
		return ansi.Truncate(lead, width, "…")
	}
	if room < 0 || (subject != "" && room < 1) {
		return lead + ansi.Truncate(subject, max(width-leadWidth, 1), "…")
	}
	left := lead + ansi.Truncate(subject, room, "…")
	gap := width - lipgloss.Width(left) - lipgloss.Width(title)
	return left + strings.Repeat(" ", max(gap, 2)) + title
}

// commitViewIdentity is what fills the [1] box: for a commit what it is, and
// for the uncommitted changes where a commit of them would land, in the same
// labelled lines.
//
// The graph screen says the repository and the branch in its top box, which
// this screen gives to the commit. Without them nothing here says which
// repository is being staged in, or which branch "c" would commit to, until
// the commit box is already open. They are in this box and not the top one
// because this is where a commit's own fields are, and the top line has the
// app's name to fit as well.
func (m model) commitViewIdentity(c commit) string {
	if !c.WorkingTree {
		return commitIdentity(c)
	}
	var sb strings.Builder
	sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Current.Title)).Render("Repo:    "))
	sb.WriteString(m.repoName)
	sb.WriteString("\n")
	sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Current.Branch)).Render("Branch:  "))
	sb.WriteString(m.commitTarget())
	sb.WriteString("\n")
	// The row's own words say a merge is in progress, which is not yet
	// committed by definition.
	if m.conflict.Operation != "" {
		sb.WriteString(helpStyle.Render(c.Message))
	} else {
		sb.WriteString(helpStyle.Render(c.Message + " — not committed yet"))
	}
	sb.WriteString("\n")
	return sb.String()
}

// commitTarget is the branch a commit made now would be on, with how far it
// is from its upstream, as the graph's top box has it.
//
// Where "c" would be refused it says why instead, in the colour of a notice:
// it goes by the same workingState openCommitPrompt does, so the box cannot
// name a branch the key then turns down. A rebase leaves HEAD on no branch as
// well, and is named for what it is rather than as a detached HEAD.
func (m model) commitTarget() string {
	warn := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Current.Tag))
	state := m.workingState
	// Short, since the box is the narrow one: "main (merging)".
	if op := state.Operation; op != "" {
		what, ok := map[string]string{
			"merge": "merging", "rebase": "rebasing", "cherry-pick": "cherry-picking",
			"revert": "reverting", "conflict": "conflicts",
		}[op]
		if !ok {
			what = op
		}
		if state.Detached {
			return warn.Render("detached (" + what + ")")
		}
		return localBranchStyle.Render(m.currentBranch) + " " + warn.Render("("+what+")")
	}
	if state.Detached {
		return warn.Render("detached at " + m.currentCommit)
	}
	target := localBranchStyle.Render(m.currentBranch)
	if s := syncLabel(m.ahead, m.behind); s != "" {
		target += " " + s
	}
	return target
}

// fileBoxLabel puts the count in the box's own label, so "how many files did
// this touch" is answered without reading the list.
func fileBoxLabel(c commit) string {
	if !c.DiffLoaded {
		return "[2]-files"
	}
	// On the uncommitted changes the number worth knowing is how much of the
	// list a commit would take.
	if c.WorkingTree && len(c.DiffFiles) > 0 {
		return fmt.Sprintf("[2]-files-(%d-of-%d-staged)", stagedCount(c.DiffFiles), len(c.DiffFiles))
	}
	return fmt.Sprintf("[2]-files-(%d)", len(c.DiffFiles))
}

// commitBox draws one bordered box at exactly the size asked for. lipgloss
// Height is a minimum rather than a maximum, so the result is trimmed the way
// the main screen's panels are.
func commitBox(content string, marks scrollMarks, width, height int, label string, focused bool) string {
	border := lipgloss.Color(theme.Current.BorderInactive)
	if focused {
		border = lipgloss.Color(theme.Current.BorderActive)
	}
	box := lipgloss.NewStyle().
		Width(width-2).
		Height(height-2).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Padding(0, 1).
		Render(content)
	return markScroll(trimToHeight(addBoxLabel(box, label), height), marks, border)
}

// renderFileList is one row per file: what it is called, and how much of it
// changed.
func (m model) renderFileList(c commit, width, rows int) (string, scrollMarks) {
	if !c.DiffLoaded {
		return helpStyle.Render("Loading..."), scrollMarks{}
	}
	if len(c.DiffFiles) == 0 {
		return helpStyle.Render("No files changed"), scrollMarks{}
	}

	top := m.fileTop(rows)

	var lines []string
	for i := top; i < min(top+rows, len(c.DiffFiles)); i++ {
		f := c.DiffFiles[i]
		if c.WorkingTree && f.Conflicted {
			lines = append(lines, conflictFileRow(f, width, i == m.commitView.file, conflictKindLabel(f, m.conflict)))
			continue
		}
		lines = append(lines, fileRow(f, width, i == m.commitView.file, c.WorkingTree))
	}
	return strings.Join(lines, "\n"), marksFor(len(c.DiffFiles), top, rows)
}

// fileRow is "> path        +12 -3", the counts against the right edge so they
// line up however long the paths are. A path too long is cut from the left:
// the file's own name says more than the directories above it.
//
// With staging (the uncommitted changes) each row also says which side of the
// index it is on: "●" for staged, filled like a commit's marker because it is
// what the next commit will hold, and "○" for not, hollow like the
// uncommitted changes' own.
func fileRow(f fileDiff, width int, selected, staging bool) string {
	counts := fileCounts(f)
	countWidth := ansi.StringWidth(counts)
	marker := "  "
	if selected {
		marker = "> "
	}
	stage := ""
	if staging {
		stage = unstagedMarker + " "
		if f.Staged {
			stage = stagedMarker + " "
		}
		width -= 2
	}
	room := max(width-2-countWidth-1, 1)
	path := truncateLeft(f.Path, room)
	gap := max(room-ansi.StringWidth(path), 0) + 1

	if !selected {
		if f.Staged {
			stage = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Current.DiffAdd)).Render(stage)
		} else {
			stage = helpStyle.Render(stage)
		}
		return marker + stage + path + strings.Repeat(" ", gap) + counts
	}
	// The selected row is a band across the box, as the graph's row is: every
	// piece carries the background, since a reset inside one would end it.
	band := lipgloss.NewStyle().Background(lipgloss.Color(theme.Current.SelectedBg))
	row := band.Foreground(lipgloss.Color(theme.Current.SelectedFg)).Bold(true).Render(marker+stage+path) +
		band.Render(strings.Repeat(" ", gap)) +
		band.Render(ansi.Strip(counts))
	if pad := width - 2 - ansi.StringWidth(path) - gap - countWidth; pad > 0 {
		row += band.Render(strings.Repeat(" ", pad))
	}
	return row
}

// fileCounts is how much of a file changed, or why there is no count to give.
func fileCounts(f fileDiff) string {
	switch {
	case f.Untracked:
		return helpStyle.Render("untracked")
	case f.Binary:
		return helpStyle.Render("binary")
	}
	add := lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Current.DiffAdd)).Render(fmt.Sprintf("+%d", f.Added))
	del := lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Current.DiffDel)).Render(fmt.Sprintf("-%d", f.Removed))
	return add + " " + del
}

// renderFileDiff is the selected file's hunks, coloured as the details panel
// colours them.
func (m model) renderFileDiff(c commit, width, rows int) (string, scrollMarks) {
	if !c.DiffLoaded {
		return helpStyle.Render("Loading..."), scrollMarks{}
	}
	files := c.DiffFiles
	if len(files) == 0 {
		return helpStyle.Render("Nothing to show"), scrollMarks{}
	}
	at := max(0, min(m.commitView.file, len(files)-1))
	f := files[at]

	var sb strings.Builder
	sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Current.DiffHeader)).Render(f.Path))
	d := stagingDiffOf(files, at, c.WorkingTree)
	if c.WorkingTree {
		// How much of it the next commit would hold is the first thing to
		// know about it; the marks below say which parts.
		side := "not staged"
		switch {
		case f.Untracked:
			side = "untracked"
		case d.staged != nil && d.unstaged != nil:
			side = "partly staged"
		case f.Staged:
			side = "staged"
		}
		if f.Conflicted {
			side = "in conflict — " + conflictKindLabel(f, m.conflict)
			if f.Resolved {
				side = "resolved — " + conflictKindLabel(f, m.conflict)
			}
		}
		sb.WriteString(helpStyle.Render("  " + side))
	}
	sb.WriteString("\n\n")
	switch {
	case c.WorkingTree && f.Conflicted && !f.Resolved && f.Binary:
		sb.WriteString(helpStyle.Render(f.Body))
	case c.WorkingTree && f.Conflicted && !f.Resolved && len(d.lines) > 0:
		m.renderConflictFile(&sb, d, width)
	case c.WorkingTree && f.Conflicted && f.Resolved && len(d.lines) == 0:
		sb.WriteString(helpStyle.Render("Resolved as " + m.conflict.Ours + " already has it: the commit changes nothing here"))
	case c.WorkingTree && f.Conflicted && f.Body == "":
		sb.WriteString(helpStyle.Render("Empty file"))
	case f.Untracked && f.Body == "":
		sb.WriteString(helpStyle.Render("Empty file"))
	case len(d.lines) == 0:
		sb.WriteString(helpStyle.Render("No textual change"))
	default:
		gutter := newDiffGutter(d.numbers(), m.twoLineNumbers)
		// Only the uncommitted changes have sides to mark.
		marks := 0
		if c.WorkingTree {
			marks = stageMarkWidth
		}
		for i, l := range d.lines {
			picked := m.linePicked(d, i)
			if marks > 0 {
				sb.WriteString(stageMark(l, picked))
			}
			if picked {
				sb.WriteString(gutter.renderPicked(i))
				sb.WriteString(pickedDiffLine(l.text, width-gutter.width()-marks, m.showWhitespace))
			} else {
				sb.WriteString(gutter.render(i))
				sb.WriteString(styleDiffLine(l.text, m.showWhitespace))
			}
			sb.WriteString("\n")
		}
	}
	return scrollLines(sb.String(), m.diffTop(rows), rows, width)
}

// commitViewStatusLine is the view's own bottom line: what this screen can do,
// after the way to the full list and the way out.
func (m model) commitViewStatusLine() string {
	// P's tag-or-branch question is asked on this line, and the keys it
	// takes are only named here.
	if m.push.asking {
		return truncateLines(lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.Color(theme.Current.Tag)).Render(m.pushQuestion()), m.windowWidth)
	}
	// Ahead of the notice, as on the graph screen: f, p and P keep running
	// after the key, and the line has to say so until they finish.
	if running := m.remoteRunning(); running != "" {
		return truncateLines(lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.Color(theme.Current.Tag)).Render(running), m.windowWidth)
	}
	// A notice takes the line while there is one, as it does on the graph
	// screen: it answers the key just pressed, and the hints can wait.
	if m.notice != "" {
		return truncateLines(lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.Color(theme.Current.Tag)).Render(m.notice), m.windowWidth)
	}
	// For as long as the box is open, since the first letter typed into it
	// would take a notice away: what is about to be committed is more than
	// was asked for by name.
	if p := m.commitPrompt; p.open && p.autoStaged > 0 {
		return truncateLines(lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.Color(theme.Current.Tag)).Render(autoStagedNotice(p.autoStaged)), m.windowWidth)
	}
	// Ahead of the hints: this outlives the key that started it.
	if m.committing {
		return truncateLines(lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.Color(theme.Current.Tag)).Render("Committing..."), m.windowWidth)
	}
	if m.inConflict() {
		return pinRight(m.conflictHints(), m.filePosition(), m.windowWidth)
	}
	if m.commitView.workingTree {
		// a is named for what it would take from where the cursor is, since
		// that changes with the box and with the line. A is left to "?":
		// the line has room for one way to stage.
		s := "a: stage"
		if m.commitView.focus == commitBoxDiff {
			s = "a: stage hunk"
			// Below a hunk's header the key takes the one line.
			if !m.cursorTakesHunk(m.stagingDiff()) {
				s = "a: stage line"
			}
		}
		hints := "?: help • space: back • " + s + " • d: discard • c: commit • e: edit • w: whitespace"
		// Picking lines is a mode with keys of its own, and esc leaves it
		// rather than the view.
		if m.commitView.selecting {
			hints = "a: stage these lines • d: discard them • ↑/↓/j/k: pick more • esc: let go • ?: help"
		}
		// In the diff box the key goes the way of the line under the
		// cursor, which may be the file's other side.
		unstage := false
		if f, ok := m.selectedFile(); ok {
			unstage = f.Staged
			if m.commitView.focus == commitBoxDiff {
				unstage = m.actsOnStaged(m.stagingDiff())
			}
		}
		if unstage {
			hints = strings.ReplaceAll(hints, "a: stage", "a: unstage")
		}
		return pinRight(hints, m.filePosition(), m.windowWidth)
	}
	// A commit has nothing to stage, so the line is what is left of the
	// other: the same keys in the same places.
	return pinRight("?: help • space: back • o: PR • w: whitespace",
		m.filePosition(), m.windowWidth)
}

// filePosition says which file of the list is selected, e.g. "3/12 · 25%", in
// the corner where the graph screen says which commit is. The box's label has
// the total; in a list longer than the box, this is how far down it you are.
func (m model) filePosition() string {
	c, ok := m.viewedCommit()
	if !ok || !c.DiffLoaded {
		return ""
	}
	total := len(c.DiffFiles)
	if total == 0 {
		return ""
	}
	pos := max(0, min(m.commitView.file, total-1)) + 1
	return fmt.Sprintf("%s/%s · %d%%", thousands(pos), thousands(total), pos*100/total)
}

// fileTop is the first file drawn in a list of this many rows. It follows the
// selection the way the graph's window does, staying where it was left until
// the selection leaves it, so home and end have a screenful to be the top and
// bottom of. The renderer and the mouse both ask here, so they cannot disagree
// about which file a row holds; and since the selection is always brought back
// on screen, a top left over from another commit can't hide it.
func (m model) fileTop(rows int) int {
	return followWindow(m.commitView.filesTop, m.commitView.file, len(m.viewedFiles()), rows)
}

// fileRows is how many files the list has room for on screen now.
func (m model) fileRows() int {
	return m.currentCommitViewLayout().fileRows - 2
}

// scrollLines applies a scroll offset and cuts content to the box it is drawn
// in, clamping the offset so scrolling past the end stops at the last line
// rather than emptying the box.
func scrollLines(content string, offset, rows, width int) (string, scrollMarks) {
	lines := strings.Split(truncateLines(content, width), "\n")
	offset = max(0, min(offset, len(lines)-1))
	marks := marksFor(textLines(lines), offset, rows)
	lines = lines[offset:]
	if len(lines) > rows && rows > 0 {
		lines = lines[:rows]
	}
	return strings.Join(lines, "\n"), marks
}

// truncateLeft cuts a path from the front, since its last part identifies it
// and the directories above it are context.
func truncateLeft(s string, width int) string {
	if width < 1 {
		return ""
	}
	if ansi.StringWidth(s) <= width {
		return s
	}
	runes := []rune(s)
	for i := range runes {
		tail := string(runes[i:])
		if ansi.StringWidth(tail)+1 <= width {
			return "…" + tail
		}
	}
	return "…"
}

// fitScreen forces a screen to exactly the window's height, as View does for
// the main one: short screens are padded so the background reaches the bottom,
// long ones cut so nothing scrolls the terminal.
func fitScreen(screen string, height int) string {
	lines := strings.Split(screen, "\n")
	for len(lines) < height {
		lines = append(lines, "")
	}
	return strings.Join(lines[:height], "\n")
}

// followSelectionInCommitView puts an open view back on its commit after a
// reload. The graph has already found it — applyReselect selects the same
// commit again — so the view follows the selection, and only has to work out
// whether that is still the commit it was opened on.
//
// It usually is, and then the file you were reading and how far down it you
// were are kept: a reload is "show me this again". When it isn't — an amend or
// a rebase replaces a commit rather than moving it — the view starts again,
// since a file list from the old commit would describe the new one wrongly.
func (m *model) followSelectionInCommitView() {
	if !m.commitView.open {
		return
	}
	m.commitView.commit = m.selected
	c, ok := m.viewedCommit()
	if ok && c.WorkingTree == m.commitView.workingTree &&
		(c.WorkingTree || c.FullHash == m.commitView.hash) {
		return
	}
	m.commitView.hash, m.commitView.workingTree = "", false
	if ok {
		m.commitView.hash, m.commitView.workingTree = c.FullHash, c.WorkingTree
	}
	m.commitView.file = 0
	m.commitView.detailsScroll = 0
	m.showFile()
}

// commitViewMouse is the wheel and the click while the view is open. It works
// the way the graph screen's does: the wheel drives whatever the pointer is
// over without taking focus, and a click on a file selects it.
func (m model) commitViewMouse(msg tea.MouseMsg) (model, tea.Cmd) {
	box := m.commitViewBoxAt(msg.X, msg.Y)
	if box == 0 {
		return m, nil
	}

	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
		if box == commitBoxFiles {
			if i := m.fileAt(msg.Y); i >= 0 && i != m.commitView.file {
				m.commitView.file = i
				m.showFile()
			}
		}
		// On the uncommitted changes a click in the diff puts the cursor on
		// that line, as a click in the list selects that file.
		if box == commitBoxDiff && m.commitView.workingTree {
			if i := m.diffLineAt(msg.Y); i >= 0 {
				m.commitView.diffCursor = i
			}
		}
		return m, nil
	}

	var delta int
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		delta = -mouseScrollLines
	case tea.MouseButtonWheelDown:
		delta = mouseScrollLines
	default:
		return m, nil
	}

	switch box {
	case commitBoxDetails:
		m.commitView.detailsScroll = max(0, m.commitView.detailsScroll+delta)
	case commitBoxFiles:
		// The list has a selection, so the wheel moves it rather than sliding
		// the rows underneath it, which is what the graph does too.
		if files := m.viewedFiles(); len(files) > 0 {
			was := m.commitView.file
			m.commitView.file = max(0, min(m.commitView.file+delta, len(files)-1))
			if m.commitView.file != was {
				m.showFile()
			}
		}
	case commitBoxDiff:
		// Where the box follows a cursor the wheel moves the cursor, as it
		// moves the selection in the file list.
		if _, ok := m.selectedFile(); ok && m.commitView.workingTree {
			m.commitView.diffCursor = max(0, min(m.commitView.diffCursor+delta, m.diffLineCount()-1))
			return m, nil
		}
		m.commitView.diffScroll = max(0, m.commitView.diffScroll+delta)
	}
	return m, nil
}

// commitViewBoxAt reports which box covers a point, or 0 for the header row,
// the status line and anything outside the window.
func (m model) commitViewBoxAt(x, y int) int {
	if y < commitViewTopRow || y >= m.windowHeight-1 || x < 0 || x >= m.windowWidth {
		return 0
	}
	l := m.currentCommitViewLayout()
	if x >= l.leftWidth {
		return commitBoxDiff
	}
	if y < commitViewTopRow+l.detailsRows {
		return commitBoxDetails
	}
	return commitBoxFiles
}

// fileAt is the file drawn on screen row y, or -1 for the rows past the end of
// a short list. It reads the same scroll offset the list was drawn with, so a
// click lands on the row it pointed at.
func (m model) fileAt(y int) int {
	l := m.currentCommitViewLayout()
	// The files box starts under the details box, and its own border takes the
	// first row.
	row := y - (commitViewTopRow + l.detailsRows) - 1
	if row < 0 || row >= l.fileRows-2 {
		return -1
	}
	i := m.fileTop(l.fileRows-2) + row
	if i >= len(m.viewedFiles()) {
		return -1
	}
	return i
}

// The marks a file's row carries on the uncommitted changes; see fileRow.
const (
	stagedMarker   = "●"
	unstagedMarker = "○"
)

// commitViewTopRow is the first row the boxes are drawn on: the header box
// above them takes three, as the repository box does on the graph screen.
const commitViewTopRow = 3
