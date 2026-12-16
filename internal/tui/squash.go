package tui

import (
	"errors"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/sevenam/gitraffe/internal/git"
	"github.com/sevenam/gitraffe/internal/theme"
)

// Picking and squashing (issue #277).
//
// "a" on the graph picks the selected commit, or puts it back, and "A" picks
// every commit on the line of history from the one last picked to the one
// selected. Picked commits are marked in the graph, and stay picked across a
// reload, being held by hash; esc lets them all go. The set is not tied to
// what will be done with it: each thing that takes several commits says for
// itself which sets it takes.
//
// "z" squashes the picked commits into one, which git.Squash allows only for
// a run that ends at HEAD on the branch checked out, holds no merge, and is
// on no other branch, tag or remote. Lower case, as "m" is: it only opens the
// message box, offered the commits' subjects, and nothing is rewritten until
// enter there. Esc closes the box with nothing done and the picks kept.

// squashBox is the message box "z" opens.
type squashBox struct {
	prompt commitPrompt
	hashes []string // the commits to squash, as they were picked
	plan   git.SquashPlan
}

type squashPlannedMsg struct {
	repoPath string
	hashes   []string
	plan     git.SquashPlan
	err      error
}

type squashedMsg struct {
	repoPath string
	count    int
	branch   string
	result   git.CommitResult
	err      error
}

// togglePick is "a": the selected commit picked, or put back.
func (m model) togglePick() model {
	c, ok := m.commitOnScreen()
	if !ok || c.WorkingTree || c.FullHash == "" {
		m.notice = "These are your uncommitted changes — pick commits with a"
		return m
	}
	m.picked = ownPicks(m.picked)
	if m.picked[c.FullHash] {
		delete(m.picked, c.FullHash)
		if m.lastPicked == c.FullHash {
			m.lastPicked = ""
		}
	} else {
		m.picked[c.FullHash] = true
		m.lastPicked = c.FullHash
	}
	m.notice = m.pickedNotice()
	return m
}

// pickRun is "A": every commit on the line from the one last picked to the
// one selected, whichever is above the other. The line is followed by first
// parents, the way a branch's own history goes, so a run picked across a
// merge does not take the other side's commits with it.
func (m model) pickRun() model {
	c, ok := m.commitOnScreen()
	if !ok || c.WorkingTree || c.FullHash == "" {
		m.notice = "These are your uncommitted changes — pick commits with a"
		return m
	}
	if m.lastPicked == "" || !m.picked[m.lastPicked] {
		// With nothing to run from, A picks the one commit, as a would.
		if !m.picked[c.FullHash] {
			return m.togglePick()
		}
		return m
	}
	run := m.firstParentRun(c.FullHash, m.lastPicked)
	if run == nil {
		run = m.firstParentRun(m.lastPicked, c.FullHash)
	}
	if run == nil {
		m.notice = "Not picked: " + c.Hash + " is not on one line of history with the commit last picked — pick it with a"
		return m
	}
	m.picked = ownPicks(m.picked)
	for _, h := range run {
		m.picked[h] = true
	}
	m.lastPicked = c.FullHash
	m.notice = m.pickedNotice()
	return m
}

// firstParentRun is the commits from top down to bottom by first parents,
// both included, or nil when bottom is not on that line among the commits
// read.
func (m model) firstParentRun(top, bottom string) []string {
	// A commit's parents are read as seven-character hashes, so they are
	// looked up by that much of each hash; one shared by two commits is no
	// answer, and the walk stops there rather than guess.
	const short = 7
	byShort := make(map[string]int, len(m.commits))
	for i, c := range m.commits {
		if len(c.FullHash) < short || c.WorkingTree {
			continue
		}
		if _, twice := byShort[c.FullHash[:short]]; twice {
			byShort[c.FullHash[:short]] = -1
			continue
		}
		byShort[c.FullHash[:short]] = i
	}
	i := -1
	for j, c := range m.commits {
		if c.FullHash == top && !c.WorkingTree {
			i = j
			break
		}
	}
	var run []string
	for i >= 0 {
		c := m.commits[i]
		run = append(run, c.FullHash)
		if c.FullHash == bottom {
			return run
		}
		if len(c.Parents) == 0 || len(c.Parents[0]) < short {
			return nil
		}
		next, ok := byShort[c.Parents[0][:short]]
		if !ok {
			return nil
		}
		i = next
	}
	return nil
}

// ownPicks is a copy of the picked set to change. The model is a value, and
// copies of it (the stale one drawn during a reload) would otherwise share
// one map and see each other's picks.
func ownPicks(picked map[string]bool) map[string]bool {
	own := make(map[string]bool, len(picked)+1)
	for h := range picked {
		own[h] = true
	}
	return own
}

// clearPicks is esc while commits are picked.
func (m model) clearPicks() model {
	m.picked, m.lastPicked = nil, ""
	m.notice = "Nothing picked"
	return m
}

// prunePicks drops picks of commits a reload no longer read: rewritten,
// dropped, or out of a filter's reach. A pick nobody can see is one nobody
// remembers making.
func (m *model) prunePicks() {
	if len(m.picked) == 0 {
		return
	}
	m.picked = ownPicks(m.picked)
	seen := make(map[string]bool, len(m.commits))
	for _, c := range m.commits {
		seen[c.FullHash] = true
	}
	for h := range m.picked {
		if !seen[h] {
			delete(m.picked, h)
		}
	}
	if !m.picked[m.lastPicked] {
		m.lastPicked = ""
	}
	if len(m.picked) == 0 {
		m.picked = nil
	}
}

// pickedNotice says how many commits are picked and what can be done with
// them.
func (m model) pickedNotice() string {
	switch n := len(m.picked); n {
	case 0:
		return "Nothing picked"
	case 1:
		return "1 commit picked — a picks more, A a run of them, esc lets go"
	default:
		return fmt.Sprintf("%d commits picked — z squashes them, esc lets go", n)
	}
}

// pickedHashes is the picked set, in the order of the graph.
func (m model) pickedHashes() []string {
	var hashes []string
	for _, c := range m.commits {
		if m.picked[c.FullHash] {
			hashes = append(hashes, c.FullHash)
		}
	}
	return hashes
}

// openSquash is "z": the picked commits planned, which opens the box once
// git has said they can be squashed.
func (m model) openSquash() (model, tea.Cmd) {
	if !m.ready || m.err != nil || m.squashing {
		return m, nil
	}
	hashes := m.pickedHashes()
	switch {
	case len(hashes) == 0:
		m.notice = "Pick the commits to squash with a (A picks a run), then z"
		return m, nil
	case len(hashes) == 1:
		m.notice = "Only one commit picked — pick the others to squash it with"
		return m, nil
	case m.branchBlocked() != "":
		m.notice = m.branchBlocked() + " is running — squash when it has finished"
		return m, nil
	case m.workingState.Operation != "":
		m.notice = inProgressNotice(m.workingState.Operation)
		return m, nil
	case m.workingState.Detached || m.currentBranch == "":
		m.notice = "Not squashed: HEAD is on no branch"
		return m, nil
	}
	// Asked before the box opens, so that nobody writes a message for
	// nothing. git.Squash asks again.
	if dirty, _ := git.LocalChanges(m.repoPath); dirty {
		m.notice = squashDirtyNotice
		return m, nil
	}
	m.squashing = true
	return m, squashPlanCmd(m.repoPath, hashes)
}

const squashDirtyNotice = "Not squashed: you have uncommitted changes — commit or stash them first"

func squashPlanCmd(repoPath string, hashes []string) tea.Cmd {
	return func() tea.Msg {
		plan, err := git.PlanSquash(repoPath, hashes)
		return squashPlannedMsg{repoPath: repoPath, hashes: hashes, plan: plan, err: err}
	}
}

// finishSquashPlan opens the box with the commits' subjects in it, or says
// why they cannot be squashed.
func (m model) finishSquashPlan(msg squashPlannedMsg) model {
	m.squashing = false
	if msg.err != nil {
		m.notice = m.squashFailedNotice(msg.err, "")
		return m
	}
	b := &m.squash
	b.hashes, b.plan = msg.hashes, msg.plan
	b.prompt = commitPrompt{}
	b.prompt.start()
	b.prompt.open = true
	b.prompt.focusField(false)
	b.prompt.resize(m.windowWidth)
	subject, body, _ := strings.Cut(msg.plan.Message(), "\n")
	b.prompt.subject.SetValue(strings.TrimSpace(subject))
	b.prompt.body.SetValue(strings.TrimSpace(body))
	return m
}

// updateSquash is the keyboard while the box is open.
func (m model) updateSquash(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	b := &m.squash
	answer, cmd := b.prompt.edit(msg, m.windowWidth)
	switch answer {
	case promptCancel:
		m.notice = "Nothing squashed"
		return m, nil
	case promptSubmit:
	default:
		return m, cmd
	}
	// Something may have started while the box was open.
	if busy := m.branchBlocked(); busy != "" {
		b.prompt.open = true
		b.prompt.failure = busy + " is running — squash when it has finished"
		return m, nil
	}
	m.squashing = true
	return m, squashCmd(m.repoPath, b.hashes, b.plan.Branch, b.prompt.message())
}

func squashCmd(repoPath string, hashes []string, branch, message string) tea.Cmd {
	return func() tea.Msg {
		result, err := git.Squash(repoPath, hashes, message)
		return squashedMsg{repoPath: repoPath, count: len(hashes), branch: branch, result: result, err: err}
	}
}

// finishSquash shows the new commit, or gives the message back with the
// reason it was refused.
func (m model) finishSquash(msg squashedMsg) (model, tea.Cmd) {
	m.squashing = false
	if msg.err != nil {
		notice := m.squashFailedNotice(msg.err, msg.result.Output)
		if msg.result.Output != "" {
			// A hook said no, or git did: what it said is shown where the
			// message can be changed to suit it, as for a commit.
			m.squash.prompt.open = true
			m.squash.prompt.failure = msg.result.Output
		}
		m.notice = notice
		return m, nil
	}
	m.squash = squashBox{}
	m.picked, m.lastPicked = nil, ""
	next, cmd := m.reloadRepo()
	next.reselect = msg.result.Hash
	next.notice = fmt.Sprintf("Squashed %d commits on %s into %s — %s", msg.count, msg.branch,
		shortHash(msg.result.Hash), msg.result.Subject)
	return next, cmd
}

func (m model) squashFailedNotice(err error, output string) string {
	var gap git.SquashGapError
	var shared git.SquashSharedError
	switch {
	case errors.As(err, &gap):
		return "Not squashed: " + shortHash(gap.Missing) + " is between the picked commits — pick it too, or squash fewer"
	case errors.As(err, &shared):
		return "Not squashed: the commits are on " + shortRefs(shared.Refs) + " too — " +
			"squashing them would need a forced push or leave copies behind"
	case errors.Is(err, git.ErrSquashNotAtHead):
		return "Not squashed: only commits at the top of " + m.currentBranch + ", down from the one checked out, can be squashed"
	case errors.Is(err, git.ErrSquashMerge):
		return "Not squashed: a merge is among the commits — use a terminal"
	case errors.Is(err, git.ErrSquashRoot):
		return "Not squashed: the first commit of the history is among them, with nothing below it"
	case errors.Is(err, git.ErrSquashTooFew):
		return "Only one commit picked — pick the others to squash it with"
	case errors.Is(err, git.ErrLocalChanges):
		return squashDirtyNotice
	case errors.Is(err, git.ErrDetached):
		return "Not squashed: HEAD is on no branch"
	case errors.Is(err, git.ErrNoHead):
		return "Not squashed: the branch has no commits yet"
	case errors.Is(err, git.ErrInProgress):
		return inProgressNotice(strings.TrimPrefix(err.Error(), git.ErrInProgress.Error()+": "))
	}
	reason := firstLine(output)
	if reason == "" {
		reason = err.Error()
	}
	return "Not squashed: " + reason
}

// shortRefs names refs as they are read in the graph: origin/main, v1.0.
func shortRefs(refs []string) string {
	names := make([]string, 0, len(refs))
	for _, r := range refs {
		for _, prefix := range []string{"refs/heads/", "refs/remotes/", "refs/tags/"} {
			if strings.HasPrefix(r, prefix) {
				r = strings.TrimPrefix(r, prefix)
				break
			}
		}
		names = append(names, r)
	}
	if len(names) > 3 {
		names = append(names[:3], fmt.Sprintf("%d more", len(names)-3))
	}
	return strings.Join(names, ", ")
}

// render draws the box: the commit box, under the squash's own title.
func (b squashBox) render(windowWidth int) string {
	note := fmt.Sprintf("  %d commits on %s, into one", len(b.hashes), b.plan.Branch)
	return b.prompt.renderAs(windowWidth, "Squash", note, "squash", "cancel")
}

// pickMarkGlyph is drawn in the second column of a picked commit's row: the
// commit view's mark for a staged file, in the same green, since picking is
// that view's "a" brought to the graph.
const pickMarkGlyph = stagedMarker

// pickColumnWidth is the column every graph row keeps between the marks and
// the labels, so a mark never touches a branch name. It is kept whether or
// not anything is picked: a column that came and went with the first pick
// would shift the whole graph sideways under the key that was pressed.
func (m model) pickColumnWidth() int {
	return 1
}

func pickMarkStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Current.DiffAdd)).Bold(true)
}
