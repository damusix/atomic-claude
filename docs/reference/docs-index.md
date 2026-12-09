# Index a docs folder


An index is a table of contents that `atomic docs index <dir>` writes into `<dir>/index.md`. It lists every other Markdown file in the folder with its title and a one-line description. An agent can then read that one small table and open only the page it needs, instead of opening every file. Use it on an ordinary documentation folder; a [realm](/reference/concepts#realm) wiki builds the same table for its buckets by itself. The examples below run it on `docs/guides/` in `shop-api`, the example repo of the fictional Acme Coffee shop.


## What it generates


A folder with three small files and an `index.md` that has only a heading and one sentence:

```text
shop-api/docs/guides/
├── index.md         "# Guides" and one sentence
├── refunds.md       has title, description and tags in frontmatter
├── local-setup.md   no frontmatter, just "# Local setup" and a sentence
└── stock-file.md    frontmatter with only a description
```

```text
$ atomic docs index docs/guides
docs/guides: 2 indexed, 1 unindexed
```

`docs/guides/index.md` now reads:

```markdown
# Guides

Developer guides for shop-api, the Acme Coffee backend.

<bucket-docs>

## Docs

- [Issue a refund](refunds.md) - How refund_order credits the card, records the refund and builds the email the customer gets. · tags: payments, refunds
- [stock-file](stock-file.md) - How data/stock.csv feeds the stock check that runs before an order is placed.

### Unindexed

- [Local setup](local-setup.md) - Install Flask, then start the server. The tests need no install: run python3 -m unittest.

</bucket-docs>
```

Atomic rewrites only the region between the `<bucket-docs>` tags. Everything else in `index.md` is untouched. If the tags are missing they are appended, and a missing `index.md` is created holding just the region. Rerun the command after adding or editing files.


## Where title and description come from


| Frontmatter | Becomes | Without it |
|-------------|---------|------------|
| `title` | The link text | The first heading, then the file name |
| `description` | The text after the link, cut at 120 characters | The first line of prose |
| `tags` | A ` · tags: a, b` suffix | No suffix |

A file with none of `title`, `type`, `description`, `tags`, `status`, or `created` is listed under `### Unindexed`, as `local-setup.md` is above. `index.md` itself is never listed.


## Usage


```
atomic docs index [--check] <dir>...
```

| Flag | Effect |
|------|--------|
| `--check` | Write nothing. Print `STALE <dir>/index.md` for each directory whose listing is out of date |

Pass several directories to index them all. Put `--` before a directory name that starts with `-`.

Use `--check` in CI to fail a pull request whose index lags its files:

```text
$ atomic docs index --check docs/guides
STALE docs/guides/index.md
$ echo $?
1
```

Here someone added `docs/guides/discounts.md` after the last run, so the listing no longer matches the folder.


## Exit codes


| Code | Write mode | `--check` |
|------|------------|-----------|
| 0 | Every directory indexed | Every listing is current |
| 1 | A directory failed: missing, unreadable, or unpaired `<bucket-docs>` tag | A listing is stale |
| 2 | Usage error | A directory failed, or usage error |


Do not run this command on a registered realm bucket or a folder inside one. `atomic wiki scan` rebuilds those listings under different rules, so the two overwrite each other. See [Wiki realm](/reference/realm-wiki).
