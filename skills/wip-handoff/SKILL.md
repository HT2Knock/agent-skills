---
name: wip-handoff
description: Move in-progress work from one machine to another and start an autonomous OpenCode session there, before the first machine sleeps. Use when the user says to move the wip over, hand it off, continue on the other machine, or to run the flow in reverse.
---

# WIP handoff

One host stays on; the other sleeps. When work must outlive the sleeping host,
snapshot the dirty tree, push the snapshot to the other host, and launch a
detached OpenCode run there. The source session drives every step over ssh. Only
the change travels; each side keeps its own repo.

## 1. Name the two hosts

Take both names from the user's words. When the user names none, use `macbook`
as the source and `knockon` as the target.

```bash
SOURCE=macbook
TARGET=knockon
```

Use the names in the commands and in the report only. Do not put a machine name
in `HANDOFF.md` or in a commit message, so the flow runs in the reverse
direction without an edit.

## 2. Push the snapshot (source host)

```bash
~/.agents/skills/wip-handoff/scripts/push-wip.sh --repo <path> <topic>
```

The script turns the working tree, tracked and untracked, into one commit and
pushes it to `refs/heads/wip/<topic>`. Ignored files stay out. The source tree
and index are unchanged. Done when it prints `pushed wip/<topic> to <target>`.

`--dry-run` records nothing and pushes nothing, so it never blocks a later push.

No remote, a private repo, or work that stays on the tailnet: push straight to
the target with `--target "$TARGET:<target repo path>"`. Prefer that for personal
work; it is faster and it stays off shared remotes.

When the repository has no remote at all, give it one on the target first:

```bash
ssh "$TARGET" 'git init --quiet --bare ~/wip/<repo>.git'
~/.agents/skills/wip-handoff/scripts/push-wip.sh --repo <path> \
  --target "$TARGET:~/wip/<repo>.git" <topic>
```

## 3. Pick up and launch (target host, driven over ssh)

Every step runs from the source host, over `ssh "$TARGET"`.

1. Ensure the clone exists. The clone root in the current setup is
   `~/workspace/github.com/<owner>/<repo>`. Ask when the target uses another
   layout.

```bash
ssh "$TARGET" 'test -d <clone> || git clone <url> <clone>'
```

2. Create the worktree from the snapshot. The push above put it at
   `refs/heads/wip/<topic>`. If the snapshot went to a remote instead, run
   `git fetch origin` first and base the worktree on `origin/wip/<topic>`. A bare
   repository from the step above takes the same command, with its own path.

```bash
ssh "$TARGET" 'git -C <clone> worktree add -b continue/<topic> \
  /tmp/wip-<topic> refs/heads/wip/<topic>'
```

Done when `ssh "$TARGET" 'git -C /tmp/wip-<topic> status --short'` prints
nothing.

3. Write one handoff document, `HANDOFF.md`, into `$TMPDIR` on the source host.
   It is the run's only context: what is done, verified facts with exact values,
   what remains, and which skills to load. One document, not two. Use
   host-relative paths, so the text stays true on either machine.

4. Copy it into the worktree and launch a detached run. Detached means it
   survives the source host sleeping and the ssh session ending:

```bash
scp -q "$TMPDIR/HANDOFF.md" "$TARGET:/tmp/wip-<topic>/HANDOFF.md"
ssh "$TARGET" 'cd /tmp/wip-<topic> && \
  nohup setsid opencode run --auto --title "<topic>" "$(cat HANDOFF.md)" \
  </dev/null > /tmp/wip-<topic>.log 2>&1 & sleep 5; pgrep -f "opencode run --auto"'
```

`--auto` approves permissions, which headless runs need. Done when a pid prints;
a minute later `ssh "$TARGET" 'wc -c /tmp/wip-<topic>.log'` shows the log
growing.

The run works, commits to `continue/<topic>`, and pushes. Merge that branch in a
later session.

## 4. Clean up

```bash
ssh "$TARGET" 'git -C <clone> worktree remove /tmp/wip-<topic>'
git -C <path> push origin --delete wip/<topic>       # pushed to a remote
git -C <path> update-ref -d refs/heads/wip/<topic>   # pushed straight to a host
```

Done when `ssh "$TARGET" 'git -C <clone> worktree list'` shows only the main
worktree.

## Reference

The rationale, the one rsync case, the performance numbers, and the failure
modes are in [reference.md](reference.md).
