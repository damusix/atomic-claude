# Retros


A retro is a look back at a work session to fix what went wrong, so it doesn't happen again. Run `/retro` at the end of a session. Atomic spots where you had to correct the agent, repeat yourself, or watch something fail, and proposes a concrete fix, like a new rule in `CLAUDE.md`. You approve each fix; nothing changes on its own.

```
/retro            review this session
/retro <focus>    review one part of it, e.g. /retro review loops
```

## How a retro runs


```mermaid
flowchart TD
    Start["/retro"] --> Q{"Did you ask for<br/>past sessions?"}
    Q -->|no| Now["Read this session"]
    Q -->|yes| Hist["Export past sessions<br/>(atomic retro extract)"]
    Now --> Find["Find friction:<br/>corrections, repeated asks, failures"]
    Hist --> Find
    Find --> Prop["Propose fixes,<br/>each with its evidence"]
    Prop --> You{"You decide<br/>each one"}
    You -->|accept / modify| Apply["Apply and verify"]
    You -->|skip| Rec
    Apply --> Rec["Record decisions in<br/>~/.atomic/retro-runs/"]
```


## What a proposal looks like


Each proposal names the evidence, the file to change, and the exact change. Illustrative: a proposal from a session in `shop-api`, the example repo of the fictional Acme Coffee shop, at `/Users/you/acme/shop-api`:

```
1. You corrected the test command twice.
   Evidence: "I said python3 -m unittest. There is no pytest in this repo."
   Target:   CLAUDE.md
   Change:   + Run tests with `python3 -m unittest`. This repo has no pytest.
   [accept] [modify] [skip]
```

| Friction it looks for | Fix it might propose |
|---|---|
| You corrected the agent on the same thing | A rule in `CLAUDE.md` or the project's steering |
| You repeated the same request | A command, skill, or setting |
| A step failed the same way | A hook, a check, or a changed instruction |
| A problem in Atomic itself | An issue via `/report-issue-with-atomic` |

If nothing needs fixing, it says so.


## Ask for more


Two reviews run only when you ask for them:

```mermaid
flowchart TD
    R["/retro"] --> A["review past sessions<br/>(last 30 days, this project)"]
    R --> B["check earlier decisions<br/>(still in place?)"]
```

Checking earlier decisions reads the records from past retros and compares each with your files today:

```mermaid
flowchart TD
    D["Accepted change<br/>from a past retro"] --> T{"What the file<br/>shows now"}
    T -->|text still there| OK["Still in place"]
    T -->|text changed| CH["Changed:<br/>is the intent kept?"]
    T -->|file moved or missing| UN["Unverified"]
```

A change that drifted is reported with the original decision. Atomic proposes a fix only if the intent no longer holds, and applies it only with your approval.


## Export session history


`atomic retro extract` is what `/retro` runs to read past sessions. You rarely need it yourself.

```mermaid
flowchart TD
    T["Claude Code<br/>transcripts"] --> X["atomic retro extract"]
    X -->|keeps| K["your messages<br/>slash commands<br/>Skill and Agent calls"]
    X -->|drops| D["tool output<br/>assistant text<br/>subagent traffic"]
    K --> O["numbered Markdown<br/>one section per session"]
```

```bash
atomic retro extract --since 2026-12-01 --out out.md
atomic retro extract --since 2026-12-01 --shards 2 --out history.md    # history.1.md, history.2.md
```

| Flag | Default | What it does |
|---|---|---|
| `--since <date>` | Last retro run, else 30 days ago | Keep sessions modified on or after this date. `YYYY-MM-DD` or RFC 3339. |
| `--project <glob>` | all | Keep projects whose slug matches. The slug is the working directory with `/` replaced by `-`. |
| `--shards N` | one file | Split into N size-balanced files. Needs `-o`. A session is never split. |
| `-o`, `--out <file>` | stdout | Write here. Shards are named `<stem>.1<ext>` … `<stem>.N<ext>`. |

| Exit code | Meaning |
|---|---|
| 0 | Success |
| 1 | Runtime error, such as an unreadable projects directory or unwritable output |
| 2 | Usage error: bad `--since`, `--shards` below 1 or without `--out`, unknown flag |


### Output


Every line carries its number, so a finding can cite `history.2.md:8`. This is `history.2.md` from the second command above, run on three sample sessions in `shop-api` and `shop-web`, the two repos of the example realm at `/Users/you/acme`:

```
    1 | # retro extract — since 2026-12-01 — 3 sessions, 2 projects — shard 2/2
    2 |
    3 | ## 2026-12-03 · /Users/you/acme/shop-api
    4 | session: b81d03c7-92aa-4e3f-8d60-5c1e7f4a9d22 · first: 2026-12-03T10:02:00Z · last: 2026-12-03T10:41:09Z · 3 entries
    5 |
    6 | [12-03 10:02] /atomic-plan add a discount code to checkout
    7 | [12-03 10:20] skill: atomic-tdd
    8 | [12-03 10:41] user: use python3 -m unittest again, you ran pytest
    9 |
   10 | ## 2026-12-04 · /Users/you/acme/shop-web
   11 | session: 0c47e9d5-18b2-45fa-a3c9-7e6b2d1f8a33 · first: 2026-12-04T09:15:00Z · last: 2026-12-04T09:31:27Z · 2 entries
   12 |
   13 | [12-04 09:15] user: show the discount line in the checkout summary
   14 | [12-04 09:31] user: no, the API returns cents. Divide by 100 only when you render.
```


### Limits


| Case | What happens |
|---|---|
| Message over 800 characters | Cut, with a `…[+N chars]` marker |
| Malformed row | Skipped and counted on stderr |
| Row over 16 MiB | Ends that session's scan |
| Subagent transcripts | Not read |
| Unknown wrapper tag | Shown as a plain `user: <tag …` line; report it with `/report-issue-with-atomic` |

If an update offers to remove the old `retrospective-learning.md` command, approve it. If it stays, delete that file from your harness's commands folder. Your retro records are not affected.
