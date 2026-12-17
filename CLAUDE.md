# CLAUDE.md

Gitraffe is a terminal git history viewer in Go (Bubble Tea + lipgloss). `README.md` is the user
documentation; this file is the map of the code. Use the tables below to go straight to the file
that holds a thing instead of reading packages end to end.

## Commands

```
go build -o gitraffe.exe .
go test ./internal/git                         # ~40s: parsing, graph layout, staging
go test ./internal/tui -run TestFollowWindow   # one test; prefer this while iterating
go test ./...                                  # ~2 min, most of it in internal/tui
go vet ./... && gofmt -l .
```

The tests need `git` on the PATH: most build throwaway repositories in temp directories and run the
real loaders against them. Nothing touches the network or the user's config directory. Run the
package you changed with `-run` while iterating, and the full suite once before committing.

A release is a tag matching the `version` constant in `main.go`; `release.yml` refuses any other.
Don't change `version` unless asked. When asked to release:

1. Set `version` in `main.go` to the new number, add a `## X.Y.Z` section at the top of
   `RELEASE-NOTES.md`, and land that commit on `main` ("bump version to X.Y.Z"). `release.yml`
   also refuses a tag on a commit that isn't on `main`. The winget manifest links to that
   section, so a version without one is a link to nowhere.
2. Tag that commit on `main` as `vX.Y.Z` (a lightweight tag, like the earlier ones) and push only the
   tag: `git tag vX.Y.Z origin/main && git push origin vX.Y.Z`.
3. The tag push runs `release.yml`: check-tag, the full test suite, then the builds that become the
   GitHub release. Pull requests and pushes to `main` also run `ci.yml` (gofmt, `go vet` for
   Linux, Windows and macOS, the tests, govulncheck) and `codeql.yml`, so a red test should
   show up on its pull request first.
4. Its last job, `winget`, opens the pull request to `microsoft/winget-pkgs` that puts the version
   in winget as `sevenam.gitraffe`. It needs the repository secret `WINGET_TOKEN` (a classic token
   with `public_repo`) and does nothing without it. A failure there leaves the GitHub release as
   it is; Microsoft's review of the pull request takes a day or two.

## Working here economically

- `README.md` is about 35 KB. Don't read it whole: `grep -n '^#' README.md` lists its sections,
  then read only the one you need.
- Find a symbol with `grep -rn 'func Name' internal/` rather than opening files to look.
- Most files are under 400 lines; the largest are `internal/tui/commit_view.go` and
  `internal/tui/repo_switcher.go`.

## Layout

```
main.go              arguments, logging, wiring; the version constant
themes/              bundled *.yml themes, embedded by embed.go (adding a .yml is enough)
internal/
  git/               everything asked of git, and the parsing of what it prints
  theme/             colours: defaults, theme files, the list the picker offers
  config/            settings.yml (the Settings struct), the config directory, the log path and its size cap (logfile.go)
  selfupdate/        release check, version comparison, binary swap
  tui/               the model, Update, View, and every screen and overlay
  gittest/           throwaway repositories for tests
```

Dependencies point one way: `tui` uses all the others; `theme` uses `config` and `themes`; `git`,
`config` and `selfupdate` use nothing of ours (outside tests, which may use `gittest`).
**`internal/git` must not import Bubble Tea or lipgloss, and `internal/tui` must not run git
itself** — it calls `internal/git`. That boundary is the point of the split; keep it.

`main.go` stays in the repository root because `go install github.com/sevenam/gitraffe@latest`, the
release build and the release version check all depend on it being there.

### internal/git

| File | Holds |
| --- | --- |
| `run.go` | `Run`, the one way to run a git command; the no-prompt environment for remote calls |
| `repo.go` | opening a repository, branch and HEAD info, `Toplevel`, `Remotes` |
| `log.go` | `Commit`, `DisplayRow`, `IsCommitMarker`, `Filter`, `LoadGraph` (reads the history, then lays it out), `LoadCommits` (fallback) |
| `layout.go` | the graph drawing: one row per commit, each connection on the row of the commit it belongs to; `commitPaths` |
| `refs.go` | `ParseRefs`, merged-branch names, `ListRefs`, `CommitDepth` |
| `diff.go` | `ShowCommit`, `WorkingTree` (its files in path order, whichever side of the index they are on), `Status`, splitting a patch per file, `Patch` (uncut, for copying) |
| `sync.go` | ahead/behind counts, `Fetch` |
| `pull.go` | `Pull`: fetch, then fast-forward or nothing; a diverged branch reports how `git pull` would reconcile it (`Reconcile`) |
| `push.go` | `Push`, `PushNewBranch`, `PushTag`: one branch or one tag, moved forward or created, never forced; `ReadPushPlan` (what the branch tracks and where a new one would go) |
| `switch.go` | `Switch`, `SwitchTargets`: checking out a branch, refused while there are uncommitted changes |
| `branch.go` | `CreateBranch`: a new branch at a commit, switched to, tracking nothing, refused like `Switch` unless the commit is HEAD's; `BranchExists` |
| `stage.go` | `StageFile`, `UnstageFile`, `StageAll`, `StageLines` (a patch of picked lines for `git apply --cached`; see `buildPatch`), `CommitStaged`, `WorkingState` (a merge or rebase in progress, a detached HEAD) |
| `discard.go` | `DiscardFile`, `DiscardLines`, `DiscardAll`: unstaged changes thrown away, never staged ones |
| `cherry_pick.go` | `CherryPick`: one commit copied onto the branch checked out, refused unless `merge-tree` says it applies cleanly |
| `squash.go` | `PlanSquash`, `Squash`: picked commits made into one, refused unless they are an unbroken run down from HEAD on the branch checked out, with no merge, on no other ref (remote, branch or tag), from a clean index; a soft reset and an ordinary commit, reset back if the commit is refused |
| `merge.go` | `MergePlan` (up to date, fast-forward or merge commit, honouring `merge.ff`; conflicts and their files from `merge-tree`; git's own message), `Merge`: refused unless it goes through cleanly, or with `opts.AllowConflicts` left stopped in the conflicts the plan found (`ErrMergeStopped`), aborted if git stops for anything else; `opts.Squash` stages instead, and `SquashMessage` makes the commit's message from `SQUASH_MSG` |
| `conflicts.go` | a merge or cherry-pick that stopped: `Conflicts` (unmerged files, each kind, both sides' names), `ConflictMarkers`, `MarkResolved`, `TakeSide` (one side of a file whole) and `Unresolve` (its conflict back, from the index's resolve-undo record), `AbortMerge`, `ContinueMerge` (refused while anything is unmerged or holds markers), `MergeMessage`; `conflictFiles`, `WorkingTree`'s list then (what conflicted first, resolved files found by the index's resolve-undo record) |
| `conflict_blocks.go` | `ConflictBlocks` (a pure parse of a file's lines, marker size from the `conflict-marker-size` attribute, read as `git diff --check` reads markers), `ResolveBlock` (one block rewritten in the file, refused unless it is as shown; the last one marks the file resolved), `RestoreConflictText` (its undo), `RecreateConflicts` (`git checkout -m`) |
| `delete.go` | `DeleteBranch`, `DeleteTargets`: deleting a local or remote branch, refused when its commits are on no other branch |
| `stash.go` | `StashPaths`, `StashAll`, `ListStashes`, `PopStash` (refused unless `merge-tree` says it applies cleanly) |
| `remote_tags.go` | which tags the remotes hold |
| `files.go` | `ListFiles`: every tracked file, for the file-history picker |
| `fingerprint.go` | one string for "would a reload draw anything different", for auto-refresh |
| `remote.go` | `PullRequestNumber`, `PullRequestURL`: from commit subjects and remotes, for GitHub and Azure DevOps |
| `new_pull_request.go` | `NewPullRequestFor`, `NewPullRequestURL`: the branch on a commit a pull request could start from, and the page that starts it |
| `editor.go` | `Editor` (`git var GIT_EDITOR`), `SplitCommand`: the command `e` runs, split as a shell would |
| `line_numbers.go` | `LineNumbers`: each line of a diff given its number in the old file and the new, counted from the hunk headers |

### internal/tui

| Area | Files |
| --- | --- |
| Entry and state | `run.go` (`Run`, `Version`, `LogPath`), `model.go` (all state), `types.go` (aliases for the git types), `messages.go` |
| Event loop | `update.go` (`Init`, `Update`, message handling), `keys.go` (`handleKey`: who owns the keyboard, and every key binding), `mouse.go` |
| Loading | `load.go` (repository into model), `diff_load.go`, `reload.go`, `auto_refresh.go` (the refresh and fetch timers), `focus_watch.go` and `console_input_windows.go` (focus on Windows, where Bubble Tea drops it), `more_commits.go`, `fetch.go`, `pull.go` (`p`, and the merge box it opens on a diverged branch), `push.go` (`P`, its tag-or-branch question and the new-branch box), `checkout.go`, `branch_create.go` (`b` and its name box), `cherry_pick.go` (`C` and its question), `squash.go` (`a`/`A` picking commits on the graph, held by hash across reloads, and `z` with its message box), `merge.go` (`m`, its box, the message `e` edits there, the commit box a squash opens, and the conflict view a merge that conflicts opens), `branch_delete.go` (the `d` list and the delete), `remote_tags.go`, `working_tree.go` |
| Screen assembly | `view.go` (`View`), `layout.go` (`currentLayout`: how the width is shared), `boxes.go` (clipping, labels, overlays, `trimToHeight`), `scroll_marks.go`, `background.go` (`paintBackground`) |
| Main screen | `repo_info.go` (top box), `graph_panel.go` (commit list and `graphWindow`), `branch_label.go`, `details_panel.go` (`fitDetails`), `line_numbers.go` (the number column in front of a diff, here and in the commit view), `status_line.go` |
| Other screens and overlays | `commit_view.go`, `staging.go` (`a`, `A`, `v` and the diff box's cursor on uncommitted changes), `discard.go` (`d` and `D` there, `D` on the graph, and the question they ask), `stash.go` (the stash box `s`/`S` open there and on the graph, and the list `s` opens on the graph), `staging_diff.go` (the diff box's lines there: a file's staged and unstaged hunks together, each marked), `conflicts.go` (the conflict view: the same screen while a merge or cherry-pick is stopped; `o`/`t` take a side of a file, `a` marks it resolved, `u` puts it back, `A` aborts and `c` commits), `conflict_blocks.go` (`o`/`t`/`b`/`B` on one conflict block in the diff box, `n`/`N` between blocks, `u`'s memory of each choice and its question when there is none), `commit_prompt.go` (the `c` message box and the commit), `editor.go` (`e`: the selected file in the user's editor through `tea.Exec`, the Windows console reader paused meanwhile; `editor:` in settings.yml), `ref_picker.go`, `repo_switcher.go`, `theme_picker.go`, `search.go`, `filter.go` (the file-history filter and its `h` picker), `help.go`, `pull_request.go` (also opens the browser), `copy.go` (the `y` prompt and the clipboard) |
| Looks | `styles.go` (package-level styles built from the theme), `lane_colours.go`, `whitespace.go` (`w`: marks for the spaces and tabs of a diff, drawn by `styleDiffLine`) |
| Session | `preferences.go` (what is remembered between runs), `selfupdate_tui.go` (the in-app update prompt), `terminal.go` |

### Common changes touch more than one place

- **A key binding:** `keys.go`, the hand-written `helpSections` in `help.go`, and README's
  "Keyboard Shortcuts". A key missing from the help is a key nobody finds.
- **A setting:** the `Settings` struct in `internal/config/config.go` (with `omitempty`), the code
  that reads it, and the README section that documents it.
- **A theme:** a `.yml` in `themes/`; it is embedded and listed automatically.
- **The commit view's keys:** `updateCommitView` in `commit_view.go` (and `stagingKey` in
  `staging.go` for the uncommitted changes), `commitViewHelp` and `stagingViewHelp` in
  `help.go`, and README's "The commit view" and "Staging and committing".
- **A new git query:** a function in `internal/git` with a test there, called from `internal/tui`
  through an asynchronous message that carries `repoPath`.

### Tests

A test file sits beside what it tests, in the same package: `internal/git/layout_test.go`,
`internal/tui/layout_test.go`. Tests that read git output directly are in `internal/git`; tests that
go through the model are in `internal/tui`.

`gittest.Fixture` and `gittest.NewRepo` build repositories. The fixture's `git` commits as a
made-up author through its environment; a test that has gitraffe itself commit or merge calls
`gittest.Identify` first, since the release pipeline's machine has no `user.name` to fall back on.

In `internal/tui`, `testhelpers_test.go` holds what more than one test file uses — `testModel`, `keyPress`, `press` and
`res` drive the model — and its `TestMain` sets the default theme and a fixed `Version`, so no test
depends on the machine it runs on. Read that file before writing a `tui` test rather than inventing
new helpers.

## Things that are easy to break

- **One answer per question, shared by drawing and input.** `graphWindow` says which rows are on
  screen and `currentLayout` says how the width is divided; the renderer and the mouse both ask
  them. A second calculation that differs by one row selects the commit above the one clicked.
- **`Update` records the scroll window after every message.** The selection moves from a dozen
  places; the wrapper in `update.go` is what stops the window drifting after any of them.
- **Late answers are dropped.** Every asynchronous message carries the `repoPath` it was started
  for and is ignored if the repository has since been switched.
- **A reload nobody asked for must go unnoticed.** Auto-refresh compares fingerprints and
  reloads only on a difference, skips while anything is open over the graph, says nothing, and
  never asks the remotes for tags. Each timer is one self-renewing tick for the whole session;
  a handler that returns without asking for the next tick stops it for good.
- **Lipgloss `Height` pads but never clips.** Content is cut to size by hand (`trimToHeight`,
  `fitDetails`), and `View` must return exactly `windowHeight` lines.
- **Every styled piece ends in a reset.** That is why the selected row sets its background on each
  piece and why `paintBackground` re-applies the theme background after every reset.
- **Gitraffe draws the graph itself; it does not show `git log --graph`.** A lane stays open, in
  one column, from a commit down to the row of its parent, and every connection is drawn on the row
  of the commit it belongs to. Closing a lane early to save a column is what makes a branch look
  like it starts out of the side of a line; see `internal/git/layout.go`.
- **A line's colour is a branch path, not a column.** Columns are reused; `commitPaths` says which
  branch a commit is on, and a line takes the path of the commit at its upper end.
- **Refs are read with `--decorate=full`.** Short names cannot tell a local branch from a remote one.
- **Lines are staged by index into the diff on screen.** `git.StageLines` reads the
  file's diff again, refuses if it is not the one the lines were picked from, and builds its
  patch from that same output; so the listing (`sectionArgs`) and the patch must stay one
  command, pinned against user config. A file with staged and unstaged changes is two
  entries, found again after each reload by path and side (`fileKey`), never by index.
  The list is in path order, so staging a file changes its mark and not its row, and
  the selection stays on it. The diff box draws both entries' hunks together
  (`stagingDiff`), so its cursor is a row of that, not of either diff: each row knows
  the entry and the line it came from, and the renderer, the keys and the mouse all
  ask `stagingDiff` rather than counting an entry's `Body`.
- **A commit has more than one marker.** `●` for a commit and `◆` for a merge, each with a
  ringed form when selected. Code looking for "the commit on this row" asks
  `git.IsCommitMarker`, not for a particular character.
- **The theme and the styles are package-level state.** `theme.Current` holds the colours and
  `internal/tui/styles.go` the styles built from them; anything changing the theme goes through
  `setTheme` so the styles are rebuilt.
- **`settings.yml` is read, changed and written per field** (`config.Load`, change one field,
  `config.Save`), so one setting never drops another.
- **Gitraffe only does to a repository what cannot lose work or need resolving.** That is a
  fetch, a fast-forward of the current branch, a switch of branch with a clean working tree
  (`git switch`, never `git checkout`, and refused while tracked files have changes), a
  new branch at the selected commit (where HEAD already is that touches no file, so
  nothing is refused over uncommitted changes; anywhere else it is a switch too, and
  refused as one), the
  deletion of a branch whose commits stay on another branch or tag, staging and
  committing, a stash, a pop of a stash that `merge-tree` finds applies cleanly, a cherry-pick of
  one commit onto the branch checked out that `merge-tree` finds applies cleanly (asked
  about first, refused with uncommitted changes), a merge into the branch checked out
  (said first in the `m` box, or the same box `p` opens on the upstream when the branch has
  diverged and `git pull` would merge, refused with uncommitted changes) or a squash of one that
  `merge-tree` finds goes through cleanly, which only stages its changes, a squash of
  picked commits into one (`z`) that are an unbroken run down from HEAD on the branch
  checked out, hold no merge and are on no other ref, so nothing pushed and nothing
  another branch or tag holds is rewritten, made from a clean index by a soft reset
  and a commit only on `Enter` in its message box, and reset back if the commit is
  refused, and a push that moves a remote branch forward or creates a branch or a tag;
  a rebase or a forced push is not. A merge may stop in conflicts only when the `m`
  box has said it would, naming the files, and `Enter` there asked for it; only from a
  clean working tree, so it is always abortable back to exactly what was there
  (`A` in the conflict view it opens); and never as a squash, which would stop with
  no merge to abort. Anything else that stops a merge is aborted at once. Staging only copies changes
  into the index and back, never touching a file; a commit holds only what was staged (`c` with nothing staged stages everything
  first, and says so), is made only by `Enter` in the message box (`c`, or the one a squash opens), runs the repository's hooks and never skips one, and is
  refused on a detached HEAD or during a merge or rebase. The one exception is
  discarding (`d`/`D`, issue #201): it asks on every use, takes only `Enter` or `y` as yes, and
  reaches only unstaged changes and untracked files, never the index, so staging is
  how a change is kept out of its reach. A merge or cherry-pick stopped in conflicts
  (started in a terminal) is resolved and ended from the conflict view. `o`/`t` take
  one side of a file whole, on a key press only, and `u` brings the conflict back
  until the commit; `u` refuses a file that is not one side as taken (resolved by
  hand, or changed since), since it would write over that. In the diff box `o`/`t`/`b`/`B`
  rewrite one conflict block of the file, refused unless it is still as shown, and `u`
  puts back the text the choice replaced only while the file is what it made it;
  without that, `u` writes every conflict back in (`git checkout -m`) only after
  asking, taking only `Enter` or `y`. It is committed with `c` once
  nothing is unresolved, or aborted with `A`, which also asks first and takes only
  `Enter` or `y`, since it throws away the resolving done so far. A push names the one branch or
  tag it sends, so no push setting can widen it, runs the `pre-push` hook, and is refused
  by git, changing nothing, when the remote has commits the branch lacks or a tag of that
  name elsewhere; a new name on the remote is asked about first. Deleting takes a row
  picked from a list; moving the branch and pushing always take a key press — only
  fetching may run on a timer, and only when asked for in `settings.yml`.

## Style

Comments explain why a decision was made, especially where the obvious alternative is wrong; skip
ones that restate the code. British spelling (`colour`, `maximised`, `centre`). Gitraffe opens any
repository, so design and test against arbitrary histories rather than this repository's own.
