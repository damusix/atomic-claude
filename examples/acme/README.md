# Acme Coffee, the example project

Acme Coffee is the one fictional project every example in the Atomic docs uses. It is a small online shop that sells roasted beans and brewing gear: a Python backend, a TypeScript storefront, and a folder of business notes around them. This directory holds it as real files, plus a script that builds it into a working realm.

Nothing here is Atomic's own code. Atomic ignores this directory in its own code graph and wiki scan (`examples/**` in `.atomic/atomic.toml`).

## What is in it

```
examples/acme/
├── README.md        this file
├── build.sh         builds the example under a home directory
├── shop-api/        Python backend (Flask-style routes, SQL), with a repo wiki in docs/wiki/
├── shop-web/        TypeScript storefront, no repo wiki
├── realm/           everything that sits at the realm root besides the two repos
│   ├── .claude/skills/   research-management, images-management
│   ├── research/         questions worked in three stages
│   ├── facts/            a router of things that are true about the business
│   ├── tickets/          support tickets, files and folders
│   ├── people/           one file per person
│   ├── images/           a camera inbox and sorted image groups
│   └── content-ideas/    blog and newsletter ideas
└── extras/          files one page adds on top of the build; the build does not copy them
    └── docs-guides/      the folder "Index a docs folder" runs on
```

`shop-api` carries the call chain the code-graph examples use:

```
main (shop/cli.py)           -> place_order (shop/orders.py) -> charge_card (shop/payments.py)
refund_order (shop/refunds.py)                               -> charge_card (shop/payments.py)
```

It also has two planted situations that the walkthroughs start from: ticket 1043 (the refund email quotes the order total instead of the refunded amount, in `shop/refunds.py`) and ticket 1044 (there is no discount code anywhere, and the example feature is to add one).

## Build it

Always build into a fresh temporary directory and point `HOME` at it, so nothing touches your real home directory:

```
T=$(cd "$(mktemp -d)" && pwd -P); mkdir -p $T/Users/you
HOME=$T/Users/you ATOMIC=/path/to/atomic examples/acme/build.sh $T/Users/you
```

This creates `$T/Users/you/acme`, the full realm. The script checks before it writes anything, and refuses to run when `HOME` is not the directory you pass, when that directory already holds `acme` or harness state (`.atomic`, `.claude`, `.codex`, `.omp`), or when a folder above it is an Atomic repo or realm. It prints one line, `built <home>/acme`, and nothing else unless a step fails.

For single-repo pages, build only the two repos with no realm around them:

```
HOME=$T/Users/you ATOMIC=/path/to/atomic examples/acme/build.sh --repos-only $T/Users/you
```

Delete `$T` when you are done. Never run a mutating `atomic` command against `examples/acme/` itself.

## Files a page adds on top

The build is the starting state every page shares. Some pages go further, and those files are not part of the build, so the output other pages quote stays the same:

| Page | Adds | Source |
|---|---|---|
| Index a docs folder | `shop-api/docs/guides/` | `extras/docs-guides/`; copy it with `cp -R examples/acme/extras/docs-guides <home>/acme/shop-api/docs/guides` |
| Build a knowledgebase | the sorted `images/products/colombia-bag/` group and `ethiopia-bag/label.jpg` | the page shows the agent creating them from `images/01_inbox/` |
| Share a realm | `.agents/` files, and Maria's private `content-ideas/` | the page shows Sam and Maria creating them |
| atomic.toml | a `~/acme/repos/` layout | the page shows it as a second layout, not the built one |

## What the build does, in order

1. Copies `shop-api` and `shop-web` into `<home>/acme/`, runs `git init -b main` in each, sets `origin` to `git@github.com:acme-coffee-example/<repo>.git`, and makes one commit as `Sam Rivera <sam@acme.example>` with a fixed date, so commit hashes are the same on every build. For `shop-api`, before that commit: `atomic signals scan` writes `docs/wiki/scan.md`, the build records the hash of that scan in the router's `<scan-sha>`, and `atomic signals linkify` turns path citations into links.
2. With `--repos-only`, stops here.
3. `atomic wiki scan` creates the realm: `index.md`, `.atomic/atomic.toml` with `scope = "realm"`, and the registration under `~/.atomic`.
4. `atomic wiki bucket add` for `research`, `facts`, `tickets`, `people`, `images`, `content-ideas`, in that order. This registers each bucket and writes `AGENTS.md` and `CLAUDE.md`.
5. Copies `realm/` over the realm root. The authored `index.md` of each bucket replaces the stub that `bucket add` wrote, and the notes and local skills arrive.
6. Fills the description in each `## Capture surfaces` line of `AGENTS.md` from that bucket's own `description:`.
7. `atomic wiki bucket index` and a final `atomic wiki scan` regenerate every managed region.

## Written by hand, generated by the build

Files a person writes are committed here. Regions Atomic generates are produced by the build and are not in the source.

| Committed (written by hand) | Produced by the build |
|---|---|
| every note, and every bucket and folder `index.md` (purpose, conventions, frontmatter) | the `<bucket-docs>` listing at the end of every `index.md` in the realm's buckets |
| the two local skills in `realm/.claude/skills/` | the realm's `index.md`, `AGENTS.md`, `CLAUDE.md` and `.atomic/atomic.toml` |
| `shop-api/docs/wiki/` router and domain pages | `shop-api/docs/wiki/scan.md`, and the `<scan-sha>` line in the router |
| `shop-api/.atomic/rules/wiki/` pointer cards | the two git repos and their single commit |

No committed file contains a generated region, so a source file never has placeholder text to fix.

Two things in the committed files are written to look like what Atomic generates, because the model-driven `/refresh-wiki` pipeline writes them and there is no CLI verb that does:

- The repo wiki pages in `shop-api/docs/wiki/` (router and three domain pages) follow the format in `context/skills/atomic-wiki/references/repo-output.md`, with path citations already linkified.
- The pointer cards in `shop-api/.atomic/rules/wiki/` follow the format of the cards `/refresh-wiki` writes to `<state-root>/rules/wiki/`.

The two local skills started from what `atomic wiki bucket skill <bucket>` scaffolds and were filled in with the stage steps and the bucket's rules.

## Things to know

- Links from realm notes into `shop-api` (for example `../shop-api/shop/refunds.py`) resolve only in a built realm, where the repos sit beside the buckets. In this source tree they point at a sibling that is not there.
- `AGENTS.md` and the `<wiki-scan>` and `<wiki-buckets>` blocks in `index.md` contain the absolute path of wherever the realm was built. Strip that prefix when showing output, so pages show `/Users/you/acme`.
- Tests in `shop-api` need only the standard library: `python3 -m unittest`. Flask is imported by `shop/app.py` alone.
- `shop-web` has no dependencies installed. `npm install && npm run build` compiles it against a running `shop-api`.

## The people and places

| Name | Role |
|---|---|
| Sam Rivera | Backend developer, owns `shop-api`; the reader's "you" |
| Maria Chen | Frontend developer, owns `shop-web` |
| Priya Nair | Customer, tickets 1043 and 1044 |
| Lena Ortiz | Contact at Highland Roasters, the bean supplier |

Site `acme.example`; remotes under `git@github.com:acme-coffee-example/`.
