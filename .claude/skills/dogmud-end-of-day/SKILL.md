---
name: dogmud-end-of-day
description: Use at the end of a working day or session, when the owner signs off, says EOD, or asks to wrap up. Covers the archive sweep of specs and plans (shipped to completed/, dropped to abandoned/, references repointed), the repo-root tidy, the daily disk check (60 GB warning, Go build cache, session scratchpads), the C:\tmp and C:\gotmp sweep, and the handoff memory with the index kept to area pointers.
---

This skill is the owner's end-of-day SOP (ruled 2026-09-25). It keeps
`docs/superpowers/specs` and `docs/superpowers/plans` holding only live work,
keeps the repo root free of stale screenshots, keeps the shared scratch
directories from filling C:, and leaves a handoff the next session can start
from. Run all four parts every EOD, even when a part turns out to have nothing
to do.

## 1. Archive sweep: specs and plans

The top level of each folder holds only LIVE work. Everything else moves:

| Destination | What goes there |
|---|---|
| `completed/` | Work whose PR merged. Superseded notes whose successor shipped go here too, beside it |
| `abandoned/` | Work that was dropped or will never be built, per its own banner or an owner ruling |
| stays at top | An arc spec whose arc is still open, a spec or plan in progress, or a spec that covers an open follow-up chunk |

**Prove shipped from git, never from memory.** The first first-parent commit
on master that touches a file is the merge that brought it in:

```bash
git log --first-parent master --reverse --format='%h %ad %s' --date=short -- <path> | head -1
```

A plan can land before its work does (a PR can carry the plans for later
PRs), so check that the PR that shipped the WORK merged too:
`gh pr list --repo pruuk/DOGMud --state merged --search "<n>"`. An arc spec
stays at the top until the arc's LAST piece ships; read its roadmap or its
own open-items section to decide.

**Move with `git mv`, then repoint every reference.** Moved paths are cited
from Go comments, test constants, content YAML comments, tools, skills,
`context.md` files and `docs/README.md`. List the stale ones:

```bash
git grep -nF -f moved.txt -- . ':!docs/superpowers/specs/completed/*.md' ':!docs/superpowers/plans/completed/*.md' \
  | grep -vE "completed/(<moved names, |-joined>)"
```

- `specs/<name>` and `plans/<name>` rewrite to `specs/completed/<name>`. The
  rewrite is idempotent.
- Bare-filename relative links (`](name.md)`) need a hand fix.
- **Links FROM moved files break too.** A moved spec that links a sibling
  which stayed at the top now needs `../`; a moved plan's `../specs/x` becomes
  `../../specs/completed/x`. Run a relative-link check over every tracked
  `.md` and fix only the breaks this move caused; leave pre-existing ones.

⚠️ Git Bash `sed -i` strips every CR from the files it touches, even for a
within-line substitution. That is harmless only where the index stores LF
(`git ls-files --eol` shows `i/lf`), because `core.autocrlf` restores CRLF on
checkout. Check it before trusting a `sed` pass, and use the Edit tool on any
file whose index is CRLF. Either way, `git diff --numstat` must show only the
lines you meant to change.

**Skeptics review reports are kept (owner, 2026-12-10).** The reports in
`specs/skeptics-reviews/` and `plans/skeptics-reviews/` are records, never
clutter: the sweep never deletes them, whatever state their spec or plan is
in. (On 12-10 two were found deleted and uncommitted in the main checkout;
the owner had them restored.) A `skeptics-reviews/diff-*.md` dump at a
worktree's root is a review input, not a report, and goes with the worktree.

`_datafiles/config.yaml` is an ordinary tracked file; a moved path cited there
is edited in place like any other doc. Local-only settings live in the
gitignored `config-overrides.yaml` (`dogmud-balance-config`).

Afterwards run the guard tests whose constants name spec paths
(`go test -count=1 -run 'Identifier|WireFreeze|ConsistentAttack' .`) and
`gofmt -l` on any touched Go file.

## 2. Repo-root tidy

- **Screenshots and loose images** older than today move to
  `_archive/screenshots/` (gitignored). TODAY'S stay: the owner drops fresh
  screenshots in the root for Claude to read. Never overwrite an archive entry
  of the same name; skip it and say so.
- **Stray logs or scratch files** in the root move to `_archive/logs/` or
  `_archive/notes/`.
- **Never delete or move a binary** (`*.exe`). They are build outputs the
  owner may be running, and killing or replacing the owner's server is a
  tripwire. List them if they look stale; do not act.
- **Never touch `novel/`**, `.mcp.json` or `.claude/settings.local.json`.
- Anything untracked and unrecognised: report it, do not move it.

## 3. Disk check and scratch sweep

Owner, 2026-09-29: `C:\tmp` fills rapidly across projects (DOGMud worktrees,
boot checks, review scratch, and Ballistic's cargo `*-target` dirs, which
alone reached 12 GB in four days). Owner, 2026-10-20: C: reached 0 bytes and
broke builds in two projects; the EOD now measures the disk every day. That
day the culprits were the Go build cache (72 GB) and Claude session
scratchpads (104 GB, one of them holding 78 GB of another project's cargo
targets), not `C:\tmp` (15 GB). Scratchpads are NOT reliably auto-cleaned.
Measure each time; the `reference-go-build-cache-fills-c-drive` memory has
the history.

Several sessions share these directories, some of them live. **Age and git
state decide, never the name.**

**First, the disk report** (PowerShell; read-only):

```powershell
"C: free {0:N1} GB" -f ((Get-PSDrive C).Free/1GB)
foreach ($p in @("$env:LOCALAPPDATA\go-build", "$env:LOCALAPPDATA\Temp\claude\1028a153ef5b922d", "$env:LOCALAPPDATA\Temp\claude\C--Users-Calabe-Davis-workspace-DOGMud", "$env:LOCALAPPDATA\Temp\claude\c--Users-Calabe-Davis-workspace-DOGMud", "C:\tmp", "C:\gotmp")) {
  if (Test-Path $p) { $s = (Get-ChildItem $p -Recurse -Force -File -ErrorAction SilentlyContinue | Measure-Object Length -Sum).Sum; "{0,8:N1} GB  {1}" -f ($s/1GB), $p }
}
```

**Below 60 GB free, say so at the top of the EOD report to the owner**, with
the sizes above, before anything else. The steps below usually recover the
DOGMud share; if C: is still under 60 GB after them, the rest belongs to
other projects (CritBench's `target/` and `record-cache`, other sessions'
scratchpads): report it, do not delete it.

1. **DOGMud worktrees under `C:\tmp`.** From the main checkout, `git fetch
   origin`, then for each `C:/tmp/...` row of `git worktree list`:
   - remove it (`git worktree remove <path>`, then delete the branch with
     `git branch -d`) only when `git -C <path> status --porcelain` prints
     nothing AND its HEAD is merged (`git merge-base --is-ancestor HEAD
     origin/master`, run in the worktree). A detached-HEAD worktree follows
     the same rule.
   - otherwise leave it and list it in the handoff with its branch: an
     unmerged or dirty worktree is someone's live work, this session's or
     another's.
   - Windows can hold a lock on a removed worktree's folder; if `git worktree
     remove` fails, `Remove-Item -Recurse -Force` the folder in PowerShell,
     then `git worktree prune`. A folder that still will not go is left for
     the next EOD.
2. **Any other directory with a `.git` inside** (another repo's worktree or
   clone, e.g. Ballistic's): leave it and report it. Only that repo's own
   session can judge it.
3. **Cargo target dirs** (a `CACHEDIR.TAG` at the top, no `.git`): delete when
   the folder was not written in the last 24 hours. A newer one may be a
   build in progress in another session.
4. **Everything else in `C:\tmp`** (scratch dirs and loose files with no
   `.git`): delete when last written more than two days ago. Newer ones stay:
   another session may be using them today.
5. **`C:\gotmp`**: delete `go-build*` dirs older than one day (Go failed to
   auto-clean them).
6. **Go build cache** (`%LOCALAPPDATA%\go-build`): over 20 GB, run
   `go clean -cache`. It only costs the next build of each Go project a slower
   first run; no source or module is touched. Skip it while a Go build or test
   run of another session is in progress (ask it, or wait).
7. **DOGMud's own session scratchpads** (under `%LOCALAPPDATA%\Temp\claude\`:
   the folder your own scratchpad path names, `1028a153ef5b922d` since at
   least 2026-11-13, and the older `C--Users-Calabe-Davis-workspace-DOGMud`
   folder in either case of the leading `c`; read the current name off your
   scratchpad path rather than trusting this list): delete each session
   folder not written in the last two days.
   Never delete the current session's folder, and never delete a folder a
   running process still writes to (a dev server or test log inside it; check
   `Get-CimInstance Win32_Process` command lines for the folder's id before
   deleting). Never touch another project's scratchpad folders: that
   project's own EOD owns them.

8. **Leftover follower processes: list them and ask the owner** (owner,
   2026-10-27). Playtest seats and log watches leave `tail.exe -f` and
   `mudagent.exe` processes running after their session ends, and they pile
   up across days. List every `tail.exe` or `mudagent.exe` started more than
   a day ago, with its PID, start date and full command line (PowerShell:
   `Get-CimInstance Win32_Process -Filter "Name='tail.exe' OR
   Name='mudagent.exe'"`), say which project and folder each follows, and ask
   the owner whether to stop them. Stop only the ones the owner says yes to,
   by PID, after re-reading each PID's command line (a PID can be reused).
   Never stop one without asking, and never by name. Describe each from its
   full command line, not a truncated one.

9. **Security-advisory forks on GitHub: delete them once merged** (owner,
   2026-12-10: "I don't want random extra repos in my repo list if we're
   done with them"). A security advisory's temporary private fork shows up
   in the owner's repo list as `pruuk/DOGMud-ghsa-<id>`. Five sat there
   for up to three weeks after their fixes merged and deployed. List them:

   ```bash
   gh repo list pruuk --limit 200 --json name --jq '.[].name' | grep '^DOGMud-ghsa-'
   ```

   For each one, fetch it (the main checkout has a git remote for each; see
   `git remote -v | grep ghsa`) and check that every branch is on master:
   `git merge-base --is-ancestor <remote>/<branch> origin/master`. When all
   are merged, delete the fork (`gh repo delete pruuk/<name> --yes`) and
   its remote (`git remote remove <remote>`). That needs the `delete_repo`
   scope; if `gh` refuses, ask the owner to run
   `! gh auth refresh -h github.com -s delete_repo`. A fork with an
   unmerged branch is live work: leave it and name it in the handoff.
   Deleting the fork leaves the advisory itself as a private draft record;
   publishing an advisory is the owner's call, never part of the EOD.

Before building anything large in a scratchpad (a `CARGO_TARGET_DIR`, a full
copy of the repo), remember it is not cleaned for you: delete it when the
work it served is merged.

Mechanics, from the traps already hit:
- Files locked by running processes fail to delete; skip them and carry on.
  **Never stop or kill a process to free a lock** (the owner runs their own
  server on this machine).
- Keep the deletion and the size report in separate calls: a `Remove-Item`
  script that also formats sizes (`/1GB,2`) trips a path-safety scanner and
  the whole call is blocked.
- Never delete under `C:\Users\<user>\workspace\`, and never delete the
  current session's own scratchpad or worktree.

Report in the handoff: C: free before and after, the go-build and
scratchpad sizes before and after, how many worktrees and scratchpads were
removed, and every item left with its reason.

## 4. Handoff

**First, settle every issue today's merges named** (owner, 2026-11-21). PRs
say "Part of #N", so nothing closes on its own; on 2026-11-21 an audit of 185
open issues found finished work still open. List the issues named by PRs
merged today that are still open:

```bash
for pr in $(gh pr list --repo pruuk/DOGMud --state merged --search "merged:>=$(date +%F)" --json number --jq '.[].number'); do
  gh pr view $pr --repo pruuk/DOGMud --json title,body --jq '.title+"\n"+.body' | grep -o '#[0-9]\+' | tr -d '#'
done | sort -un | while read n; do
  gh issue view $n --repo pruuk/DOGMud --json number,state,title --jq 'select(.state=="OPEN") | "#\(.number) \(.title)"' 2>/dev/null
done
```

Check each against master (its asks, checkboxes and widening comments). If
it is finished, close it with a line naming the PR. If it moved, comment what
landed and what is left. If it was only mentioned, do nothing (the
`dogmud-shipping` skill, "After every merge", has the commands). Name the
issues closed and commented in the handoff.

Write or update the day's `project-session-handoff-YYYY-MM-DD` memory:
what merged, what is open and on which branch, what is waiting on someone
else, the issues filed or closed today, and every trap the day found.

**Status lives in `status.md`, never in `MEMORY.md`** (owner, 2026-09-28).
The memory index is pointers only, so it stops overflowing:

- Rewrite the "Now" section of the `status` memory (`status.md`): what is
  in flight, what merged, and open owner calls. Retired lines move to
  `STATUS-ARCHIVE.md` under a dated heading.
- **Bugs and planned work live in GitHub issues, not memory** (owner,
  2026-10-05). Every defect or idea found today that is not already an issue
  gets filed (`gh issue create --repo pruuk/DOGMud`, `bug` or `enhancement`
  plus an `area:*` label; `owner-decision` when it needs a ruling; milestone
  `1.0` when it blocks 1.0). `status.md` and the handoff cite issue numbers instead of
  restating bugs. Exploit-class defects live on master stay out of public
  issues: tell the owner and use a private security advisory.
- In `MEMORY.md`, update only the one "Start here" line so it links the new
  handoff. **The index holds area pointers only** (owner, 2026-11-06): a new
  memory file does not get its own index line by default. Never paste
  status, tables or long trap text into the index. Long trap text belongs in
  a topic file such as `reference-standing-traps.md`. Where new files go
  instead:
  - A new owner ruling gets its own `feedback-*` file plus one line in the
    matching rulings topic file in the memory folder:
    `rulings-combat-mobs-lighting`, `rulings-quests-content-economy` or
    `rulings-web-client-and-builder`. It gets an index line only when it is a
    process tripwire that must be seen every session.
  - A playtest's harness lessons go into the `dogmud-playtesting` skill (the
    standing ones, verified against master) and one line in
    `reference-playtest-harness-lessons`, never the index.
- Check the index before finishing. These must print nothing, and the size
  must stay well under 17 KB:

  ```bash
  awk 'length > 220 {print NR": "length}' MEMORY.md
  wc -c MEMORY.md
  ```

  Shorten any over-long line by moving its detail into the topic file it
  points at.

Other sessions write to the same memory folder. Edit `status.md` and
`MEMORY.md` with the Edit tool on the lines you own; do not rewrite another
session's lines.

## Commit

The archive sweep is its own commit on the working branch (or a
`chore/eod-archive-<date>` branch off master when no branch is open), with
named paths only. The message states how many moved to each destination, why
anything stayed at the top, and that the link check found no new breaks.
