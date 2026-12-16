# Release notes

What changed in each release of gitraffe, newest first. The keys named here are the ones
that release used; several moved later, so see the README for the current ones.

## 0.61.0

2026-12-17

- Pick commits on the graph with `a` (`A` picks a run), and squash them into one with `z`, for unpushed commits at the top of your branch
- The commit checked out is marked with `❯`, and the branch checked out is drawn as a pill in its own colour
- The editor `e` opens defaults to nvim when none is set
- The commit view lists every untracked file

## 0.60.0

2026-12-11

- Merge with `m`: a box says first whether it fast-forwards, makes a merge commit or squashes, and only a merge that goes through cleanly is made — or, when asked, one that stops in conflicts
- A squash merge stages the branch's changes and opens the commit box with a message made from its commits
- A conflict view for a merge or cherry-pick that stopped: take ours or theirs for a file, pick ours, theirs or both for each conflict block, mark files resolved, undo, abort with `A` and commit with `c`
- Pull offers a merge when the branch has diverged from its upstream
- Cherry-pick the selected commit onto your branch with `C`, after asking, only when it applies cleanly
- Stash uncommitted changes with `S`, naming the stash and unticking files; `s` lists the stashes and pops one only if it applies cleanly; stashes are labelled `stash/<name>` in a colour of their own
- `e` opens the selected file in your editor
- Fetch, pull and push from the commit view too
- `r` reloads at once and fetches in the background; a fetch gets every branch of every remote, whatever the remote's config
- More history is read on reaching the end of it, and the whole of it is counted for the position on the bottom line
- Stage with `a` and `A` instead of `s` and `S`, without waiting on git calls in a row
- The uncommitted changes say where a commit would land
- `#` in the commit view numbers a diff in two columns, old and new
- A merge's files are listed in the commit view
- Discarding takes `Enter` as well as `y`
- Checkpoints are drawn in a colour of their own
- Each screen is named in the border of its top box, and the bottom line says what gitraffe can do
- Releases are submitted to winget, and a winget install is left for winget to update

## 0.50.0

2026-10-10

- Discard unstaged changes: `d` for a file, hunk or line, `D` for all of them, always asked about first
- A wider branch name field in the push box
- Refresh when the window gets focus on Windows too

## 0.49.9

2026-10-07

- The shortcut view keeps one width while it scrolls

## 0.49.8

2026-10-07

- Show whitespace in the two diff views, with `w` to turn it off

## 0.49.7

2026-10-07

- `c` with nothing staged stages everything first

## 0.49.6

2026-10-07

- A file's history shows only that file's diff

## 0.49.5

2026-10-07

- The shortcut view scrolls in a window too short for it

## 0.49.4

2026-10-07

- Staged hunks and lines are marked in the diff
- Stage by hunk, line or file

## 0.49.3

2026-10-07

- Files stay where they are in the list when staged, and the selection stays on them

## 0.49.2

2026-10-07

- `o` opens the page that starts a new pull request when the branch has none yet

## 0.49.1

2026-10-07

- Checking out asks which branch in a list over the graph
- A tidier header

## 0.49.0

2026-10-07

- Create a branch at the selected commit with `b`
- The branch finder moves from `b` to `B`

## 0.48.1

2026-10-07

- Show the file's position in the commit view

## 0.48.0

2026-10-06

- Push with `P`

## 0.47.5

2026-10-06

- Labels of different kinds are separated by a gap instead of a comma

## 0.47.4

2026-10-06

- Diff lines with tabs are cut at the box edge instead of wrapping

## 0.47.3

2026-10-06

- Line numbers in the diff

## 0.47.2

2026-10-06

- Checkout moves from `C` to `c` in the graph
- Aligned spacing when showing remote branches

## 0.47.1

2026-10-04

- The commit message box counts down to 50 and 72 characters

## 0.47.0

2026-10-04

- Stage and commit from the uncommitted-changes view

## 0.46.3

2026-10-03

- Open a commit's pull request with `o` instead of `P`

## 0.46.2

2026-10-03

- Open another repository with `O` instead of `o`

## 0.46.1

2026-10-03

- `P` opens the pull request that merged a commit, not the issue its message names

## 0.46.0

2026-10-03

- The delete list's rows lead with what is deleted

## 0.45.0

2026-10-03

- Delete a commit's branch with `d`

## 0.44.0

2026-10-03

- The checked out commit is marked with `>`
- `C` checks out without asking first

## 0.43.0

2026-10-03

- Check out a commit's branch with `C`
- The lane colour toggle moves from `C` to `L`

## 0.42.0

2026-10-03

- File history with `h` on the graph too, with a list of files to pick from
- The lane colour toggle moves from `c` to `C`

## 0.41.0

2026-10-03

- Filter the graph to one file's history

## 0.40.0

2026-10-03

- Copy a commit's hash, subject or diff with `y`

## 0.39.0

2026-10-02

- Merge commits get their own marker in the graph
- An improved graph layout

## 0.38.0

2026-10-02

- Open pull requests on Azure DevOps

## 0.37.0

2026-10-02

- Pull: fetch, then fast-forward

## 0.36.0

2026-10-02

- Auto-refresh

## 0.35.0

2026-10-02

- Refresh without flicker
- The code is restructured into packages

## 0.34.0

2026-10-01

- Show the content of untracked files

## 0.33.0

2026-09-21

- `Home` and `End` stay on the screen; `Ctrl+Home` and `Ctrl+End` go to the ends of the history
- A release is refused when its tag doesn't match `main`

## 0.32.0

2026-09-21

- A scroll indicator

## 0.31.0

2026-09-21

- The position in the history is shown on the bottom line

## 0.30.2

2026-09-21

- `Esc` no longer quits

## 0.30.1

2026-09-21

- The colour hint is removed

## 0.30.0

2026-09-20

- Jump to a branch

## 0.29.0

2026-09-20

- Open a commit's pull request in the browser

## 0.28.0

2026-09-20

- A file view for a commit

## 0.27.0

2026-09-20

- Click a commit to select it

## 0.26.0

2026-09-20

- Fullscreen is the default

## 0.25.0

2026-09-19

- Commit messages are shown in the graph in the fullscreen view

## 0.24.0

2026-09-20

- Search

## 0.23.0

2026-09-19

- Load more of a long history

## 0.22.0

2026-09-19

- A key to fetch

## 0.21.0

2026-09-19

- Uncommitted changes as a row in the graph

## 0.20.0

2026-09-19

- Mouse scrolling

## 0.19.0

2026-09-19

- A fullscreen panel

## 0.18.0

2026-09-19

- Preferences are remembered between runs

## 0.17.0

2026-09-19

- A key to reload

## 0.16.2

2026-09-19

- The repository picker moves from `r` to `o`

## 0.16.1

2026-09-19

- A minor colour fix
- A screenshot in the README

## 0.16.0

2026-09-19

- Switch repository

## 0.15.0

2026-09-19

- A theme picker

## 0.14.0

2026-09-19

- A help menu

## 0.13.0

2026-09-17

- Colours in the graph

## 0.12.0

2026-09-17

- Version and help commands

## 0.11.0

2026-09-16

- A theme command

## 0.10.1

2026-09-16

- Ahead and behind counts for the current branch
- `Page Up` and `Page Down`

## 0.10.0

2026-09-16

- The same build as 0.9.0

## 0.9.0

2026-09-16

- The selection is easier to see
- Updated release pipeline tasks

## 0.8.1

2026-09-16

- A fix to the version check

## 0.8.0

2026-09-16

- Each commit's date in the graph view

## 0.7.0

2026-09-16

- Each commit's author in the graph view

## 0.6.0

2026-09-16

- Improved branch colouring
- An improved view of tags

## 0.5.0

2026-09-16

- Merged branches are shown

## 0.4.1

2026-09-16

- A version number correction

## 0.4.0

2026-09-16

- Update from inside the TUI

## 0.3.2

2026-03-25

- `main.go` is slimmed down by refactoring

## 0.3.1

2026-02-24

- Branch names are shown in full

## 0.3.0

2026-02-23

- The log file moves to a new location

## 0.2.5

2026-02-23

- Branches and tags are shown in the graph
- Fixes to the graph box's size and to labels with Unicode characters

## 0.2.4

2026-02-22

- A version number correction

## 0.2.3

2026-02-22

- A version number correction

## 0.2.2

2026-02-22

- A fix to the update command

## 0.2.1

2026-02-22

- A first fix to the update command

## 0.2.0

2026-02-22

- An update command

## 0.1.0

2026-02-22

- The first release: a text-based git graph with a details panel and a top box of repository information
- Theme support
- `Tab` and `Shift+Tab` cycle between the boxes
- Titles on the boxes, the version number in the top bar, and a terminal title
- The release pipeline
