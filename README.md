# 🦒 Gitraffe

A text-based git command line tool built with Golang, Bubble Tea, go-git, and Lip Gloss.

<img width="951" height="738" alt="image" src="https://github.com/user-attachments/assets/ec1c1a22-0047-46ea-a4d5-bc95e5a2b893" />

## Features

- 📊 Visual git commit graph in your terminal (branches **and tags** are shown; the graph expands to use available space and long branch names are truncated as needed)
- 🌈 A colour per branch in the graph, held across the columns git shifts it through (press `L` to toggle; see [Graph lane colours](#graph-lane-colours))
- 🧭 Every branch line runs to the commit it started from and the commit it was merged into, and merges are drawn as a diamond (see [Reading the graph](#reading-the-graph))
- 🌿 Names merged-and-deleted branches at their tip commit, recovered from merge commit messages (see [Merged branches](#merged-branches))
- 👤 Each commit's date and author in columns beside the hash (on a narrow terminal the author goes first, then the date, before branch labels are cut)
- 🔀 Ahead/behind for the current branch next to its name, e.g. `main ↑3 ↓1` (see [Ahead and behind](#ahead-and-behind))
- 📝 Uncommitted changes as a row above the newest commit, with their diff (see [Uncommitted changes](#uncommitted-changes))
- 🔍 A commit view on `Space`: what the commit is, every file it touched, and one file's diff at a time (see [The commit view](#the-commit-view))
- ✍️ Stage files, hunks or single lines from the commit view and commit them with `c`, without leaving gitraffe (see [Staging and committing](#staging-and-committing))
- 🧹 Discard unstaged files, hunks or lines there with `d`, or every unstaged change with `D`, always asked about first (see [Discarding changes](#discarding-changes))
- 📦 Stash the files you tick, under a name of your own, with `s` or `S`, and pop a stash back with `s` on the graph — only when it applies without conflicts (see [Stashing](#stashing))
- ⬇️ `p` pulls: fetch, then fast-forward your branch, or offer a merge when it has diverged (see [Pulling](#pulling))
- ⬆️ `P` pushes your branch — never by force — and asks before creating a branch or a tag on the remote (see [Pushing](#pushing))
- 🔀 `c` checks out the selected commit's branch, and refuses while you have uncommitted changes (see [Checking out](#checking-out))
- 🌱 `b` starts a new branch at the selected commit and switches to it (see [Creating a branch](#creating-a-branch))
- 🍒 `C` cherry-picks the selected commit onto your branch, after asking — only when it applies without conflicts (see [Cherry-picking](#cherry-picking))
- 🤝 `m` merges the selected commit's branch into yours, saying first whether it fast-forwards, makes a merge commit or squashes — only when it goes through without conflicts (see [Merging](#merging))
- 🗜️ `a` picks commits and `z` squashes them into one — only unpushed commits at the top of your branch (see [Picking and squashing commits](#picking-and-squashing-commits))
- 🧩 A merge or cherry-pick stopped in conflicts shows what is left to resolve, each side of a conflict in its own colour; `o` or `t` takes one side of a file, and the merge is committed with `c` or aborted with `A` (see [Conflicts](#conflicts))
- 🗑️ `d` deletes the selected commit's branch — local, remote or both — and refuses when its commits are on no other branch (see [Deleting branches](#deleting-branches))
- 🌐 `o` opens the commit's pull request in your browser, on GitHub or Azure DevOps, read from the merge subject and the remote — or the page that starts one, for a branch that has none yet (see [Opening a pull request](#opening-a-pull-request))
- 📋 `y` copies the commit's hash, subject or whole diff (see [Copying](#copying))
- 🔖 `B` jumps to any branch or tag, typing to narrow the list (see [Jumping to a branch or tag](#jumping-to-a-branch-or-tag))
- 🔄 Keeps itself up to date: changes on your machine appear without a keypress, and it can fetch on a timer too (see [Auto-refresh](#auto-refresh))
- 🎨 Beautiful styling with Lip Gloss
- ⌨️  Keyboard navigation (arrow keys, vim-style)
- 🖱️  Mouse support: click a commit to select it, wheel to scroll (see [Mouse](#mouse))
- 📱 Cross-platform (Linux, macOS, Windows)
- 🚀 Fast and lightweight

## Installation

### From Source

```bash
go install github.com/sevenam/gitraffe@latest
```

Or clone and build:

```bash
git clone https://github.com/sevenam/gitraffe.git
cd gitraffe
go build -o gitraffe.exe .
```

## Usage

Every invocation has the same shape — flags, then an optional repository path:

```
gitraffe [flags] [repository path]
```

With no path, gitraffe opens the repository in the current directory.

### Commands

| Command | What it does |
| --- | --- |
| `gitraffe` | Open the repository in the current directory |
| `gitraffe /path/to/repo` | Open the repository at that path |
| `gitraffe --theme <file>` | Open with a colour theme for this run only (see [Themes](#themes)) |
| `gitraffe --update` | Install the latest release and exit, without opening the TUI (see [Updating](#updating)) |
| `gitraffe --version` | Print the version and exit |
| `gitraffe --help` | Print usage and exit |

Flags take one or two dashes, so `-theme` and `--theme` are the same, as are `-update`
and `--update`, and `-h` and `--help`. They may appear before or after the repository
path — `gitraffe . --theme x.yml` and `gitraffe --theme x.yml .` both work.

The two commands that do something and exit also answer to a bare word, so `gitraffe
update` and `gitraffe version` mean the same as `--update` and `--version`. Note that a
bare word shadows a repository in a directory of that name; open those with a path, as
in `gitraffe ./update`.

### Keyboard Shortcuts

- `?` - Show every keyboard shortcut (`?`, `Esc` or `q` closes it). In a window too short for the list it scrolls: `↑/↓` or `j/k` a line, `PgUp/PgDn` or `Ctrl+U/Ctrl+D` a page, `g`/`G` to either end, and the mouse wheel
- `↑/↓` or `k/j` - Scroll up/down
- `PgUp/PgDn` or `Ctrl+U/Ctrl+D` - Move ten rows, as vim's half-page keys do
- `Home/End` - Go to the top/bottom of what is on screen; in a box of text, its start/end
- `Ctrl+Home/Ctrl+End` or `g/G` - Go to the first/last commit, or the first/last file in the commit view
- Mouse wheel - Scroll the panel the pointer is over (see [Mouse](#mouse))
- Click - Select the commit under the pointer (see [Mouse](#mouse))
- `Enter` - Show one panel or both (see [One panel at a time](#one-panel-at-a-time))
- `Space` - Open the commit view, `Esc` to come back (see [The commit view](#the-commit-view))
- `p` - Pull: fetch, then fast-forward this branch, or offer a merge when it has diverged (see [Pulling](#pulling)); in the commit view too
- `P` - Push this branch, or the selected commit's unpushed tag (see [Pushing](#pushing)); in the commit view too
- `c` - Check out this commit's branch (see [Checking out](#checking-out))
- `b` - New branch at this commit, switched to (see [Creating a branch](#creating-a-branch))
- `C` - Cherry-pick this commit onto the branch checked out, after asking (see [Cherry-picking](#cherry-picking))
- `m` - Merge or squash this commit's branch into the branch checked out, after saying how (see [Merging](#merging))
- `a` - Pick this commit, or put it back; `A` picks every commit from the one picked last to this one; `Esc` lets go of them all (see [Picking and squashing commits](#picking-and-squashing-commits))
- `z` - Squash the picked commits, at the top of your branch and not yet pushed, into one (see [Picking and squashing commits](#picking-and-squashing-commits))
- `d` - Delete this commit's branch: local, remote or both (see [Deleting branches](#deleting-branches))
- `D` - Discard every unstaged change and untracked file, after asking; staged changes are kept (see [Discarding changes](#discarding-changes))
- `S` - Stash uncommitted changes: every file, or the ones left ticked, under a name (see [Stashing](#stashing))
- `s` - List the stashes, on the selected one when its row is selected; `Enter` pops one back if it applies cleanly (see [Stashing](#stashing))
- `o` - Open this commit's pull request in a browser, or start one from its branch (see [Opening a pull request](#opening-a-pull-request))
- `y` - Copy this commit's hash (`y` again), subject (`s`) or diff (`d`) (see [Copying](#copying))
- `r` or `F5` - Reload the repository, and fetch in the background (see [Reloading](#reloading))
- `f` - Fetch from the remote, then reload (see [Fetching](#fetching)); in the commit view too
- `/` - Search commits, then `n` / `N` for next and previous (see [Searching](#searching))
- `h` - Show only the commits that changed a file or directory, picked from a list; `Esc` for all of them again (see [A file's history](#a-files-history))
- `B` - Jump to a branch or tag (see [Jumping to a branch or tag](#jumping-to-a-branch-or-tag))
- `O` - Open another repository (see [Switching repository](#switching-repository))
- `t` - Pick a colour theme (see [Picking a theme](#picking-a-theme))
- `L` - Toggle lane colours in the graph (see [Graph lane colours](#graph-lane-colours))
- `w` - Show or hide whitespace in diffs (see [Whitespace in diffs](#whitespace-in-diffs))
- `U` - Update to the latest release (shown in the help line when one is available)
- `q` or `Ctrl+C` - Quit

The right end of the bottom line shows where you are in the history, as in
`1,234/5,000 · 24%` — counted from the newest commit, with uncommitted changes as 0.
While the history is cut short (see [Long histories](#long-histories)) the whole of
it is counted in the background, and the position is out of that count, as in
`1,234/48,210 · 2%`. Until the count arrives it reads `1,234/5,000+`, without a
percentage, since the bottom of what has been read isn't the bottom of the history.

A box with more to read than fits in it says so in its border: `⇣` in the middle of the
bottom edge when there is more below, `⇡` along the top when you have scrolled past the
start. A box whose content fits has neither, so a plain border means you have seen it all.

### Mouse

The wheel scrolls whichever panel the pointer is over: the graph moves the selected
commit, the details panel scrolls the diff. Pointing at a panel is how a mouse says
which one you mean, so it neither needs focus nor takes it — the keyboard keeps
driving whatever it was driving.

One notch moves three lines. Maximised there is only one panel, so the wheel always
belongs to it.

In the commit view the wheel scrolls whichever box the pointer is over, and clicking
a file selects it there too.

Clicking a commit selects it, the same as walking to it with the arrow keys: the
details panel follows and the diff is read afresh. Like the wheel it leaves focus
alone — a click names a commit, not a panel. Clicking where there is no commit does
nothing: the blank rows under a short history, a line of graph between two commits,
the note saying the history was cut short, and the details panel itself all leave the
selection where it is.

### One panel at a time

Gitraffe starts fullscreen: the focused panel has the whole window, which on a fresh
run is the graph. Press `Enter` to bring the other panel back beside it, and `Enter`
again to go back to one. `1`, `2` and `tab` still choose which panel that is, so you
can swap between a full-window graph and a full-window diff without leaving
fullscreen.

The graph uses the extra room rather than just stretching: branch labels that were
truncated fit, the date and author columns come back on a terminal too narrow to show
them beside the details panel, and each commit's message is added at the end of its
row, since the details panel is no longer there to show it. Whatever is left over
after the other columns goes to the message, and it is cut with an `…` when the row
runs out; a window too narrow for a readable message leaves it out entirely.

Whether you left gitraffe maximised is remembered, so a split view stays split the
next time too (see [Remembered preferences](#remembered-preferences)).

### The commit view

Press `Space` to step into one commit. The graph goes away and the window is given over
to three boxes: what the commit is, every file it touched, and the diff of whichever
file is chosen. `Esc` or `q` comes back to the graph, exactly as it was.

```
╭Commit-view───────────────────────────────────────────────────────────╮
│ Commit: 4a938a6  fix the sign flip on refunds                        │
╰──────────────────────────────────────────────────────────────────────╯
╭[1]-commit───────────╮╭[3]-diff─────────────────────────────────────╮
│ SHA:     4a938a6... ││ parser.go                                   │
│ Author:  sevenam    ││                                             │
│ ─── Message ─────── ││    @@ -18,6 +18,9 @@                        │
│ fix the sign flip   ││ 21 +  if amount < 0 {                       │
╰─────────────────────╯│ 24 -  amount = -amount                      │
╭[2]-files-(3)────────╮│                                             │
│ > parser.go   +2 -2 ││                                             │
│   …/helper.go +1 -0 ││                                             │
│   README.md   +2 -0 ││                                             │
╰─────────────────────╯╰─────────────────────────────────────────────╯
?: help • space: back • o: PR • w: whitespace                1/3 · 33%
```

`1`, `2` and `3` choose a box and `tab` cycles them; `↑/↓` or `j/k` then move in the
one that has focus — down the file list, or through the details and the diff. Moving
to another file puts its diff at the top, since a line count from the file before it
would mean nothing. Clicking a file selects it, and the wheel scrolls whichever box
the pointer is over.

The right end of the bottom line says which file of the list is chosen, as in
`3/12 · 25%` — the same corner that says where you are in the history on the graph
screen, so a list longer than its box still shows how far down it you are.

The file list is git's own account of the commit rather than a second reading of it:
both the list and the diffs are split out of the same `git show`, so a file cannot be
listed with a diff that belongs to somewhere else. A rename is named at both ends
(`old.go → new.go`), a binary file says `binary` where its counts would be, and a
path too long for the column is cut from the front, keeping the file's own name.

Each line of a diff carries its line number, so a change can be found in the file:
the line's number in the file as the commit left it, or for a removed line the number
it had before. The details panel beside the graph numbers its diff the same way. The
`@@` header stays, for the name of the function git found above the change.

Press `#` here for two columns instead: the number each line had before the commit,
then the number it has after. A removed line has only the first and an added line
only the second, so the two sides can be followed separately:

```
        @@ -98,3 +98,3 @@ func f() {
 98  98  keep
 99     -old
     99 +new
100 100  last
```

`#` again goes back to one. The second column costs every line its width, which is
why one is the default, and why the details panel beside the graph always has one.
The choice is remembered (see [Remembered preferences](#remembered-preferences)).

It works on uncommitted changes too: the working-tree row opens like any other
commit, and untracked files are listed — marked `untracked`, since git has never seen
them and so has nothing to compare them with. Selecting one shows the whole file as
added lines, `+` and green, the way new lines in a tracked file look; a binary file
is only named. There the view does more than show: see
[Staging and committing](#staging-and-committing).

Pressing `?` here lists this screen's keys rather than the graph's, and `o` opens the
commit's pull request (see [Opening a pull request](#opening-a-pull-request)).

`f`, `p` and `P` [fetch](#fetching), [pull](#pulling) and [push](#pushing) from here
exactly as they do on the graph, so a branch can be pulled before reading what
changed, or pushed straight after committing, without stepping back out. The bottom
line says while one is running and what came of it, the boxes they open (a new
remote branch's name, the merge a diverged pull offers) open over this screen, and
the reload each one ends in keeps the view where it was. `P` offers the unpushed tags
of the commit open here, as it does those of the commit selected on the graph.

Why a screen of its own, rather than more boxes beside the graph? The graph is what
gitraffe is for, and splitting the details panel three ways would have taken room
from it on every screen to answer a question you ask on some of them. Here the commit
has the window, and `Esc` gives the graph back untouched.

### Whitespace in diffs

A diff is sometimes about nothing you can see: a tab that became spaces, a space left
at the end of a line. So both places that draw a diff — the details panel and the
commit view — spell whitespace out, `·` for a space and `→` for a tab, in the quiet
colour of the hints so the text still reads as text:

```
   @@ -1,3 +1,3 @@
 1  func·f()·{
 2 -→   return·one
 2 +····return·one·
 3  }
```

Press `w` on either screen to turn the marks off, and again to bring them back; the
bottom line says which. The choice is remembered (see
[Remembered preferences](#remembered-preferences)).

The marks are only drawn. A copied diff is the diff as git wrote it, lines are
staged as they are in the file, and a mark is exactly as wide as what it stands for,
so nothing moves when they are switched. The blank column git puts in front of an
unchanged line is not part of the file and is left blank.

### Staging and committing

Open the uncommitted changes (`Space` on the row at the top of the graph) and the commit
view becomes the place to put a commit together: choose what goes in, type a message,
commit. Nothing else in gitraffe writes a commit, and this only does on `c` then `Enter`.

```
╭[1]-commit─────────────────╮╭[3]-diff────────────────────────────────╮
│ Repo:    billing          ││ parser.go  not staged                  │
│ Branch:  main ↑2          ││                                        │
│ 2 changed, 1 untracked    ││ @@ -18,6 +18,9 @@                      │
╰───────────────────────────╯│  func parse() {                        │
╭[2]-files-(1-of-3-staged)──╮│ -  amount = -amount                    │
│   ● README.md       +2 -0 ││ +  if amount < 0 {                     │
│ > ○ parser.go       +2 -2 ││                                        │
│   ○ notes.txt   untracked ││                                        │
╰───────────────────────────╯╰────────────────────────────────────────╯
?: help • space: back • a: stage • d: discard • c: commit • e: edit • w: whitespace
```

The box at the top left says where the commit would land: the repository, and the
branch with how far it is ahead of or behind its upstream. Where `c` would be refused
it says why in place of a branch: `detached at 4a938a6` on no branch, or
`main (merging)` while a merge, rebase, cherry-pick or revert is under way.

Each row of the file list says which side it is on: `●` is staged — what the next
commit will hold — and `○` is not. The files are listed by path whichever side they
are on, so staging one changes its mark and leaves it where it is. A file with some
changes staged and some not is listed twice, the staged half first, and `a` on a row
moves that half. Staging file after file is `a`, `j`, `a`, … as fast as you type: a
press of `a` while git is still busy with the last one is done after it, and the
selection stays on the row you moved to.

The diff box shows the file whole beside either row, with the same marks in front
of every hunk and every line it changes:

```
parser.go  partly staged

●    @@ -18,5 +18,5 @@ func parse(
  18  	for _, tok := range toks {
● 19 -		amount = -amount
● 19 +		amount = abs(amount)
  20  	}
○    @@ -40,3 +40,4 @@ func report(
  40  	total := sum(rows)
○ 41 +	log.Println(total)
  42  	return total
```

So staging a hunk does not make it disappear: its mark turns from `○` to `●` and it
stays under the cursor, in its place in the file, and what is left to stage is still
in view around it.

| Where | Key | Does |
| --- | --- | --- |
| files | `a` | stage the selected file, or unstage it if it is staged |
| diff | `a` on a hunk's `@@` line | stage or unstage that whole hunk |
| diff | `a` on a line below it | stage or unstage just that line |
| diff | `v`, move, `a` | pick lines, then stage or unstage just those; `Esc` lets go of them |
| files | `A` | stage everything; when everything is staged already, unstage it all |
| diff | `A` | stage all of the file shown; when all of it is staged already, unstage it |
| any | `c` | commit what is staged |
| files, diff | `d`, `D` | discard instead of stage (see [Discarding changes](#discarding-changes)) |
| files, diff | `s`, `S` | stash the selected file, or everything; untick or tick more in the box (see [Stashing](#stashing)) |
| files, diff | `e` | open the selected file in your editor; the view reads it again when the editor closes (see [Editing a file](#editing-a-file)) |

Here the diff box has a cursor, which `↑/↓`, `j/k`, the wheel and a click all move; the
box follows it. Where the cursor is says how much `a` takes: on a hunk's `@@` line,
the whole hunk down to the next `@@`; on a `+` or `-` line below it, that line alone.
On a line that changes nothing it says there is nothing there to stage. For several
lines at once, press `v` on a line and move: the lines from there to the cursor are
picked, and `a` stages the changed ones among them. A new file git has not seen
before has no `@@` line, so `a` anywhere in it takes the file.

`a` goes whichever way the mark under the cursor says: on a `○` hunk or line it
stages, on a `●` one it unstages, and the bottom line says which. Lines picked with
`v` across a staged hunk and one that is not keep to the side they were started on,
and the band is only drawn on those.

Where the cursor is afterwards depends on what was moved:

- **A file or a whole hunk** stays under the cursor, with its new mark. Nothing
  jumps: `a` again takes it back, and moving on to the next is yours to do.
- **A line** leaves the cursor in the hunk it was staged from, on the line below
  it. So `a` pressed again takes the next line, and a hunk can be staged a line at
  a time without moving; step over a line with `↓` to leave it out.

Lines staged out of the middle of a hunk are drawn as a hunk of their own, a few
rows from where they were, because that is what they are to git: the box shows the
two diffs git keeps — the index against the last commit, your files against the
index — interleaved in file order, and the unchanged lines around a change appear
with each. To take such a line back, move to it there and press `a`. When the last of a file's changes is
staged, the selection in the file list goes to its staged row rather than to another
file, and the diff stays as it was.

`c` opens a box for the message, with a subject line and a body:

```
Commit  2 staged files to main

Subject  29
Stop negating refunds

Body  45
The sign was flipped twice.

enter: commit • tab: body • esc: cancel
```

`Enter` in the subject commits. `Tab` moves to the body, where `Enter` is a new line;
`Tab` again goes back to the subject to commit. `Esc` closes the box and keeps what
you typed, so `c` finds it again.

The numbers count down to the 50/72 rule: 50 characters for the subject, which is what
fits in a one-line log, and 72 for each line of the body, which leaves room for git's
indent in an 80-column terminal. `Subject  29` means 29 more fit. Past the limit the
number goes below zero and turns red — `-4` is four too many — but nothing stops you:
they are conventions, not limits. The body is drawn 72 columns wide, so a line that
wraps on screen is one that has run over; the wrap is only on screen, and the line is
committed as you typed it. The body's number is for the line you are typing;
with the cursor in the subject it is for the longest line, so one that runs over is
not forgotten.

After the commit the graph is read again. If changes are left, you stay in the view
with what remains, ready for the next commit; if none are, you are back on the graph
with the new commit selected.

What it will and won't do:

- **Only what is staged is committed.** With nothing staged, `c` takes that to mean
  all of it: it stages every change, opens the message box, and says so on the
  bottom line for as long as the box is open —
  `Nothing was staged, so all changes were: 3 files in this commit`. Nothing is
  committed until `Enter`. `Esc` closes the box and leaves the files staged; `A`
  takes them back. Once anything is staged, `c` commits that and no more.
- **Staging never touches your files.** It copies changes into git's index, and
  unstaging takes them out again; the files on disk stay as they are either way.
- **Hooks run, and are obeyed.** A `pre-commit` or `commit-msg` hook that refuses
  stops the commit, and what it printed is shown in the message box with your message
  still there. Gitraffe never passes `--no-verify`.
- **The message is committed as typed.** It is passed to git directly, no editor
  opens, and a line starting with `#` is kept: there is no template whose comments
  would need stripping.
- **Not during a rebase or a revert, or with conflicts left by anything else.**
  There, staging a file means "this conflict is resolved" and a commit goes on with
  the operation; both are refused, with the reason on the bottom line, and the files
  are listed as one diff to read. Finish it in a terminal. A merge or a cherry-pick
  that stopped in conflicts has a view of its own (see [Conflicts](#conflicts)).
- **Not on a detached HEAD.** You can stage, but `c` is refused: a commit made on no
  branch is easy to lose. Check out a branch first (see [Checking out](#checking-out)).
- **A file that changed since it was read is shown again, not staged.** If you edit a
  file after its diff was drawn, the line numbers on screen are of a diff that no
  longer exists; `a` then stages nothing and redraws it.
- **A rename is a deletion and an addition here.** They are two rows, staged one at
  a time; git still records it as a rename when both are committed.

A diff longer than 800 lines is cut on screen, and only the lines shown can be picked;
`a` on the file list stages all of it.

#### Conflicts

A merge started from the merge box (see [Merging](#merging)), or a merge or a
cherry-pick started in a terminal, can stop part-way, with files git could
not merge on its own. The graph's top row then says so, whatever else has changed —
`merge in progress — 2 conflicts` — and opening it (`Space`) shows where the merge
stands:

```
╭Commit-view──────────────────────────────────────────────────────────────────╮
│ Merging feature/login into main — 2 of 3 files still in conflict            │
╰─────────────────────────────────────────────────────────────────────────────╯
╭[1]-commit─────────────────────────╮╭[3]-diff────────────────────────────────╮
│ Repo:    billing                  ││ login.go  in conflict — both modified  │
│ Branch:  main (merging)           ││                                        │
│ merge in progress — 2 conflicts   ││ 11 func check() {                      │
╰───────────────────────────────────╯│ 12 <<<<<<< HEAD                        │
╭[2]-files-(3-of-5-staged)──────────╮│ 13   return ok                         │
│ > ✗ login.go        both modified ││ 14 =======                             │
│   ✓ README.md       both modified ││ 15   return ok && fresh                │
│   ✗ old.go deleted by feature/lo… ││ 16 >>>>>>> feature/login               │
│   ● session.go              +12 -3││ 17 }                                   │
│   ● token.go                 +4 -0││                                        │
╰───────────────────────────────────╯╰────────────────────────────────────────╯
?: help • o: keep main • t: take feature/login • e: edit • a: mark resolved • A: abort
```

The files that conflicted come first, in path order: `✗` is still in conflict and `✓`
is resolved, each with what happened to it — `both modified`, `both added`, or
`deleted by` and `added by` with the side named, so you are not left to work out who
"them" is. Resolving a file changes its mark and not its row. Then come the files that
merged cleanly, already staged as `●`.

A file still in conflict is shown as it is on disk, the markers git wrote into it
included: your branch's side, the side coming in, and between them the base (with
`merge.conflictStyle` set to `diff3` or `zdiff3`), each in a colour of its own. The
names in the header are in the same colours. A resolved file shows what the commit
will change in it, as a staged file does.

Each file in conflict is resolved whole with a key on its row (or in its diff, for a
file with no conflict blocks to pick from; see below for those):

| Key | Does |
| --- | --- |
| `o` | take the branch checked out's version of the file, as it is there: `git checkout --ours`, then marked resolved. Where that branch deleted the file, `o` deletes it |
| `t` | take the incoming branch's version, likewise (`--theirs`); where it deleted the file, `t` deletes it |
| `e` | open the file in your editor, markers and all, to resolve it by hand (see [Editing a file](#editing-a-file)) |
| `a` | mark the file resolved as it is on disk, once you have edited it: `git add`. Refused while it still holds conflict markers |
| `u` | undo the last block choice in the file (see below); or put a file resolved with `o` or `t` back in conflict, markers and all (`git checkout -m`), to choose again |
| `c` | commit the merge, once no file is left in conflict: a box opens holding git's own message (`Merge branch 'feature/login'`), to change or keep; `Enter` commits |
| `A` | abort the merge, after asking: everything goes back to how it was before it started, files you resolved included. Only `Enter` or `y` aborts |
| `Space`, `Esc` | back to the graph, the merge still in progress |

"Ours" and "theirs" swap meaning between a merge and a rebase, so the status line
names the sides by their branches instead: `o: keep main • t: take feature/login`, or
`t: delete, as feature/login` for a file that branch deleted.

Taking a side throws away what the other side did to that file, and anything you had
typed into it on disk. It is only ever done by a key press, and `u` undoes it until the
merge is committed: git keeps a record of each conflict it resolves, and `u` reads the
conflict back from it. `u` refuses a file resolved by hand (`a` after editing), or
changed on disk since a side was taken, since putting the conflict back would write
over that work; `git checkout -m <file>` in a terminal does it anyway.

Most conflicts are a few blocks in a file whose rest merged fine, and these can be
resolved one at a time in the diff box. `n` puts the cursor on the next conflict block
(from `<<<<<<<` to `>>>>>>>`), and `N` on the one before; past the last block of a file
they go on to the next file in conflict. On a block, the keys take that block only,
rewriting it in the file with the markers gone:

| Key | Keeps |
| --- | --- |
| `o` | the branch checked out's lines |
| `t` | the incoming branch's lines |
| `b` | both, the branch checked out's first |
| `B` | both, the incoming branch's first |

The base (`diff3`, `zdiff3`) goes with the markers, and the rest of the file is left
byte for byte as it was, its line endings too. The cursor moves on to the next block;
when the last one is resolved the file is marked resolved (staged) and the cursor goes on
to the next file in conflict. A block is only rewritten if it is still on disk as you
see it. On a line outside any block, `o` and `t` in the diff box do nothing; in the file
list they still take the whole file.

`u` undoes the last block choice, then the one before: gitraffe keeps the file's text
from before each choice for as long as the merge is under way, and puts it back if the
file is still what the choice made it, unresolving the file if the last block had marked
it resolved. If it has changed since (edited with `e`, say), or gitraffe was started
again, there is nothing kept to put back, and `u` offers instead to write every conflict
in the file back in as git first wrote them (`git checkout -m`). That throws away what
was resolved in the file, by hand too, so it asks first, and only `Enter` or `y` does it.

Markers are read the way `git diff --check` reads them: exactly seven characters long
(or the file's `conflict-marker-size` attribute), so a longer row of `=` is text. A line
that looks like a marker but makes no block, such as a lone `=======`, is text here too;
git still counts it, though, so a file left with one cannot be marked resolved until it
is edited out.

To resolve a file by hand, press `e`: it opens in your editor with the markers in it.
Edit them out, save and close, and the view reads the file again — still `✗`, since
saving is not deciding; `a` then marks it resolved. A file edited anywhere else is
picked up the same way, on its own (see [Auto-refresh](#auto-refresh)) or on `r`. A file
resolved in a terminal (`git add`, or `git rm` to keep a deletion) shows as `✓` the
same way. The keys that would stage, discard or stash (`d`, `s`, `v`) say how resolving
is done and do nothing: during a merge, staging a file is what marks it resolved.

The commit is `git commit` with the message from the box, and runs the repository's
hooks as any commit does. It is refused while a file is still unmerged or still holds
conflict markers, and on a detached HEAD. A cherry-pick reads the same way —
`Cherry-picking 4a938a6 onto main` — and its commit keeps the picked commit's author.

### Editing a file

`e` on a file of the uncommitted changes, in the file list or its diff, opens it in
your editor; the conflict view has it too. Gitraffe has no editor of its own and
keeps no list of them: it uses the one git opens for a commit message, which is
`GIT_EDITOR`, then `core.editor`, then `VISUAL`, then `EDITOR` (what `git var
GIT_EDITOR` prints). If git is set up, so is this. If none of those is set, it is
nvim when nvim is on your `PATH`, and git's own fallback, vi, only when it is not.
To use another editor in gitraffe only, name it in `settings.yml` in your config directory:

```yaml
editor: code --wait
```

The command is split into words as a shell would split it, so a path with spaces
goes in quotes (`'C:/Program Files/Notepad++/notepad++.exe' -multiInst -nosession`);
nothing else a shell does is done, so `$VARIABLES` and pipes are not. The file's full
path is added at the end, and the editor runs in the repository's top folder. The
setting is read on each `e`, so a change to it needs no restart.

Gitraffe waits for the editor to close, then reads the changes again with the same
file selected. A terminal editor — vim, nvim, nano, helix, micro — takes over the
terminal until you quit it. A desktop editor has to be told to wait, or it hands the
file to a window that is already open and returns at once, before you have changed
anything:

| Editor | Command |
| --- | --- |
| VS Code | `code --wait` |
| Zed | `zed --wait` |
| Sublime Text | `subl -w` |
| Notepad++ | `notepad++ -multiInst -nosession` |
| Notepad | `notepad` (waits by itself) |

While a desktop editor is open the terminal shows what was there before gitraffe
started; gitraffe comes back when the editor's window for the file closes. If no
editor is set, or the one named is not found, the bottom line says so and names the
setting. A deleted file has nothing on disk to open, and `e` says so.

### Discarding changes

`d` and `D` throw changes away, and are the only keys in gitraffe that lose work
nothing can bring back. Each asks first, in a box over the screen that says what will
go, and only `Enter` or `y` answers yes; `Esc`, or any other key, leaves everything as
it was.

```
╭───────────────────────────────────────────────────╮
│                                                   │
│  Discard changes                                  │
│                                                   │
│  This hunk of parser.go                           │
│  Staged changes are kept. This cannot be undone.  │
│                                                   │
│  enter: discard • esc: cancel                     │
│                                                   │
╰───────────────────────────────────────────────────╯
```

| Where | Key | Discards |
| --- | --- | --- |
| files | `d` | the selected file's unstaged changes; an untracked file is deleted |
| diff | `d` | the hunk, the line or the lines picked with `v`, as `a` would take them |
| files | `D` | every unstaged change, and every untracked file |
| diff | `D` | all of the shown file's unstaged changes |
| graph | `D` | every unstaged change, and every untracked file |

On the graph `D` is the whole working tree at once; to pick files, open the
uncommitted changes with `Space` and use `d` there.

- **Only what is not staged.** A tracked file goes back to what is staged, which is
  the last commit's version when nothing of it is. Staged changes are never touched,
  so staging something puts it out of reach of a discard; `d` on a `●` row or line
  says so and does nothing. Unstage it with `a` first to discard it.
- **Untracked files are deleted, whole.** A file git has never seen has no version to
  go back to: `d` on its row deletes it, and lines of it cannot be discarded on their
  own. `D` deletes every untracked file, and any directory left empty by that.
  Ignored files are never touched.
- **Not during a merge, rebase, cherry-pick or revert, or with unresolved conflicts**,
  as for staging.
- **A file that changed since it was read is shown again, not discarded**, as for
  staging lines.

### Stashing

A stash puts uncommitted changes aside without losing them, and brings them back later.

| Where | Key | Does |
| --- | --- | --- |
| files, diff | `s` | open the stash box with the selected file ticked |
| files, diff | `S` | open it with every file ticked |
| graph | `S` | the same |
| graph | `s` | list the stashes, with the selected one picked when the row selected is a stash; `Enter` pops the one picked, `Esc` closes the list |

```
╭────────────────────────────────────────────────────────────────────────────╮
│                                                                            │
│  Stash                                                                     │
│                                                                            │
│  Name  half-done parser                                                    │
│                                                                            │
│    [x] new.txt  (untracked)                                                │
│  > [ ] notes.txt                                                           │
│    [x] numbered.txt                                                        │
│                                                                            │
│  enter: stash 2 files • tab: name/files • space: tick • esc: cancel        │
│                                                                            │
╰────────────────────────────────────────────────────────────────────────────╯
```

The name has the keyboard when the box opens, so `s` then `Enter` stashes the selected
file at once. `Tab` moves between the name and the files, where `↑/↓` move and `Space`
ticks or unticks one; `Enter` stashes from either, and `Esc` stashes nothing.

- **A file is stashed whole**, its staged and unstaged changes together, or the file
  itself if git has never seen it: a file with both is one row in the box, though it
  is two in the file list. Its staged changes come back unstaged when popped, as
  `git stash pop` brings them, and the box says so when a ticked file has any.
- **Every file ticked stashes everything**, as `git stash push --include-untracked`
  with no paths, so nothing the list had not read yet is left behind. From the graph
  the box opens before the files have been read, standing for every file, and fills
  them in once they have.
- **The name is optional.** Left empty, a stash of some files is called after them
  (`parser.go, notes.txt`, or `parser.go and 6 more files`), and a stash of everything
  takes git's own `WIP on main: …`.
- Stashing is not asked about: nothing is lost, since the changes stay in the stash
  until they are popped. Ignored files are never stashed.
- **The newest stash is on the graph**, labelled `stash/` and its name in orange. With its row selected, `s`
  then `Enter` pops it. Older stashes have no row of their own and are reached from
  the list.

Popping is a merge, and a merge can stop in conflicts that leave files to be resolved
by hand, which gitraffe leaves to a terminal. So before popping, gitraffe tries the
merge where it cannot touch anything, and pops only when it would apply cleanly:

- **A pop that would conflict is refused**, with the commits made since the stash or
  with what is staged now. The stash stays in the list; `git stash pop` in a terminal
  is the way to pop it and resolve what conflicts.
- **An untracked file in the stash that is already in the working tree** refuses the
  pop too. Move that file away and pop again.
- **Unstaged changes to a file the stash also changes** are refused by git itself,
  before anything is touched.
- **Staged changes in the stash come back unstaged**, as `git stash pop` brings them.
- **The check needs git 2.40 or later.** With an older git a pop is refused rather than
  risked.
- **Not during a merge, rebase, cherry-pick or revert, or with unresolved conflicts**,
  as for staging.

### Jumping to a branch or tag

Press `B` for a list of every branch and tag in the repository, and `Enter` to put the
selection on the one you pick. Typing narrows the list — the match is anywhere in the
name and ignores case, so `fix` finds `bugfix` as well as `fix-the-parser` — and the
arrow keys move through what is left. `Esc` closes it and keeps the commit you had.

```
╭───────────────────────────────────────────────────────────╮
│  Branches and tags                                        │
│  43 refs — type to narrow                                 │
│                                                           │
│  > main          1ff4317  branch                          │
│    add-file-view 5333ac6  branch                          │
│    v0.29.0       1ff4317  tag                             │
│    v0.28.0       5333ac6  tag                             │
│    origin/main   1ff4317  remote                          │
│                                                           │
│  type to filter • ↑/↓: choose • enter: jump • esc: cancel │
╰───────────────────────────────────────────────────────────╯
```

The branch you are on comes first, so the list opens where you are. Then the rest of
the local branches, then tags newest first — a release you are looking for is far
likelier to be a recent one, and tag names sort in no useful order anyway, with `v1.10`
landing before `v1.9`. The remote-tracking copies come last, being the ones you least
often mean.

An annotated tag is resolved to the commit it points at rather than to the tag object,
since the tag object is in no row of the graph.

The list is read from git, not from the commits on screen, so it holds refs whose
commits have not been loaded yet — which are exactly the ones worth jumping to, being
too old to scroll to. Picking one reads enough history to reach it first: gitraffe
works out how deep the commit is and reads that far, then lands on it. The bottom line
says so while it happens, since reading a long history takes a moment.

### Copying

Press `y` and the bottom line asks what to copy from the commit: `y` again for its full
hash (so `yy`, as in vim, gives you what a `git revert` or `git cherry-pick` wants), `s`
for its subject, or `d` for its whole diff. Any other key cancels. It works in the commit
view too, on the commit that view is open on.

The diff is read afresh rather than taken from the details panel, which stops after a
few hundred lines, so what you paste is the complete patch and `git apply` takes it. On
the uncommitted-changes row, `d` copies `git diff HEAD`; there is no hash or subject.

Gitraffe uses the system clipboard where there is one. Where there isn't — on Linux
without `xclip`, `xsel` or `wl-copy`, or over SSH — it asks the terminal to hold the text
instead (OSC 52), and says it was sent rather than copied, since a terminal that doesn't
support that ignores it silently.

### Opening a pull request

Press `o` on a commit that came from a pull request and its page opens in your
browser. It works on the graph and in the commit view, on whichever commit that
screen is about.

Nothing in git records the pull request a commit came from — a PR is the forge's
idea, not git's. What survives in the repository is the subject the forge wrote when
it merged. Gitraffe reads GitHub's and Azure DevOps's:

```
Merge pull request #59 from sevenam/add-graph-colors   ← GitHub, a merge commit
Teach the parser about nested groups (#59)             ← GitHub, a squashed pull request
Merged PR 59: Teach the parser about nested groups     ← Azure DevOps, however it was completed
```

A commit *inside* a pull request has no such subject, so gitraffe looks for the merge
that brought it onto the branch you are on and reads that one's. `o` on any commit
of a merged pull request opens the pull request.

That merge is asked before a `(#59)` at the end of the commit's own subject. The
brackets are how GitHub marks a squashed pull request, but they are also how people
mention an issue — `Fix the sign flip (#12)` — and following that number would open
issue 12. So the brackets are only believed on a commit no merge brought in, which is
where squashed pull requests are. On a squashed commit that names an issue by hand,
the issue is still what opens: nothing in the repository tells the two apart.

The rest of the address comes from the remote, so `git@github.com:sevenam/gitraffe.git`
and `https://github.com/sevenam/gitraffe.git` both lead to the same page. `origin` is
used when there is one, otherwise the first remote git lists; any username or password
written into the remote is dropped rather than carried into a browser.

The remote also says which of the two it is, so there is nothing to configure. An
Azure DevOps remote is recognised however it is written, and each of these opens
`…/_git/gitraffe/pullrequest/59`:

```
https://sevenam@dev.azure.com/sevenam/tools/_git/gitraffe
git@ssh.dev.azure.com:v3/sevenam/tools/gitraffe
https://sevenam.visualstudio.com/tools/_git/gitraffe
https://tfs.example.com/tfs/Collection/tools/_git/gitraffe   ← a server of your own
```

Any other host is read the GitHub way, with the address `/pull/<number>`. Each host's
subjects are only read on that host's remotes: a repository moved from GitHub to
Azure DevOps keeps its old merge commits, and their numbers would be someone else's
pull request there.

Some commits leave nothing behind to find: a rebase merge on either host, a commit
not yet merged, or an Azure DevOps pull request whose commit message was rewritten
without the `Merged PR 59:` at the front. Gitraffe then looks for a pull request to
start (below), and when there is none of those either it says so on the bottom line
rather than appearing to ignore the key, as it does when the repository has no
remote.

#### Starting a pull request

On a commit that came from no pull request, `o` opens the page that starts one from
the branch on that commit, and the bottom line says
`Opening a new pull request for fix/sign-flip in your browser`:

```
https://github.com/sevenam/gitraffe/compare/fix/sign-flip?expand=1                  ← GitHub
https://dev.azure.com/sevenam/tools/_git/gitraffe/pullrequestcreate?sourceRef=…     ← Azure DevOps
```

Nothing is created by the key: the page opens ready to fill in, into the
repository's default branch unless you choose another there. Gitraffe cannot see
pull requests that are open but not merged — those exist only on the host — so on a
branch that already has one, GitHub's page is where you find it.

- **The branch has to be on the remote**, as far as the last fetch knows. One that
  isn't gets `… is not on the remote yet — push it (P) to open one`. A branch with
  commits you have not pushed since still counts: the page is the branch's.
- **Press it on the commit the branch's label is on.** A commit further down a
  branch has no branch on it to start from.
- **With several branches on the commit**, the one you have checked out is used,
  otherwise the first by name.
- **Never from the default branch**, nor from a commit the default branch already
  holds: there is nothing left there to pull. The default is what the remote
  records as its `HEAD` (a clone has that); without the record, `main` and `master`
  are taken for it.

### Searching

Press `/` and type. The graph moves to each match as you type, so a wrong turn shows
immediately rather than after `Enter`. Matching ignores case and looks at the commit
message, the author and the hash, so a hash pasted from a bug report finds its commit.

- `Enter` keeps the query and closes the prompt; the bottom line then says which
  match you are on and how many there are.
- `Esc` puts the selection back where it was before you started.
- `n` and `N` move to the next and previous match afterwards, wrapping round the ends
  so no match is out of reach. `↑` and `↓` do the same while the prompt is open.
- A query that matches nothing says so and leaves the selection alone.

The search only covers the commits that are loaded; on a long history, going to the
bottom of the graph reads more (see [Long histories](#long-histories)).

### A file's history

To see what happened to one file, press `h` on the graph and start typing its name.
The list offers every file git tracks, and every directory, best match first: a name
that starts with what you typed, then one that contains it, then a path that does,
then a path holding its letters in order, so `tuikeys` finds `internal/tui/keys.go`.

- `↑` / `↓` choose, and `Enter` shows the chosen file's history.
- `Tab` puts the chosen path in the box, so `Tab` on a directory lists what is
  under it.
- When nothing matches, `Enter` uses the path as typed, from the top of the
  repository: a file deleted since is not in the list, but its history is there.
- `Enter` on an empty box clears the filter, and `Esc` closes the list unchanged.

`h` does the same in the commit view, where the file is the one selected in its file
list. Either way the graph then holds only the commits that changed that file (or
anything under that directory), on every branch, joined up as they descend from each
other.

The top box says what the graph is filtered to, and `Esc` on the graph brings every
commit back, with the one you were on still selected. Reloading, fetching and
reading more history keep the filter; opening another repository drops it.

While filtered, the details panel (`Enter`) shows what each commit did to that file
and nothing else it touched: the file's own counts and diff, or those of every file
under a directory. A line under the counts says how much more the commit changed —
`2 other files in this commit — space lists them all` — and `Space` opens the commit
whole, its file list starting on the filtered file. A commit that has nothing of the
file to show is shown as it always is.

The row of uncommitted changes is left out while filtered, since it counts every
change in the working tree, not just the file's. A rename is not followed: the
history is of the file under its current name, as `git log -- path` gives it.

### Long histories

Gitraffe reads 5,000 commits at a time, enough that most repositories arrive whole
and few enough that a very old one doesn't spend seconds drawing history nobody
asked to see. When there is more, the graph ends with a line saying so:

```
   … more history
```

Reaching the bottom reads the next 5,000: moving onto the last commit with the arrow
keys, `PgDn`, `G`, `End` or the mouse wheel, or clicking the line. It reads
`… reading more history` while they load, and the selection stays where it was, so
carrying on down carries on into them. However much you have loaded is kept when you
reload with `r` or fetch with `f`, and starts over at 5,000 when you open a different
repository.

The bottom line counts the whole history in the background, so it can say how far
through it you are before all of it is loaded. The count is kept through reloads and
taken again only when the repository has changed.

The whole graph is read again rather than the new commits added to it, because the
lanes are laid out for the commits read: a second batch drawn on its own would
not join up with the first. Your place is kept, as with any reload.

### Fetching

Press `f` to fetch every branch of every remote, with `--prune`, and reload once it
finishes, which is what makes the ahead/behind counts and the tag marks true as of now
rather than as of your last fetch.

Each remote is fetched as `git fetch --prune <remote> "+refs/heads/*:refs/remotes/<remote>/*"`,
so a remote configured to fetch only one branch — a `--single-branch` clone, a shallow
submodule — still shows every branch the server has, and drops the ones it has deleted.
A remote with `remote.<name>.skipFetchAll` set is skipped, as `git fetch --all` would.

Fetching writes to your repository, so unless you turn
on [auto-fetch](#auto-refresh) it only ever happens when you press a key — `f`, or `r`,
which [fetches behind its reload](#reloading) — never on a timer, and never at startup. What it writes is limited to remote-tracking refs: your
branches, your tags and your working
tree are not touched, and `--prune` only drops `origin/...` refs whose branch the
remote no longer has.

It never prompts. A remote that wants a password, or an SSH key with a passphrase,
fails with git's own message on the bottom line instead of a prompt fighting the
graph for the screen, and a remote that never answers is given up on after a minute.

### Pulling

Press `p` to catch your branch up with its upstream. It fetches, exactly as `f`
does, and then moves the branch forward to where the remote is — a fast-forward, and
only ever a fast-forward.

That limit is the point. A fast-forward makes no commit and cannot conflict, and git
refuses it, changing nothing, if an uncommitted edit of yours is in the way. Anything
more than that — merging, rebasing — is never done by `p` itself. So when it can't
fast-forward it leaves the branch as it was and says why on the bottom line:

| The bottom line says | What happened |
| --- | --- |
| `Pulled 3 commits from origin/main` | the branch moved forward |
| `Already up to date with origin/main` | there was nothing new; being ahead counts as up to date |
| `main and origin/main have diverged (↑2 ↓3) — enter merges origin/main in, esc leaves it` | both sides have commits the other lacks; the [merge box](#merging) is open for the upstream |
| `Not pulled: main and origin/main have diverged (↑2 ↓3) — commit or stash your changes, and p offers a merge` | as above, but a merge is refused over uncommitted changes; nothing was changed |
| `Not pulled: main and origin/main have diverged (↑2 ↓3) — merge or rebase in a terminal` | as above, where your pull settings don't merge (see below); nothing was changed |
| `Pull failed: …` | git's own reason — most often an uncommitted edit to a file the incoming commits change |
| `Nothing to pull — …` | the branch tracks no remote branch, or `HEAD` is not on a branch |

When the branch and its upstream have diverged, `p` opens the same box `m` would on
the upstream — `origin/main  into  main`, as a merge commit — once the fetch's
commits are on the graph. Nothing happens until you press `Enter`, and `Esc` leaves
everything as it was, so a pull is still safe to press; it just saves finding the
remote branch and pressing `m`. The box works exactly as in [Merging](#merging):
`e` edits the message, and a merge that would conflict says so, with the files, and
`Enter` then opens the [conflict view](#conflicts).

The merge is offered only where `git pull` would merge too. With `pull.ff` set to
`only`, or `pull.rebase` (or the branch's own `branch.<name>.rebase`) set to
anything but `false`, `p` says the branches have diverged and leaves it there:
rebasing is for a terminal. Those are the only pull settings it reads; what it
fetches and how it fast-forwards are the same in every repository. And it is never
done for you — [auto-fetch](#auto-refresh) can show that there is something to
pull, but moving your branch always takes the key.

### Pushing

Press `P` to send your branch to the remote branch it tracks. It is the one key that
puts your work somewhere it cannot be taken back from, so it is a capital — and it only
ever moves the remote branch *forward*.

That limit is the same one [pulling](#pulling) has, seen from the other side. If the
remote branch has commits yours lacks, sending yours would mean overwriting them, and
gitraffe never forces a push: git refuses, nothing changes at either end, and the bottom
line says to pull first. The repository's `pre-push` hook runs as it would from a
terminal, and is never skipped.

Two things are asked about before anything is sent, because each puts a new name on the
remote for everyone else to see:

- **An unpushed tag on the selected commit.** If the commit carries a tag marked `↑`
  (see [Tag sync](#tag-sync)), the bottom line offers it in place of the branch:
  `Push: t tag v1.2 • b branch main • esc cancel`. `t` pushes the tag and nothing else,
  `b` pushes the branch as usual, and any other key sends nothing. Several unpushed tags
  are numbered, as the branches of a [checkout](#checking-out) are.
- **A branch with no branch on the remote.** A branch that tracks nothing has no remote
  branch to move, so a box asks what to call the one to create. Your branch's own name
  is already filled in: `Enter` accepts it, or type another first. With more than one
  remote, `Tab` moves between them; it starts on the one git itself would push to
  (`branch.<name>.pushRemote`, `remote.pushDefault`, else `origin`). From then on the
  branch tracks what was created, and `P` asks nothing.

| The bottom line says | What happened |
| --- | --- |
| `Pushed 3 commits to origin/main` | the remote branch moved forward |
| `Pushed feature to origin/feature, a new branch it now tracks` | the branch was created on the remote |
| `Pushed tag v1.2 to origin` | the tag was created on the remote; the branch was not touched |
| `Nothing to push — origin/main already has every commit of main` | there was nothing new to send |
| `Not pushed: origin/main has commits main lacks — pull first (p), or merge or rebase in a terminal` | the push would have overwritten them; nothing was changed |
| `Not pushed: origin already has a tag v1.2, on another commit` | moving a tag on the remote is a forced push; nothing was changed |
| `Push failed: …` | git's own reason, or the hook's: no access, a protected branch, a remote that can't be reached |
| `Nothing to push — …` | `HEAD` is not on a branch, or the repository has no remote |

What `P` sends is exactly one branch to one branch, or one tag: `push.default`,
`push.followTags` and the like are not read, so it does the same in every repository.
Like every call to a remote it never prompts for a password. And it is never done for
you: nothing is pushed without the key.

### Checking out

Press `c` on a commit to switch to its branch. It switches straight away and says
where it went on the bottom line: `Switched to feature`. Only a commit with several
branches asks which, in a list over the graph:

```
╭────────────────────────────────────────────────╮
│                                                │
│  Check out                                     │
│                                                │
│    main  checked out                           │
│  > hotfix                                      │
│    origin/release  new local branch release    │
│                                                │
│  ↑/↓: choose • enter: check out • esc: cancel  │
│                                                │
╰────────────────────────────────────────────────╯
```

`↑/↓` or `j/k` choose a row and `Enter` switches to it; `Esc`, `q` or `c` again
closes the list, and no other key does anything. The branch you are already on is
marked `checked out`, and the cursor starts on the first one that isn't. A long list
scrolls, and names are cut short in a window too narrow for them.

- A **local branch** is switched to as it is.
- A **remote branch** with no local branch of the same name on that commit is
  switched to through a new local branch that tracks it, so `origin/feature` gives
  you `feature`, set up to pull from `origin/feature`. When the local branch is on the
  same commit, only the local one is offered.
- A commit with **no branch** is checked out on no branch (a "detached HEAD"), which
  the bottom line says afterwards. A commit that has a branch is never offered detached: commits
  made on no branch are easy to lose.

It uses `git switch`, git's newer command for changing branches (since 2.23), rather
than `git checkout`, which also restores files and can overwrite edits if given the
wrong argument.

Like [pulling](#pulling), it only does what cannot lose work. While any tracked file
has uncommitted changes it changes nothing and says
`Not checked out: you have uncommitted changes — commit or stash them first`; git
would carry such changes over to the other branch, which is how work gets committed
in the wrong place. Untracked files don't count: they belong to no branch, and git
refuses on its own if the switch would overwrite one. If git refuses for any other
reason, the bottom line gives git's reason after `Checkout failed:`.

### Creating a branch

Press `b` on a commit to start a new branch there. A box asks for its name; `Enter`
makes the branch and switches to it, and the bottom line says
`Created feature and switched to it`. `Esc` closes the box with nothing made.

```
╭─────────────────────────────────────────────────────────────╮
│                                                             │
│  New branch  starts at the selected commit                  │
│                                                             │
│  From  4a938a6 fix the sign flip on refunds                 │
│  Name  feature/refunds                                      │
│                                                             │
│  enter: create it and switch to it • esc: cancel            │
│                                                             │
╰─────────────────────────────────────────────────────────────╯
```

- **It starts at the selected commit**, which the box names by its hash and subject
  before anything is made — worth a glance, since the selection is wherever reading
  the history last left it.
- **On the commit you have checked out** — or on the uncommitted changes row above
  it — the box says `starts where you are` and leads with your branch:
  `From  main  4a938a6 …`. No file is touched, staged or not, so **uncommitted
  changes come along** exactly as they were, on a branch that is the old one under a
  new name. That makes `b` the way to move work you started on the wrong branch.
- **On any other commit** it is a checkout as well: the files become that commit's.
  So, like [checking out](#checking-out), it is turned down while any tracked file
  has uncommitted changes, before the box opens:
  `No branch made here: you have uncommitted changes — commit or stash them, or branch from the commit you are on`.
  Untracked files don't count.
- **On a detached HEAD**, `b` on the commit you are on is the way back onto a
  branch, keeping whatever was committed there. The box then reads
  `From  HEAD (detached)  4a938a6 …`.
- **The box fits what it shows.** It widens to show the commit's subject whole and
  to hold a long name as you type it, up to a readable limit; in a narrow window it
  cuts the subject short and never spills past the edge.
- **The name is checked while the box is open**: one git would not accept, or one a
  branch already has, is said in the box, which stays open for another.
- **The new branch tracks nothing**, whatever `branch.autoSetupMerge` says and even
  when started on a remote branch's commit, so the first `P` asks where to create it
  on the remote (see [Pushing](#pushing)) rather than pushing to another branch's
  upstream.
- **Not during a merge or a rebase**: the operation belongs to the branch it was
  started on, so the bottom line says to finish it first.

It is `git switch --no-track -c <name> <commit>`.

### Cherry-picking

Press `C` (capital) on a commit to copy its changes onto the branch you have checked
out, as a new commit there with the original's message and author. A box asks
first, naming the commit and the branch; `Enter` (or `y`) cherry-picks, and `Esc`, or
any other key, leaves everything as it was.

```
╭─────────────────────────────────────────╮
│                                         │
│  Cherry-pick                            │
│                                         │
│  4a938a6  fix the sign flip on refunds  │
│  onto main, as a new commit             │
│                                         │
│  enter: cherry-pick • esc: cancel       │
│                                         │
╰─────────────────────────────────────────╯
```

Afterwards the bottom line says `Cherry-picked 4a938a6 onto main as 9c1e2f0`, and the
new commit is selected.

- **Only when it applies cleanly.** The cherry-pick is tried out first inside git's
  object store, where nothing can be harmed, and goes ahead only when it would apply
  without conflicts. One that would conflict is refused with nothing changed —
  `Not cherry-picked: 4a938a6 would conflict with main — resolve that in a terminal` —
  and so is one whose changes the branch already has.
- **Not with uncommitted changes.** Like [checking out](#checking-out), it is turned
  down while any tracked file has uncommitted changes, before the box opens, so the
  new commit holds the picked changes and nothing of yours. Untracked files don't
  count, unless the commit would overwrite one; git refuses that itself.
- **Not a merge commit**, which would need a choice of parent to count its changes
  from, **not a commit already on the branch**, and **not the first commit** of a
  history.
- **Only onto a branch**: on a detached HEAD the new commit would belong to nothing,
  so it is refused. So is a cherry-pick during a merge or a rebase.
- **Nothing is left half done.** If git stops after the trial said it would go
  through, the cherry-pick is aborted and the repository is as it was.

It is `git cherry-pick <commit>`, after `git merge-tree` has said it applies cleanly
(which needs git 2.40 or later; an older git refuses rather than risks it).

### Picking and squashing commits

Press `a` on a commit to pick it, and `a` again to put it back. `A` picks a run: every
commit from the one you picked last down to the one selected, following the branch's
own line of history, so commits of other branches drawn between them are left out.
Picked commits are marked with a green `●` in front of their row, the commit view's
mark for a staged file, as in `❯ ●  main `. They stay picked across a reload, and `Esc` lets go of them all (before it would clear a
[file's history](#a-files-history)).

Picking changes nothing. It says which commits the next action on several commits
takes, and for now that is a squash.

Press `z` to squash the picked commits into one. A message box like the
[commit box](#staging-and-committing) opens, offering the oldest commit's subject and
every squashed subject below it; edit it and press `Enter` to squash, or `Esc` to
leave everything as it was, with the commits still picked.

```
╭──────────────────────────────────────────────────────────────────────────╮
│                                                                          │
│  Squash  3 commits on main, into one                                     │
│                                                                          │
│  Subject  29                                                             │
│  add the refund report                                                   │
│                                                                          │
│  Body  49                                                                │
│  * add the refund report                                                 │
│  * fix the totals                                                        │
│  * typo                                                                  │
│                                                                          │
│  enter: squash • tab: body • esc: cancel                                 │
│                                                                          │
╰──────────────────────────────────────────────────────────────────────────╯
```

A squash rewrites commits, so it is held to the case that loses nothing and needs no
forced push:

- **Only the top of your branch.** The picked commits must be a run with no gaps,
  down from the commit checked out. Squashing commits lower down would mean replaying
  the ones above them, which is a rebase; that is for a terminal.
- **Only commits nobody else has.** A commit on a remote-tracking branch has been
  pushed, and replacing it would need a forced push; a commit on another branch or a
  tag would stay there beside the squashed copy. Either is refused, naming the ref.
- **No merge commits**, and **not the first commit** of a history, which has nothing
  below it to squash onto.
- **Not with uncommitted changes** to tracked files, nor on a detached HEAD or during
  a merge or a rebase. Untracked files are left alone.
- **Nothing is left half done.** It is `git reset --soft` to the commit below the
  run and an ordinary `git commit`, so the repository's hooks run. If the commit is
  refused, the branch is put back where it was and the box opens again with what git
  said and your message in it. The old commits stay in the reflog either way.

The new commit has you as its author. Afterwards the bottom line says
`Squashed 3 commits on main into 9c1e2f0 — add the refund report`, and it is selected.

### Merging

Press `m` on a commit to merge its branch into the branch you have checked out. With
several branches on the commit, the same list as `c` asks which (your own branch is
left off it); a commit with no branch is merged as a commit. A box says what will
happen before anything does:

```
╭──────────────────────────────────────────────────╮
│                                                  │
│  Merge                                           │
│                                                  │
│  feature/login  into  main                       │
│  fast-forward main to 4a938a6                    │
│                                                  │
│  enter: merge • tab: merge commit • esc: cancel  │
│                                                  │
╰──────────────────────────────────────────────────╯
```

- **`Enter` does what `git merge` would.** When your branch can simply be moved
  forward to the commit, that is a fast-forward; otherwise it is a merge commit. Your
  `merge.ff` setting is honoured: `false` always makes a merge commit, and `only` makes
  `Enter` do nothing when a fast-forward isn't possible.
- **`Tab` steps through the other ways**, and `Shift+Tab` back: a merge commit anyway
  (`as a merge commit (--no-ff)`), offered when there is a fast-forward to turn into one
  or `merge.ff=only` to overrule, as `git merge --no-ff` does; and a squash (see
  below). The footer names what `Tab` goes to next.
- **The merge commit's message** is git's own, `Merge branch 'feature/login'`, shown in
  the box. `e` opens the commit message box with it filled in; `Enter` there merges
  with what you wrote, and `Esc` goes back to the merge box, keeping it.
- `Esc`, or any other key, closes the box with nothing merged.

Afterwards the bottom line says `Merged feature/login into main as 9c1e2f0`, or
`Fast-forwarded main to 4a938a6`, and the new HEAD is selected.

- **A merge that would conflict is said first.** The merge is tried out inside git's
  object store before the box opens, and when it would stop in conflicts the box
  says where, and what `Enter` does then:

  ```
  ╭────────────────────────────────────────────────────────────────────╮
  │                                                                    │
  │  Merge                                                             │
  │                                                                    │
  │  feature/login  into  main                                         │
  │  would conflict in 3 files: src/auth.go, src/session.go, go.sum    │
  │  Merge branch 'feature/login'                                      │
  │                                                                    │
  │  enter: merge and resolve • e: message • esc: cancel               │
  │                                                                    │
  ╰────────────────────────────────────────────────────────────────────╯
  ```

  `Enter` starts the merge and lets it stop in its conflicts, and the commit view
  opens on them as the conflict view (see [Conflicts](#conflicts)), to resolve each
  file there and commit with `c`. `A` there aborts at any point, and since a merge
  never starts with uncommitted changes, that puts everything back exactly as it was.
  Quitting gitraffe meanwhile is fine: the merge stays under way, and the graph's top
  row says so next time. A squash is not offered for such a merge.
- **Refused before the box opens:** a branch that is already merged, and one that
  shares no history with yours.
- **Not with uncommitted changes**, which git would carry through the merge, and
  **only into a branch**: on a detached HEAD, or during a merge or a rebase, it is
  refused.
- **Nothing is left half done.** If git stops for anything but the conflicts the box
  said (a hook, an untracked file in the way), the merge is aborted and the
  repository is as it was; and a merge the box said would go through cleanly that now
  would not is refused, to be asked about again. Hooks run and are never skipped.

#### Squashing

The last stop of `Tab` is `squash: its changes staged, to commit (--squash)`, and
`Enter` then runs `git merge --squash`: every change the branch makes is staged, and
nothing is committed. Your branch stays where it was, whatever `merge.ff` says. The
commit view opens on your uncommitted changes with the commit message box over it,
filled in from the commits squashed: one commit keeps its own message, and several
become `Squash branch 'feature/login'` with their subjects listed, oldest first:

```
Squash branch 'feature/login'

* Add the login form
* Check the password
```

`Enter` commits it, as `c` would, hooks and all. `Esc` leaves the changes staged,
like any others: `c` finds the message as you left it, and discarding (`d`/`D`)
never reaches staged changes.

A squash is refused where a merge is, and also when it would conflict, since it would
stop with no merge under way to abort: only when it goes through cleanly, with no
uncommitted changes, and into a branch.

- **The branch still looks unmerged afterwards.** That is what a squash is: the new
  commit has one parent, so git doesn't know its changes came from the branch, and
  the graph shows the branch apart from yours. Pressing `m` on it again offers the
  merge again.
- **Deleting it is refused** while its commits are on no other branch or tag, as
  for any unmerged branch: `Not deleted: its commits are on no other branch`. Its
  remote branch counts, so a pushed branch can still be deleted locally; otherwise
  delete it in a terminal once you are sure the squash commit holds everything. See
  [Deleting branches](#deleting-branches).

It is `git merge --ff` or `git merge --no-ff` with the message, after `git merge-tree`
has said whether it goes through cleanly, and with config that could turn it into a squash or
an autostash overruled on the command line.

### Deleting branches

Press `d` on a commit to delete a branch that is on it. A list opens with a row for
each thing that can go:

```
Delete branch

> local (feature)
  remote (origin/feature)
  local & remote (feature + origin/feature)
```

`↑`/`↓` choose, `Enter` deletes the row picked, and `Esc` closes the list with
nothing deleted. A commit with several branches lists each of them.

- A local branch and a remote branch of the same name are offered together only when
  both are on the selected commit. If the remote one is on another commit, select
  that commit to delete it.
- The branch you have checked out is not offered locally; its remote branch still is.
- Deleting a remote branch is a push to that remote, so it needs the same access a
  `git push` does.

Like [pulling](#pulling) and [checking out](#checking-out), it only does what cannot
lose work:

- A branch whose commits are on no other branch or tag is not deleted; the bottom
  line says `Not deleted: its commits are on no other branch`. Merge it first, or
  delete it in a terminal if you mean to throw the commits away. For "local and
  remote" that means a third branch must hold them, since the two would otherwise be
  each other's only copy.
- A remote branch is deleted only if it is still where your last fetch saw it. If
  someone has pushed to it since, nothing is deleted and the bottom line asks you to
  fetch.

When both are asked for, the remote branch goes first: if that fails, nothing has
changed.

### Reloading

Press `r` or `F5` to read the repository again: the graph, the ahead/behind counts
and the tag marks are all rebuilt together. Changes made on this machine are picked
up without asking (see [Auto-refresh](#auto-refresh)), so the key is for when you
don't want to wait, or have turned that off.

It also starts the same fetch as [`f`](#fetching), but doesn't wait for it: what
changed on this machine is on screen at once, the bottom line says
`Fetching from the remote...` while the fetch runs, and the repository is read again
when it finishes, bringing in branches and commits that are new on the remote and
dropping the ones it has deleted. A fetch that fails — no network, a VPN that is
down, a key that needs unlocking — says so on the bottom line and leaves the reload
as it was. A repository with no remote is just reloaded.

The screen stays as it is while that happens: only the bottom line changes, to
`Refreshing…` and then `Refreshed`, so a refresh that found nothing new leaves
everything else exactly where it was.

Your place is kept. The commit you had selected stays selected, even though new
commits have pushed it down the list, and the same panel keeps focus, with the same
layout and scroll position. If that commit is gone — amended or rebased away — the
selection falls back to the newest commit.

### Auto-refresh

A commit made in another terminal, a checkout, an edit: gitraffe notices these on its
own. Every 30 seconds, and whenever its terminal window gets the focus back, it
checks whether anything changed — where `HEAD` is, the branches and tags, the
uncommitted files — and reads the repository again only if something did. A check
that finds nothing draws nothing, and one that finds something changes only what
changed: nothing is said on the bottom line, and your place is kept as it is for `r`.

The check is a couple of quick git commands run in the background, and it never
takes git's index lock, so it won't make a git command you are typing elsewhere fail.
It waits while a box is open over the graph — the help, a picker, the search prompt —
and catches up once it is closed.

On Windows gitraffe both watches which window is in front and reads the focus
reports the console sends it, so coming back to its window counts, and so does
moving back to its split pane within Windows Terminal.

Auto-refresh only looks at your machine. Seeing what is new on the remote still
takes a fetch, which you can also have done for you. Both are set in `settings.yml`
in your config directory, in seconds:

```yaml
auto_refresh: 30   # the default; 0 turns it off
auto_fetch: 300    # off unless you add it; fetch every five minutes
```

Auto-fetch is off by default because fetching reaches the network and writes to
the repository, and that is yours to opt into. When on, it runs the same fetch as
`f`, silently: what it brings shows up in the graph, and nothing is said if there
was nothing new. If a fetch fails — no network, a key that needs unlocking — the
bottom line says so once and auto-fetch stops, rather than failing again every
interval; pressing `f` tries again, and a fetch that works starts it off again.

Intervals shorter than 2 seconds for refreshing and 30 seconds for fetching are
raised to those.

### Switching repository

Press `O` to open another repository without leaving gitraffe. The box starts with
the last ten repositories you opened, most recent first: pick one with `↑/↓` and
press `Enter`. `Esc` closes the box and keeps the repository you had.

Or type a path, and the list becomes the folders at that path that match what you've
typed so far, with repositories marked `repo`:

- `Tab` completes the highlighted folder, or the first one if none is highlighted,
  and moves the list into it.
- `Enter` on a highlighted repository opens it; on any other folder it goes into
  it, as a file browser would. With nothing highlighted, it opens the typed path.
- Matching ignores case. Hidden folders are listed once you type the leading `.`.

A few more things about paths:

- A folder inside a repository opens the whole repository, as it does for git.
- A relative path is relative to the repository on screen, so `../other` opens a
  sibling. `~` means your home directory.
- A path that isn't a repository is refused with the reason, and the box stays
  open to correct it.

`O` also works from the error screen, so starting gitraffe in a folder that isn't a
repository isn't a dead end. The recent list is kept in `settings.yml` in your config
directory (see [Picking a theme](#picking-a-theme)), next to your theme choice.

### Remembered preferences

Gitraffe writes what you chose to `settings.yml` in your config directory, so the
next run starts where the last one left off:

| Key | What it holds |
| --- | --- |
| `theme` | the theme picked with `t` (see [Picking a theme](#picking-a-theme)) |
| `recent_repos` | the repositories the `O` box offers |
| `lane_colours` | whether the graph is coloured per branch (`L`) |
| `focused_box` | the panel that had focus, `1` or `2` |
| `maximised` | whether that panel filled the window (`Enter`) |
| `whitespace` | whether diffs spell out spaces and tabs (`w`) |
| `two_line_numbers` | whether the commit view numbers a diff in two columns, old and new (`#`) |

`auto_refresh` and `auto_fetch` live in the same file but are yours to write: see
[Auto-refresh](#auto-refresh). So is `editor`: see [Editing a file](#editing-a-file).

`lane_colours`, `focused_box`, `maximised`, `whitespace` and `two_line_numbers` are written when gitraffe exits, not as you press the keys, since `L`
and `tab` are pressed often and the file is only read at startup. Delete the file,
or any single key in it, to go back to the defaults: fullscreen, lane colours on, one column of line numbers, whitespace
shown, the graph focused. A `focused_box` naming a panel that doesn't exist is ignored.

## Uncommitted changes

When the working tree isn't clean, a row sits above the newest commit with a hollow
marker and a count — `3 changed, 1 untracked` — so the graph answers "what have I
got in progress" as well as "where am I". A clean tree adds no row. During a merge or
a cherry-pick the row says that instead — `merge in progress — 2 conflicts` — and is
there even when nothing has changed (see [Conflicts](#conflicts)).

Staged and unstaged changes are one number: both are work in progress. Select the row
and it shows the stats and the diff of everything against `HEAD`, staged changes
included. Untracked files have no diff, so they are listed by name instead. Open the
row (`Space`) to read them, to see what is staged and what is not, and to stage and
commit (see [Staging and committing](#staging-and-committing)), or to throw changes
away (see [Discarding changes](#discarding-changes)).

The row follows your edits on its own (see [Auto-refresh](#auto-refresh)); press `r`
if you don't want to wait for the next check.

## Reading the graph

Every commit has one row, and every line is drawn to the commit it belongs to:

```
◆─╮        ← a merge: the branch on the right was merged into this commit
│ ●        ← a commit on that branch
│ ●
│ │ ●      ← a commit on another branch, not merged yet
●─┴─╯      ← both branches were started from this commit
```

A branch's line runs from the commit it was branched from to the commit it was merged
into, in one column and one colour, however many other commits are listed in between.
So where a line meets a commit is where it really starts or ends.

| Drawn | Meaning |
| --- | --- |
| `❯` | the commit that is checked out (HEAD), in the column left of the labels; the selected commit is the highlighted row |
| ` main ` | the branch checked out, its name in reverse video, in its own colour; none on a detached HEAD, where the `❯` alone says where you are |
| green `●` before the labels | a picked commit (see [Picking and squashing commits](#picking-and-squashing-commits)) |
| `●` | a commit; `◉` when selected |
| `◆` | a merge commit, with more than one parent; `◈` when selected |
| `○` | uncommitted changes (see [Uncommitted changes](#uncommitted-changes)) |
| `─╮` | a line leaving a merge for a branch that was merged in |
| `─╯` | a branch's line arriving at the commit it was started from |
| `─┴─` | another branch arriving at the same commit, with one beyond it |
| `─┤` | a branch ends at this commit and another one, merged here, begins — both in one column, which is what a run of pull requests looks like |
| `├─◆` | a merge whose other parent is on a line that was already there, as when main is merged into a branch |
| `─│─` | a line crossing one it has nothing to do with |

Gitraffe draws this itself instead of showing `git log --graph`. Git puts each
connection on a row of its own between the commits, and folds a branch's line into
its neighbour as soon as the branch has no more commits — rows above the commit it
was branched from, so the branch looks as if it starts out of the side of a line.
The commits are listed in the same order git's graph lists them.

## Merged branches

Git does not store a branch name on a commit — a branch is only a movable pointer,
so deleting it erases the name. Gitraffe recovers it from the merge commit instead:
the auto-generated subject (`Merge pull request #33 from you/add-feature`, or
`Merge branch 'add-feature'`) holds the name, and the merge's second parent is the
branch's tip. That name is shown at the tip in a dimmer colour than live branches.

This only works for real merge commits. Squash and rebase merges keep no second
parent and no branch name, and fast-forwards create no merge commit at all — for
those the name is genuinely gone from the repository.

Set `merged_branch` in your theme to restyle these labels.

## Graph lane colours

Each branch in the graph gets its own colour, so you can follow one from the row it
splits off to the row it merges back. The trunk keeps the theme's `graph` colour, and
the branches fanning out to its right take a colour each from a fixed palette that
repeats once a repository has more than six branches open at once.

The colour follows the *branch*, not the column it is drawn in. Those are not the same
thing: a column one branch has finished with is used again by an unrelated one further
down, so colouring by column would give two unrelated branches the same colour. A
branch here means a commit and the first parents it leads back through; a line takes
the colour of the branch at its upper end, and the stroke from a merge to the branch
it merged in takes that branch's.

Press `L` to turn it off and render the whole graph in the theme's `graph` colour, the
way it looked before. The key works whichever panel has focus, and the setting is
remembered for next time (see [Remembered preferences](#remembered-preferences)) —
it is not written to your theme file.

The colours are deliberately not theme keys: most bundled themes already leave the
optional ref colours unset, so six more would in practice be six more nobody sets.
A theme that paints a light `background` gets darker versions of the same six
instead, since the usual ones are pastels made for dark backgrounds.

## Branch colours

Refs are coloured by what they are:

| Ref | Colour | Theme key |
| --- | --- | --- |
| Local branch (`main`) | green | `local_branch` (defaults to `date`) |
| Remote-tracking branch (`origin/main`) | blue | `branch` |
| Tag (`v1.0`) | yellow | `tag` |
| Merged-and-deleted branch | dim grey | `merged_branch` |
| Checkpoint (`entire/checkpoints/v1`) | pink | `checkpoint` |
| Stash (`stash/lunch`) | orange | `stash` |
| Ahead count (`↑3`) | cyan | `ahead` (defaults to `author`) |
| Behind count (`↓1`) | red | `behind` (defaults to `diff_del`) |

A file in conflict (see [Conflicts](#conflicts)) has colours of its own for its two
sides and the base between them: `conflict_ours` for the branch checked out (defaults
to `branch`), `conflict_theirs` for the side coming in (defaults to `hash`), and
`conflict_base` (defaults to `help`).

Local and remote are told apart by their full ref path, so a local branch called
`feature/foo` is never mistaken for a branch `foo` on a remote named `feature`.
`origin/HEAD` is hidden, since it only ever duplicates the remote's default branch.

A checkpoint is a branch an AI coding agent saves snapshots of its session to, such as
Entire's `entire/checkpoints/v1`. Any branch, local or remote, with `checkpoints` or
`checkpoint` as one part of its name counts as one. Checkpoints are listed after the
tags, in a pink no other label or graph lane uses, so they are not mistaken for
someone's work. A theme that paints a light `background` gets a darker pink.

The newest stash is labelled `stash/` and the name it was stashed under, or plain
`stash` when it was given none, in an orange of its own after everything else: it is
no branch, and cannot be checked out. A light `background` gets a darker orange.

Existing themes need no changes — `local_branch` falls back to that theme's `date`
colour, so the pairing stays coherent whatever palette you use.

## Themes

Colours come from a YAML file with a `colors:` section. Any key you leave out keeps
its default, so a theme only needs the colours it changes (keys are listed in
[Branch colours](#branch-colours) and in the bundled themes):

```yaml
colors:
  branch: "#7aa2f7"
  selected_bg: "#2f334d"
```

`background` is the one key the default leaves empty: without it, gitraffe draws on
your terminal's own background, so a theme's colours have to suit whatever that is.
With it, the theme paints the whole screen and looks the same in any terminal.
`default-light` sets it, which is what lets it be light grey on a dark terminal.
Text with no colour of its own (the repository name, diff context lines) is then
drawn in `foreground`, which defaults to the `message` colour: the terminal's own
text colour suits its background, not the theme's.
### Picking a theme

Press `t` to list the themes and pick one. Moving through the list shows each theme
straight away; `Enter` keeps it and `Esc` puts back the one you had. Your pick is
saved and used every time gitraffe starts.

The list holds the default colours, the themes that ship with gitraffe
(`default-light`, Atom One Dark and the Tokyo Night variants), and your own themes
(marked *yours*):

- any `.yml` file in a `themes` folder in your config directory, listed by file
  name. One named like a bundled theme replaces it, so copying a bundled theme
  there is how to tweak it.
- your `theme.yml`, if you have one (see below).

Your config directory is `%APPDATA%\gitraffe` on Windows,
`~/Library/Application Support/gitraffe` on macOS and `~/.config/gitraffe` on
Linux. The pick is saved there as `settings.yml`, never into `theme.yml`, so picking
a theme can't overwrite colours you wrote by hand. Each theme is read again as you
move onto it, so after editing one, reopen the list to see the change.

### Other ways to set a theme

- **`theme.yml`:** save a theme as `theme.yml` in your config directory. It is used
  when you haven't picked a theme with `t`; once you have, the pick wins, and
  `theme.yml` stays in the list to switch back to. If this file can't be read,
  gitraffe starts with the defaults and records why in `gitraffe.log`.
- **One run:** `gitraffe --theme path/to/theme.yml`, which takes precedence over
  both. Because you named the file, problems stop gitraffe with an error instead: a
  missing file, invalid YAML, or a misspelt key.

The `themes/` folder in this repository holds the bundled themes;
they're built into the binary, so they are in the list however you installed it.

## Ahead and behind

The branch in the info box shows how it differs from its upstream: `↑3` means three
local commits not yet pushed, `↓1` means one commit on the remote you haven't pulled.

A branch that hasn't been pushed with `-u` (or whose remote branch was deleted) has no
upstream to compare with, but it is still ahead: `↑` then counts its commits that no
remote has yet. It never shows `↓`, since there is nothing to be behind.

The counts compare against your remote-tracking branches as of your last fetch, so
press `f` (see [Fetching](#fetching)) to bring them up to date, and `P` to push what is
ahead (see [Pushing](#pushing)).
Nothing is shown when the branch is in sync, on a detached HEAD, or in a repository
with no remote.

## Tag sync

A tag that exists on only one side is marked (colour already says "tag", so the
mark is a symbol instead):

| Label | Meaning |
| --- | --- |
| `v1.0` | On your machine and on a remote — in sync |
| `v1.0↑` | Only local — not pushed to any remote |
| `v1.0↓` | Only on a remote — not fetched |

Tags are compared by name *and* commit, so a tag that was moved shows at both ends:
`↑` where it now points locally, `↓` where the remote still has it.

Pressing `P` on a commit with a tag marked `↑` offers to push that tag (see
[Pushing](#pushing)).

Git keeps no remote-tracking copy of tags the way it does for branches, so this has
to ask each remote with `git ls-remote`. That runs in the background on startup,
never prompts for credentials, and gives up after 15 seconds. Until every remote has
answered — or if there is no remote, or one can't be reached — tags stay unmarked
rather than all appearing unpushed.

## Updating

Gitraffe checks for a newer release on startup and shows it in the title bar.
Press `U` to install it — you'll be asked to confirm, and gitraffe quits once the
download finishes so the new binary can take its place. Restart to pick it up.

The same thing works without the TUI:

```bash
gitraffe --update
```

A copy installed with winget is updated by winget instead. There, `U` and
`gitraffe --update` download nothing and name the command to run:

```bash
winget upgrade sevenam.gitraffe
```

winget would otherwise be left with a file it no longer recognises, and refuse to
upgrade or uninstall it. It gets a release once its submission has been reviewed, so
it can be a day or two behind the version gitraffe says is available.

## The log file

Gitraffe writes a log of what it did — starting, the repository it opened, the theme,
and anything that went wrong — to `gitraffe.log` in your cache directory:

| OS | Where |
| --- | --- |
| Windows | `%LOCALAPPDATA%\gitraffe\gitraffe.log` |
| macOS | `~/Library/Caches/gitraffe/gitraffe.log` |
| Linux | `$XDG_CACHE_HOME/gitraffe/gitraffe.log`, or `~/.cache/gitraffe/gitraffe.log` |

If there is no cache directory, it is written to the current directory instead. It
holds nothing that leaves your computer; attach it to an issue if gitraffe misbehaves.

The log is capped by size. Once it reaches 1 MiB it is renamed to `gitraffe.log.1`,
replacing any older one, and a new `gitraffe.log` is started, so the two together never
hold much more than 2 MiB and nothing older than the previous file is kept. This is
checked when gitraffe starts and while it runs. Both files can be deleted at any time.

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Style definitions for nice terminal layouts
- [go-git](https://github.com/go-git/go-git) - Pure Go implementation of Git
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components for Bubble Tea

### Keeping them up to date

[Renovate](https://docs.renovatebot.com/) runs from `.github/workflows/renovate.yml`, daily at
04:00 UTC or on demand, as a GitHub Action in this repository: no app is installed. What it does is
in [`renovate.json5`](renovate.json5):

- **Updates land in one batch a week**, Monday morning. The daily runs in between let a security
  fix or an automerge waiting on CI through without waiting six days.
- **Workflow actions automerge** (minor and patch) once CI is green.
- **Go modules are reviewed by hand**, grouped: the `golang.org/x` modules together, and Bubble
  Tea, Lip Gloss and Bubbles together. `go mod tidy` runs on each.
- **The Go toolchain** (`go.mod`'s `go` line, which CI and the release build read) gets its own
  pull request. So do majors, always reviewed.
- The **Dependency Dashboard** issue lists everything pending.

Each pull request runs the same checks as any other, so a breaking update shows up red.

**One-time setup.** Renovate acts on the repository as a user, so it needs a token of its own;
`GITHUB_TOKEN` will not do, because pull requests it opens start no workflows, leaving them without
CI. Create a fine-grained token at <https://github.com/settings/personal-access-tokens/new>, for
**only this repository**, with Contents, Pull requests, Issues and Workflows each set to Read and
write, and save it under Settings → Secrets and variables → Actions as `RENOVATE_TOKEN`. Until it
exists the workflow skips with a warning instead of failing. Also worth switching on, under
Settings: **Allow auto-merge** and **Automatically delete head branches** (General), and
**Dependabot alerts** (Advanced Security), which is what lets security fixes skip the weekly window.

To check it: Actions → **renovate** → Run workflow, with the dry-run box ticked. It opens nothing
and its log lists each update it would have made.

## Release

Bump version number in `main.go`:

```go
const (
	appName = "Gitraffe"
	version = "0.4.1"
)
```

```bash
git tag v0.1.0 origin/main
git push --tags
```

Add a section for the version at the top of `RELEASE-NOTES.md` in the same commit as
the version number: the winget package links to it.

### winget

The tag's release run ends with a `winget` job that opens a pull request to
[microsoft/winget-pkgs](https://github.com/microsoft/winget-pkgs), which is how a
version gets into winget as `sevenam.gitraffe`. Microsoft reviews it, usually within a
day or two.

The job needs a repository secret named `WINGET_TOKEN`: a classic personal access token
with the `public_repo` scope, belonging to the account that holds the fork of
`winget-pkgs`. Without the secret the job does nothing and says so. When the token has
expired the job fails; the GitHub release is already made by then and is not affected.

## License

MIT License - see [LICENSE](LICENSE) file for details.
