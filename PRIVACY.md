# Privacy policy

Last updated: 14 December 2026. This policy covers gitraffe 0.50.0 and later.

Gitraffe is a git history viewer that runs in your terminal. It has no accounts, no
servers of its own, no analytics and no telemetry. Nothing it reads or stores is sent to
its author or to anyone else. Below is everything it reads, keeps and sends, so you can
check that for yourself.

## Your repositories

Gitraffe reads the repositories you open: commits, branches, tags, diffs, file contents
and the state of the working tree. It does this by running the `git` installed on your
machine. That content is shown on screen and kept in memory while gitraffe runs. It is
not copied anywhere or kept after gitraffe exits, except as described under
[Files on your computer](#files-on-your-computer).

Gitraffe changes a repository only when you ask it to with a key press: staging,
committing, stashing, discarding, switching or creating a branch, merging, cherry-picking,
deleting a branch, and resolving conflicts. The [README](README.md) describes each one.
If you set `editor:` in `settings.yml`, `e` opens a file in that program, and what the
program does is up to the program.

## Files on your computer

Gitraffe writes three kinds of file, and all of them stay on your computer.

**Settings: `settings.yml`**, in gitraffe's config folder:

| System | Folder |
| --- | --- |
| Windows | `%APPDATA%\gitraffe` |
| macOS | `~/Library/Application Support/gitraffe` |
| Linux | `$XDG_CONFIG_HOME/gitraffe`, or `~/.config/gitraffe` |

It holds the choices you made in the app (theme, view toggles) and `recent_repos`,
the paths of up to 10 repositories you opened most recently, which the `O` box offers
again. Settings you write yourself (`auto_refresh`, `auto_fetch`, `editor`) are kept in
the same file. You can also put a `theme.yml` and a `themes` folder in this folder;
gitraffe only reads those.

**Log: `gitraffe.log`**, in gitraffe's cache folder:

| System | Folder |
| --- | --- |
| Windows | `%LOCALAPPDATA%\gitraffe` |
| macOS | `~/Library/Caches/gitraffe` |
| Linux | `$XDG_CACHE_HOME/gitraffe`, or `~/.cache/gitraffe` |

If the system has no cache folder, the log is written to the folder gitraffe was started
in. The log is a record for diagnosing problems. It can contain repository paths, file
paths, branch and theme names, counts of commits, and error messages from git, including
the stderr of a failed fetch. It holds no file contents or diffs. Gitraffe never writes
credentials to it, but git's error messages can quote a remote's URL, so a URL with a
password or token written into it can end up there. The log is never sent anywhere. If you attach it to a bug report, read it first and remove anything
you do not want to share.

**Updates:** when you install an update with `U` or `gitraffe --update`, the new binary
and a short script that swaps it in are written to a temporary folder for as long as
the swap takes.

## Network activity

Gitraffe connects to two kinds of place: the git remotes you configured, and GitHub to
check for a newer release of gitraffe.

### Your git remotes

All of this goes through `git` to the remotes configured in the repository you opened.
Gitraffe has no other way to reach them.

| What | When | Sends |
| --- | --- | --- |
| `git ls-remote --tags` to each remote | When a repository is opened or switched to, and after an automatic fetch | Nothing from your repository; it asks which tags the remote holds, to mark tags that are not pushed |
| Fetch | When you press `f`, and on a timer only if you set `auto_fetch` in `settings.yml` (off by default) | Only what git's protocol uses to work out what to download, such as the IDs of commits you already have |
| Pull | When you press `p` | The same as a fetch; your branch is then updated locally |
| Push | When you press `P` and confirm | The one branch or tag you chose, with its commits |

Gitraffe runs these with prompts turned off, so a remote that wants a password fails
rather than asking.

### Credentials

Gitraffe never asks for, reads, stores or sends credentials. Git authenticates to your
remotes in the way you set it up: your SSH keys and agent, or your git credential
helper (for example Git Credential Manager). Gitraffe does not see what they supply.

### Checking for updates

Each time gitraffe starts, it sends one request to GitHub's public API,
`https://api.github.com/repos/sevenam/gitraffe/releases/latest`, to find out whether a
newer version exists. The request carries no identifier, account, repository or usage
data. As with any web request, GitHub receives your IP address and the HTTP client's
standard user agent; [GitHub's privacy statement](https://docs.github.com/site-policy/privacy-policies/github-general-privacy-statement)
covers what GitHub does with them. The result is shown in the title bar and nowhere
else.

When you press `U` and confirm, or run `gitraffe --update`, gitraffe downloads the new
release from GitHub. A copy installed with winget downloads nothing this way; it tells
you to run `winget upgrade sevenam.gitraffe` instead.

This check cannot be turned off at the moment.

### Opening pages in your browser

`o` opens a pull request page, or a page to start one, on GitHub or Azure DevOps. The
address is built from the repository's remote URL and commit subjects. Gitraffe hands it
to your web browser and sends nothing itself.

### Clipboard

`y` copies text, such as a commit hash or a patch, to your clipboard. Gitraffe does not
read the clipboard.

## How long data is kept, and deleting it

Gitraffe keeps nothing outside your computer, so there is nothing for anyone else to
keep or delete.

On your computer:

- `settings.yml` is kept until you change or delete it. Deleting the file, or any key
  in it, puts that setting back to its default. `recent_repos` never holds more than 10
  paths.
- `gitraffe.log` is kept until you delete it, and grows over time. Deleting it at any
  time is safe; gitraffe starts a new one on its next run.
- Uninstalling gitraffe (for example `winget uninstall sevenam.gitraffe`) removes the
  program but not these two folders. Delete the config folder and the cache folder above
  to remove everything gitraffe wrote.

## What you control

- **What gitraffe opens:** only the repositories you open or pass on the command line.
- **Remote access:** fetch, pull and push happen only on a key press. Automatic fetching
  is off unless you set `auto_fetch`. Removing or changing a repository's remotes
  changes where git connects.
- **Automatic reloads:** `auto_refresh: 0` in `settings.yml` stops gitraffe from checking
  the open repository for changes on a timer. This check is local and uses no network.
- **Remembered repositories:** delete `recent_repos` from `settings.yml`, or the whole
  file.
- **The log:** delete `gitraffe.log` whenever you like.

## Changes to this policy

When what gitraffe reads, stores or sends changes, this file changes in the same
release, and [RELEASE-NOTES.md](RELEASE-NOTES.md) says so. This page always describes
the latest release; its history is in the repository's commit history.

## Contact

Questions about privacy can be asked in a
[GitHub issue](https://github.com/sevenam/gitraffe/issues).
