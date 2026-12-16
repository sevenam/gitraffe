package git

import (
	"errors"
	"fmt"
	"strings"
)

// Squashing: the commits at the top of the branch checked out made into one,
// with one message, on the commit below them.
//
// Rewriting commits is what gitraffe otherwise leaves to a terminal, so it is
// held to the case that changes nothing anyone else can see and nothing in the
// files: a run of commits that ends at HEAD, holds no merge, and is on no
// other ref — no remote-tracking branch (it would take a forced push), no
// other branch or tag (they would keep the old commits beside the new one).
// The tree of the new commit is HEAD's own, so no file changes and nothing
// can conflict.
//
// It is done as a soft reset to the commit below the run and an ordinary
// commit, so the repository's hooks run as for any commit; and if that commit
// is refused, the branch is put back where it was by another soft reset.
// Either way the old commits stay in the reflog.

var (
	// ErrSquashTooFew is returned, with nothing done, for fewer than two
	// commits.
	ErrSquashTooFew = errors.New("fewer than two commits")
	// ErrSquashNotAtHead is returned, with nothing done, when HEAD is not
	// one of the commits: squashing commits lower down would mean replaying
	// the ones above them, which is a rebase.
	ErrSquashNotAtHead = errors.New("the commits do not reach HEAD")
	// ErrSquashGap is returned, with nothing done, when the commits are not
	// one unbroken run down from HEAD. SquashGapError names the first one
	// missing.
	ErrSquashGap = errors.New("the commits are not one run")
	// ErrSquashMerge is returned, with nothing done, when a merge commit is
	// among them: flattening a merge is a question for a terminal.
	ErrSquashMerge = errors.New("a merge commit is among them")
	// ErrSquashRoot is returned, with nothing done, when the oldest of them
	// is the first commit of the history: there is nothing to squash onto.
	ErrSquashRoot = errors.New("the first commit of the history is among them")
	// ErrSquashShared is returned, with nothing done, when another ref holds
	// any of them; see SquashSharedError.
	ErrSquashShared = errors.New("the commits are on another branch or tag")
)

// SquashGapError is ErrSquashGap with the commit that breaks the run.
type SquashGapError struct{ Missing string }

func (e SquashGapError) Error() string { return ErrSquashGap.Error() + ": " + e.Missing }
func (e SquashGapError) Unwrap() error { return ErrSquashGap }

// SquashSharedError is ErrSquashShared with the refs that hold the commits,
// as full names (refs/remotes/origin/main).
type SquashSharedError struct{ Refs []string }

func (e SquashSharedError) Error() string {
	return ErrSquashShared.Error() + ": " + strings.Join(e.Refs, ", ")
}
func (e SquashSharedError) Unwrap() error { return ErrSquashShared }

// SquashPlan is what a squash of some commits would do.
type SquashPlan struct {
	Branch string // the branch checked out, short name
	Head   string // full hash of HEAD, the newest of the commits
	Base   string // full hash of the commit the new one goes onto
	// Subjects are the commits' subjects, oldest first.
	Subjects []string
}

// Message is what the new commit is offered as its message: the oldest
// commit's subject, which is usually what the run set out to do, and every
// subject in the run below it, oldest first, so nothing said is lost.
func (p SquashPlan) Message() string {
	if len(p.Subjects) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString(p.Subjects[0] + "\n")
	for _, s := range p.Subjects {
		sb.WriteString("\n* " + s)
	}
	return sb.String()
}

// PlanSquash says whether the commits (full hashes, in any order) can be
// squashed, and if so onto what. It changes nothing. See the top of this
// file for what is refused; the working tree is not looked at here, only by
// Squash, since nothing in planning depends on it.
func PlanSquash(dir string, hashes []string) (SquashPlan, error) {
	var plan SquashPlan
	state := ReadWorkingState(dir)
	switch {
	case state.Operation != "":
		return plan, fmt.Errorf("%w: %s", ErrInProgress, state.Operation)
	case state.Detached:
		return plan, ErrDetached
	}
	picked := map[string]bool{}
	for _, h := range hashes {
		picked[h] = true
	}
	if len(picked) < 2 {
		return plan, ErrSquashTooFew
	}
	head, err := Run(dir, "rev-parse", "--verify", "--quiet", "HEAD")
	if err != nil || head == "" {
		return plan, ErrNoHead
	}
	if !picked[head] {
		return plan, ErrSquashNotAtHead
	}
	ref, err := Run(dir, "symbolic-ref", "--quiet", "HEAD")
	if err != nil || ref == "" {
		return plan, ErrDetached
	}
	plan.Branch = strings.TrimPrefix(ref, "refs/heads/")
	plan.Head = head

	// The run is walked down from HEAD by first parent, one commit for each
	// one picked: the picked commits must be exactly those. The base is the
	// first parent of the last of them.
	// Pinned against a config that would print signatures among the lines.
	out, err := Run(dir, "-c", "log.showSignature=false", "log", "--first-parent", "--format=%H%x1f%P%x1f%s",
		fmt.Sprintf("--max-count=%d", len(picked)), head)
	if err != nil {
		return plan, err
	}
	type entry struct {
		hash, subject string
		parents       []string
	}
	var run []entry
	for _, line := range strings.Split(out, "\n") {
		fields := strings.SplitN(line, "\x1f", 3)
		if len(fields) != 3 {
			continue
		}
		run = append(run, entry{hash: fields[0], parents: strings.Fields(fields[1]), subject: fields[2]})
	}
	for _, e := range run {
		if !picked[e.hash] {
			return plan, SquashGapError{Missing: e.hash}
		}
	}
	if len(run) < len(picked) {
		// The history ran out before the picked commits did, so some of
		// them are not below HEAD at all.
		return plan, ErrSquashNotAtHead
	}
	for _, e := range run {
		if len(e.parents) > 1 {
			return plan, ErrSquashMerge
		}
	}
	oldest := run[len(run)-1]
	if len(oldest.parents) == 0 {
		return plan, ErrSquashRoot
	}
	plan.Base = oldest.parents[0]
	for i := len(run) - 1; i >= 0; i-- {
		plan.Subjects = append(plan.Subjects, run[i].subject)
	}

	// Any ref but the branch itself that holds the oldest commit holds some
	// of the run: one that holds a later one holds the oldest too. The stash
	// is left out: an entry made on top of these commits keeps them, and
	// they keep working for it.
	refs, err := Run(dir, "for-each-ref", "--format=%(refname)", "--contains", oldest.hash)
	if err != nil {
		return plan, err
	}
	var shared []string
	for _, r := range strings.Split(refs, "\n") {
		r = strings.TrimSpace(r)
		if r == "" || r == ref || r == "refs/stash" {
			continue
		}
		shared = append(shared, r)
	}
	if len(shared) > 0 {
		return plan, SquashSharedError{Refs: shared}
	}
	return plan, nil
}

// Squash replaces the commits (full hashes) with one commit holding all of
// their changes, with the message given, and returns it. It plans again
// first and refuses whatever PlanSquash refuses, and refuses too while
// tracked files have uncommitted changes: the new commit is made from the
// index, which must hold exactly HEAD's tree for it to hold only the commits'
// changes. Untracked files are not committed and are left alone.
//
// The result's Output is what git or a hook said when the commit was refused;
// the branch is then where it was.
func Squash(dir string, hashes []string, message string) (CommitResult, error) {
	var r CommitResult
	plan, err := PlanSquash(dir, hashes)
	if err != nil {
		return r, err
	}
	top, err := Toplevel(dir)
	if err != nil {
		return r, err
	}
	dirty, err := LocalChanges(top)
	if err != nil {
		return r, err
	}
	if dirty {
		return r, ErrLocalChanges
	}

	if out, err := runWrite(top, "", "reset", "--quiet", "--soft", plan.Base); err != nil {
		r.Output = out
		return r, err
	}
	out, err := runWrite(top, message, "commit", "--quiet", "--cleanup=whitespace", "--file=-")
	if err != nil {
		r.Output = out
		// Back where it was: a soft reset moves only the branch, and the
		// index still holds HEAD's tree, which is the tree of plan.Head.
		if rout, rerr := runWrite(top, "", "reset", "--quiet", "--soft", plan.Head); rerr != nil {
			r.Output = strings.TrimSpace(out + "\n" + rout)
		}
		return r, err
	}
	r.Hash, _ = Run(top, "rev-parse", "HEAD")
	r.Subject, _ = Run(top, "log", "-1", "--format=%s")
	return r, nil
}
