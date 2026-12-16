package git

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// squashRepo is main with four commits, "first" to "fourth", each changing
// one line of numbered.txt, and returns their hashes oldest first.
func squashRepo(t *testing.T) (dir string, git func(...string), hashes []string) {
	t.Helper()
	dir, git = stageRepo(t)
	first, _ := Run(dir, "rev-parse", "HEAD")
	hashes = append(hashes, first)
	body := numbered(30)
	for i, name := range []string{"second", "third", "fourth"} {
		body = strings.Replace(body, "line "+string(rune('2'+i))+"\n", name+"\n", 1)
		write(t, dir, "numbered.txt", body)
		git("commit", "-qam", name)
		h, _ := Run(dir, "rev-parse", "HEAD")
		hashes = append(hashes, h)
	}
	return dir, git, hashes
}

func TestSquash(t *testing.T) {
	dir, _, hashes := squashRepo(t)
	tree, _ := Run(dir, "rev-parse", "HEAD^{tree}")
	write(t, dir, "untracked.txt", "left alone\n")

	plan, err := PlanSquash(dir, []string{hashes[3], hashes[2], hashes[1]})
	if err != nil {
		t.Fatalf("PlanSquash: %v", err)
	}
	if plan.Base != hashes[0] || plan.Head != hashes[3] || plan.Branch != "main" {
		t.Errorf("plan = %+v, want base first, head fourth, on main", plan)
	}
	if want := "second\n\n* second\n* third\n* fourth"; plan.Message() != want {
		t.Errorf("Message() = %q, want %q", plan.Message(), want)
	}

	r, err := Squash(dir, []string{hashes[1], hashes[2], hashes[3]}, "all three\n\nin one")
	if err != nil {
		t.Fatalf("Squash: %v: %s", err, r.Output)
	}
	if head, _ := Run(dir, "rev-parse", "HEAD"); head != r.Hash || r.Subject != "all three" {
		t.Errorf("result %+v, HEAD %s", r, head)
	}
	if parent, _ := Run(dir, "rev-parse", "HEAD^"); parent != hashes[0] {
		t.Errorf("the new commit's parent is %s, want first", parent)
	}
	if got, _ := Run(dir, "rev-parse", "HEAD^{tree}"); got != tree {
		t.Errorf("the tree changed: %s, want %s", got, tree)
	}
	if msg, _ := Run(dir, "log", "-1", "--format=%B"); msg != "all three\n\nin one" {
		t.Errorf("message %q", msg)
	}
	if dirty, _ := LocalChanges(dir); dirty {
		t.Error("the squash left changes behind")
	}
	if read(t, dir, "untracked.txt") != "left alone\n" {
		t.Error("the untracked file was touched")
	}
}

// Every refusal leaves the branch where it was.
func TestSquashRefusals(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, dir string, git func(...string), h []string) []string
		want  error
	}{
		{"one commit", func(t *testing.T, dir string, git func(...string), h []string) []string {
			return []string{h[3], h[3]}
		}, ErrSquashTooFew},
		{"not at HEAD", func(t *testing.T, dir string, git func(...string), h []string) []string {
			return []string{h[1], h[2]}
		}, ErrSquashNotAtHead},
		{"a gap", func(t *testing.T, dir string, git func(...string), h []string) []string {
			return []string{h[3], h[1]}
		}, ErrSquashGap},
		{"the first commit", func(t *testing.T, dir string, git func(...string), h []string) []string {
			return h
		}, ErrSquashRoot},
		{"on a remote", func(t *testing.T, dir string, git func(...string), h []string) []string {
			git("update-ref", "refs/remotes/origin/main", h[2])
			return []string{h[3], h[2]}
		}, ErrSquashShared},
		{"on another branch", func(t *testing.T, dir string, git func(...string), h []string) []string {
			git("branch", "other", h[3])
			return []string{h[3], h[2]}
		}, ErrSquashShared},
		{"tagged", func(t *testing.T, dir string, git func(...string), h []string) []string {
			git("tag", "v1", h[2])
			return []string{h[3], h[2]}
		}, ErrSquashShared},
		{"a merge", func(t *testing.T, dir string, git func(...string), h []string) []string {
			git("switch", "-q", "-c", "side", h[0])
			write(t, dir, "side.txt", "side\n")
			git("add", "side.txt")
			git("commit", "-qm", "side")
			git("switch", "-q", "main")
			git("merge", "-q", "--no-edit", "--no-ff", "side")
			git("branch", "-qD", "side")
			merge, _ := Run(dir, "rev-parse", "HEAD")
			return []string{merge, h[3]}
		}, ErrSquashMerge},
		{"uncommitted changes", func(t *testing.T, dir string, git func(...string), h []string) []string {
			write(t, dir, "numbered.txt", "changed\n")
			return []string{h[3], h[2]}
		}, ErrLocalChanges},
		{"detached", func(t *testing.T, dir string, git func(...string), h []string) []string {
			git("switch", "-q", "--detach", h[3])
			return []string{h[3], h[2]}
		}, ErrDetached},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir, git, h := squashRepo(t)
			picked := tc.setup(t, dir, git, h)
			before, _ := Run(dir, "rev-parse", "HEAD")
			_, err := Squash(dir, picked, "squashed")
			if !errors.Is(err, tc.want) {
				t.Fatalf("Squash = %v, want %v", err, tc.want)
			}
			if after, _ := Run(dir, "rev-parse", "HEAD"); after != before {
				t.Errorf("HEAD moved from %s to %s", before, after)
			}
		})
	}
}

func TestSquashGapNamesTheMissingCommit(t *testing.T) {
	dir, _, h := squashRepo(t)
	_, err := PlanSquash(dir, []string{h[3], h[1]})
	var gap SquashGapError
	if !errors.As(err, &gap) || gap.Missing != h[2] {
		t.Fatalf("PlanSquash = %v, want a gap at third %s", err, h[2])
	}
	_, err = PlanSquash(dir, []string{h[3], h[2]})
	if err != nil {
		t.Fatalf("PlanSquash of the top two: %v", err)
	}
	dir, git, h := squashRepo(t)
	git("update-ref", "refs/remotes/origin/main", h[2])
	_, err = PlanSquash(dir, []string{h[3], h[2]})
	var shared SquashSharedError
	if !errors.As(err, &shared) || len(shared.Refs) != 1 || shared.Refs[0] != "refs/remotes/origin/main" {
		t.Fatalf("PlanSquash = %v, want it held by origin/main", err)
	}
}

// A commit refused by a hook leaves the branch where it was, and says what
// the hook said.
func TestSquashRefusedByHook(t *testing.T) {
	dir, _, h := squashRepo(t)
	hook := filepath.Join(dir, ".git", "hooks", "commit-msg")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho 'no thanks' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	r, err := Squash(dir, []string{h[3], h[2]}, "squashed")
	if err == nil {
		t.Fatal("the hook's refusal was not reported")
	}
	if !strings.Contains(r.Output, "no thanks") {
		t.Errorf("Output = %q, want what the hook said", r.Output)
	}
	if head, _ := Run(dir, "rev-parse", "HEAD"); head != h[3] {
		t.Errorf("HEAD is %s, want it back on fourth %s", head, h[3])
	}
	if dirty, _ := LocalChanges(dir); dirty {
		t.Error("the refused squash left changes staged")
	}
}
