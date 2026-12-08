# Share a realm


Sharing gives your teammates some folders from your realm without giving them everything. A *realm* is one folder that holds your repos and your notes, and a *bucket* is a folder in it for one kind of note, such as `research/`. You pick folders, Atomic publishes a copy of them to a Git remote (a repository you create just to hold them), and each teammate links them into their own realm. Your repos, your realm's homepage and your private folders stay on your machine.


## What a teammate receives


Every example on this page uses Acme Coffee, a fictional online coffee shop. Sam, its backend developer, keeps six buckets in his `acme` realm. Three are for the whole team: `research/`, `facts/` and `tickets/`. `people/` holds customer and supplier contact details, so it stays private, and `images/` and `content-ideas/` are not ready yet. He shares the first three. Maria, the frontend developer, has her own realm with the `shop-web` repo and a private `content-ideas/` bucket.

```
Sam's realm before             Sam's realm after
acme/                          acme/
├── content-ideas/             ├── content-ideas/
├── facts/                     ├── facts -> ~/.atomic/realms/acme/facts
├── images/                    ├── images/
├── people/                    ├── people/
├── research/                  ├── research -> ~/.atomic/realms/acme/research
├── shop-api/                  ├── shop-api/
├── shop-web/                  ├── shop-web/
└── tickets/                   └── tickets -> ~/.atomic/realms/acme/tickets
```

`research`, `facts` and `tickets` are now links to a separate folder called the managed checkout. It is a Git clone that Atomic keeps for you, normally under `~/.atomic/realms/<name>/`. Sam edits `acme/research/` as before, and the edits land in the checkout. His original folders are kept as backups under `acme/.atomic/realm-share-backups/`.

What went to the Git remote is the content of the three buckets and one file, `realm.toml`, that describes the share:

```
acme-realm.git
├── realm.toml
├── facts/
│   ├── company/
│   ├── index.md
│   ├── products/
│   ├── returns.md
│   └── shipping.md
├── research/
│   ├── index.md
│   ├── payment-providers/
│   └── subscription-pricing/
└── tickets/
    ├── 1042-checkout-timeout.md
    ├── 1043-refund-email.md
    ├── 1044-discount-code-field/
    └── index.md
```

```toml
version = 1
id = 'NJ62HVUBFSTCWS6YBOJXRG4FBQ'

[[members]]
key = 'shop-api'
path = 'shop-api'

[[members]]
key = 'shop-web'
path = 'shop-web'

[[buckets]]
name = 'facts'
path = 'facts'

[[buckets]]
name = 'research'
path = 'research'

[[buckets]]
name = 'tickets'
path = 'tickets'

[[mappings]]
source = 'facts'
destination = 'facts'
kind = 'directory'

[[mappings]]
source = 'research'
destination = 'research'
kind = 'directory'

[[mappings]]
source = 'tickets'
destination = 'tickets'
kind = 'directory'
```

The `[[members]]` entries are only the names and relative paths of Sam's repos. They carry no code and no history.

Maria joins, reviews, then links. Her realm before and after:

```
Maria's realm before           Maria's realm after
acme/                          acme/
├── .atomic/                   ├── .atomic/
├── content-ideas/             ├── content-ideas/
├── index.md                   ├── facts -> ~/.atomic/realms/acme/facts
└── shop-web/                  ├── index.md
                               ├── research -> ~/.atomic/realms/acme/research
                               ├── shop-web/
                               └── tickets -> ~/.atomic/realms/acme/tickets
```

Her `content-ideas/` is untouched. After she runs `atomic wiki scan`, her homepage (`acme/index.md`) lists the new buckets next to her own content, and it lists her `shop-web` but no `shop-api`, because she has no such repo:

```
## Members

- [shop-web](shop-web/)

## Buckets

- [content-ideas](content-ideas/index.md) - Ideas for the Acme blog and newsletter, one file per idea, each linking to the facts, research and images it needs.
- [facts](facts/index.md) - Things that are true about Acme Coffee that the agent must look up rather than guess, covering shipping, returns,…
- [research](research/index.md) - Questions being investigated to back a decision, worked in three stages from raw sources to a one-page recommendation.
- [tickets](tickets/index.md) - Support tickets exported from the support desk, one file per ticket or one folder when a ticket has attachments.
```

```mermaid
sequenceDiagram
    participant A as Sam
    participant R as Git remote
    participant M as Maria
    A->>R: share research/, facts/, tickets/ (first publish)
    M->>R: join (download and review, no links)
    M->>M: link the three buckets (trust, then symlink)
    M->>R: sync (publish her edit)
    A->>R: sync (receive her edit)
```

Every person has their own realm, checkout and binding. The remote only exchanges commits between checkouts. Symlinks need native support; Atomic stops rather than falling back to copies.


## What is and is not shared


| Shared | Stays on your machine |
|--------|-----------------------|
| The files under each path you select, for a directory also new files added to it later (minus Git-ignored files) | Your realm's `index.md`. Atomic refuses to share it: `path "index.md" overlaps the local realm index` |
| A single file you select, only that file | Member repositories: `nested Git repository at "shop-api"`. Their names and relative paths still appear in `realm.toml` |
| `realm.toml`: realm ID, the paths you share, bucket names, member names and paths | Buckets you did not select, such as `people/` |
| Team instructions in `.agents/realm.md` (see [below](#share-team-instructions-skills-and-agents)) | `AGENTS.md`, `AGENTS.local.md`, `CLAUDE.md`, harness settings such as `.claude/` and `.codex/`, `.env` files, MCP and hook config, credentials files |
| | `.atomic/` and Atomic's local binding file `realm-share.toml`, which holds your remote, your trust choices, backups and private bucket registrations |

Selecting a path does not scan its text for secrets: review contents before you approve. Sam reads `tickets/` first, because it names customers. Shared pages that link into a private folder do not resolve on a teammate's machine: ticket 1042 links to `people/maria-chen.md`, which Sam did not share. A [harness](/reference/concepts#harness) is the coding agent you run, such as Claude Code.

A single shared file needs an editor that keeps the symlink; one that saves by replacing the file breaks it. `atomic realm status` shows a replaced link.


## Publish a bucket


1. Create an empty Git remote for the realm: no README, license or first commit. Keep it separate from your member repositories. You need push access; teammates need read access, and push access to publish their own changes.
2. Pick the [buckets](/guides/knowledge-base) whose contents you have reviewed. Sam picks `research/`, `facts/` and `tickets/`, and leaves out `people/`. If you have none, run `atomic wiki bucket add research` and add material written for the team.
3. Preview, then share. The first branch defaults to `main`.

   ```sh
   atomic realm share research/ facts/ tickets/ --remote git@github.com:acme-coffee-example/acme-realm.git --dry-run
   ```

   ```
   Publication preview
     Remote: "git@github.com:acme-coffee-example/acme-realm.git"
     Branch: "main"
     Managed clone: "/Users/you/.atomic/realms/acme"
     Publish a snapshot, then retain local originals as backups and replace them with symlinks.
     Portable members:
       "shop-api" at "shop-api" (excluded: false)
       "shop-web" at "shop-web" (excluded: false)
     "facts" (directory): 10 files, 9785 bytes
       Local symlink: "facts" -> "/Users/you/.atomic/realms/acme/facts"
       Register bucket "facts" at "facts"
     "research" (directory): 15 files, 16517 bytes
       Local symlink: "research" -> "/Users/you/.atomic/realms/acme/research"
       Register bucket "research" at "research"
     "tickets" (directory): 6 files, 11145 bytes
       Local symlink: "tickets" -> "/Users/you/.atomic/realms/acme/tickets"
       Register bucket "tickets" at "tickets"
   Review digest: sha256:fd47b0d7…
   ```

   Check the destination, the contents and the local effects. Then share for real. In a terminal, drop `--dry-run` and confirm at the prompt. To approve without a prompt, pass the digest:

   ```sh
   atomic realm share research/ facts/ tickets/ --remote git@github.com:acme-coffee-example/acme-realm.git --yes --review "$digest"
   ```

   It prints the same preview, then:

   ```
   Realm share finished.
   ```

In a terminal, omit the path to pick from a checklist. Naming a path preselects it but still asks for confirmation. Use the same paths, remote and branch for the preview and the apply. If an agent runs these commands, have it show you the preview and get your approval before applying. If the digest is refused, preview again. See the [CLI reference](/reference/realm-wiki#realm-sharing-cli) for flags and exit codes.


## Join and review


A teammate needs their own realm root. To start in an empty folder, create `.atomic/atomic.toml` containing `scope = "realm"`, and leave the destination paths free.

```sh
atomic realm join git@github.com:acme-coffee-example/acme-realm.git
```

```
Shared realm bound to "git@github.com:acme-coffee-example/acme-realm.git" (branch "main")
  "facts" (directory) <- "facts"
  "research" (directory) <- "research"
  "tickets" (directory) <- "tickets"
No links installed. Use atomic realm link to review and approve selected paths.
```

`join` downloads and validates the shared realm and previews where paths would land. It installs no links, runs no downloaded settings and touches no member repository. At this point `atomic realm status` lists the paths as `available`, which means received but not linked:

```
Shared paths:
  "facts" (directory) <- "facts": available
  "research" (directory) <- "research": available
  "tickets" (directory) <- "tickets": available
```

`link` asks you to trust the reviewed selection, then installs the symlinks:

```sh
atomic realm link research/ facts/ tickets/ --dry-run
```

```
Link preview (requires trust in the reviewed shared definition):
  Remote: "git@github.com:acme-coffee-example/acme-realm.git"
  Branch: "main"
  Selected realm-local discovery roots:
  "facts" (directory) <- "facts"
    Install a local symlink.
    Shared bucket "facts" at "facts"
  "research" (directory) <- "research"
    Install a local symlink.
    Shared bucket "research" at "research"
  "tickets" (directory) <- "tickets"
    Install a local symlink.
    Shared bucket "tickets" at "tickets"
  Shared write access: the managed checkout is "/Users/maria/.atomic/realms/acme".
    If your harness blocks writes outside the local realm, add this checkout to your approved local writable directories.
    Claude Code: permissions.additionalDirectories. Codex (workspace-write): sandbox_workspace_write.writable_roots.
    Start a new session after saving local settings. Atomic does not change permissions.
Review digest: sha256:8698364a…
```

After you approve (`atomic realm link research/ facts/ tickets/` and confirm, or `--yes --review "$digest"`), it prints the preview again, then:

```
Linked "facts".
Linked "research".
Linked "tickets".
```

`atomic realm status` now shows `linked` for each path. If you already have a private folder with the same name, Atomic reports a conflict and keeps your files. Say Sam later shares `content-ideas/`, and Maria already has a private bucket with that name. Her `status` shows:

```
  "content-ideas" (directory) <- "content-ideas": conflicting — selection "content-ideas" overlaps private bucket "content-ideas"
```

and `atomic realm link content-ideas/` stops with `atomic: selection "content-ideas" overlaps private bucket "content-ideas"`. Leave the received path unlinked until you resolve the name.


## Add another bucket later


Anyone with a bound realm can publish more. Sam held back `images/` in the first share. Once he has reviewed it, he shares it:

```sh
atomic realm share images/
```

This reuses the bound remote and branch, and needs a clean checkout with earlier work already published. With unpublished edits in the managed checkout it stops: `atomic: unrelated working-tree changes in "/Users/you/.atomic/realms/acme"; handle them before sharing`. To share a bucket that does not exist yet, create it first with `atomic wiki bucket add <name>` and add material to it. Maria then receives `images/`:

```sh
atomic realm sync
atomic realm status        # images/ shows as available, not linked
atomic realm link images/
```

```
Shared paths:
  "facts" (directory) <- "facts": linked
  "images" (directory) <- "images": available
  "research" (directory) <- "research": linked
  "tickets" (directory) <- "tickets": linked
```

New buckets are private until shared, and a received bucket is unusable until linked. See [capture buckets](/reference/realm-wiki#capture-buckets).


## Share team instructions, skills and agents


Put team guidance in `.agents/realm.md`, the only shareable realm instruction file. Keep the realm root `AGENTS.md`, `AGENTS.local.md`, `CLAUDE.md` and native settings local. Atomic does not separate private text from team text, so review before publishing. Sam's file:

```md
# Acme team guidance

- Look up prices, shipping and returns in `facts/`; do not quote them from memory.
- Tickets are exports from the support desk. Do not edit them, except to add an outcome.
```

Sam then shares the file together with a `ticket-triage` skill, a `triage` command and a `reviewer` agent:

```sh
atomic realm share .agents/realm.md .agents/skills/ticket-triage/ .agents/commands/triage.md .agents/agents/reviewer.md
```

Share each skill, command or agent as its own unit; a new one needs its own selection. Teammates `sync`, then `link` the units they want. Read the preview first: invoking a skill can run tools or scripts under your existing permissions. Linking does not grant permissions, install remote hooks, connect MCP servers or overwrite your own local files.


### Start a session


Start a fresh session at the realm root; existing sessions and member repositories do not pick up changes. Whether linked guidance loads at startup depends on the harness:

| Harness | Team guidance at startup |
|---------|--------------------------|
| Claude Code | Loads through a local `SessionStart` hook that Atomic installs when Claude is [enrolled](/reference/concepts#enroll) and on your `PATH`. Re-run `link` for the guidance file after enrolling later. |
| OMP | Loads in an enrolled primary session. |
| Codex | Loads only after you approve Atomic's native startup hook in Codex. Link approval does not do this. |

A file can be linked and readable even where a harness does not activate it. `atomic realm status` tells them apart. Details and test evidence are in the [wiki page](https://github.com/damusix/atomic-claude/blob/main/docs/wiki/wiki.md).

If a harness refuses to write through a link, add the managed checkout to its local settings: see [write access](/reference/realm-wiki#native-activation-and-write-access).


## Sync changes


Maria adds a line to `tickets/1042-checkout-timeout.md`, the ticket she reported, then publishes it. `atomic realm status` first shows the change as local:

```
Local changes:
  "tickets/1042-checkout-timeout.md": index "", worktree "M"
```

```sh
atomic realm sync
```

```
Committed local shared changes.
Published changes to the shared realm remote.
```

When Sam runs `atomic realm sync`, he gets her line:

```
Received and integrated remote changes.
```

`sync` commits only shared content, exchanges commits with the remote, and receives new ones even if you have nothing to publish. It never installs links and ignores member repositories. When shared changes are unpublished, a fresh session can remind you, at most once per day. The reminder checks local state only.

`atomic realm status` shows link state, drift, local changes and conflicts without touching the network. `Cached remote` is the last observation, not a live check.

If `sync` reports a merge conflict, it leaves the merge open and names the files. Say Sam and Maria both rewrite the last line of ticket 1042, and Sam syncs first. Maria's `sync` then stops:

```
atomic: sync in clone "/Users/maria/.atomic/realms/acme": merge conflict; Git merge state is preserved:
  clone path "tickets/1042-checkout-timeout.md", realm path "/Users/maria/acme/tickets/1042-checkout-timeout.md"
Resolve the files, stage the resolved clone paths with git -C '/Users/maria/.atomic/realms/acme' add -- <paths>, then run git -C '/Users/maria/.atomic/realms/acme' commit and retry atomic realm sync: git merge: exit status 1: …
Auto-merging tickets/1042-checkout-timeout.md
CONFLICT (content): Merge conflict in tickets/1042-checkout-timeout.md
Automatic merge failed; fix conflicts and then commit the result.
```

The `…` stands for Git's own hint lines. The file in the managed checkout now holds both versions between conflict markers:

```
<<<<<<< HEAD
Maria: the Pay button stays disabled until `POST /checkout` answers.
=======
Sam: reproduced on the API side with a slow card gateway.
>>>>>>> 3d22d4baffe29babb5c0e7806e20c4bc23656e4e
```

Resolve the file in the managed checkout shown by `status`, not in a member repository. Here Maria keeps both lines and removes the markers:

```sh
clone="$HOME/.atomic/realms/acme"   # the "Managed checkout" path from status
git -C "$clone" add -- tickets/1042-checkout-timeout.md
git -C "$clone" commit --no-edit
atomic realm sync
```

After a network or authentication failure, fix access and rerun `sync`; your commits are kept. Do not reset or force-push.


## Disconnect or finish an interrupted share


`atomic realm unlink` removes unchanged links and restores your originals. The binding, checkout and unpublished edits remain. Run `link` to reconnect. If you edited a restored original or replaced a link yourself, Atomic refuses to overwrite your work.

| Situation | What to do |
|-----------|------------|
| Publication failed | Your originals are untouched. Fix the reported problem and retry the same `share`. |
| Published, but local linking did not finish | Run `status`, fix the obstruction without deleting backups, then repeat `share` with the same paths and flags. `sync` cannot finish it. For unattended approval, take a fresh `--dry-run` digest. |

For more on organizing what you share, see [Build a knowledgebase](/guides/knowledge-base).
