// Content for the "How it flows" session player on the concepts page. Same data
// shape as session-script.ts (see that file for the kind/tone model); this one
// walks a single lifecycle end to end — adding a discount code (SPRING10) to
// checkout in Acme Coffee's fictional shop-api — across every command in the loop.

import type { SessionSlide, OutputLine } from './session-script'

const gap: OutputLine = { kind: 'gap' }

export const FLOW: SessionSlide[] = [
    {
        id: 'setup',
        label: 'setup',
        command: '/setup-wiki',
        output: [
            { kind: 'say', text: 'Audit first, add only what is missing.' },
            { kind: 'tool', text: 'Bash(atomic repo init)' },
            { kind: 'out', text: 'created .atomic/ · ignore rules' },
            gap,
            { kind: 'say', text: 'Nothing overwritten, nothing committed.', tone: 'ok' },
        ],
    },
    {
        id: 'wiki',
        label: 'wiki',
        command: '/refresh-wiki',
        output: [
            { kind: 'say', text: 'Scanning the repo to build its map.' },
            { kind: 'tool', text: 'Bash(atomic signals scan)' },
            { kind: 'say', text: 'scan.md: tree, manifests, languages' },
            gap,
            { kind: 'say', text: 'Wrote docs/wiki/ — Claude reads it', tone: 'ok' },
            { kind: 'say', text: 'before your code, every session.', tone: 'ok' },
        ],
    },
    {
        id: 'evidence',
        label: 'evidence',
        command: '/gather-evidence do carts keep totals in cents?',
        output: [
            { kind: 'say', text: 'Falsifiable claim, then the docs.' },
            { kind: 'tool', text: 'Grep(unit_cents, shop/*.py)' },
            { kind: 'out', text: 'catalog.py: PRICES in cents' },
            { kind: 'cont', text: 'orders.py: qty × unit_cents' },
            gap,
            { kind: 'say', text: 'VERDICT: SUPPORTED', tone: 'ok' },
            { kind: 'say', text: 'Hunch holds — no float math.' },
        ],
    },
    {
        id: 'plan',
        label: 'plan',
        command: '/atomic-plan add a discount code to checkout',
        output: [
            { kind: 'say', text: 'Non-trivial. Design doc, then spec.' },
            { kind: 'tool', text: 'Write(<scratchpad>/SPEC.md)' },
            { kind: 'out', text: 'discounts.py · orders.py · app.py' },
            { kind: 'cont', text: 'code lookup · rounding · cap' },
            gap,
            { kind: 'say', text: 'You cut the use cap. Approved.', tone: 'ok' },
        ],
    },
    {
        id: 'implement',
        label: 'implement',
        command: '/implement',
        output: [
            { kind: 'say', text: 'Each checkpoint: implementer writes' },
            { kind: 'say', text: 'test-first, a reviewer checks it.' },
            gap,
            { kind: 'tool', text: 'Task(atomic-implementer, cp 1/3)' },
            { kind: 'out', text: 'failing test → discounts.py → pass' },
            { kind: 'tool', text: 'Task(atomic-reviewer, cp 1/3)' },
            { kind: 'out', text: 'PASS', tone: 'ok' },
            gap,
            { kind: 'say', text: 'cp 2/3, cp 3/3 — same loop.' },
            { kind: 'out', text: 'ledger: 1 fixed · 2 deferred', tone: 'muted' },
            gap,
            { kind: 'tool', text: 'Bash(python3 -m unittest)' },
            { kind: 'out', text: 'Ran 9 tests   OK', tone: 'ok' },
        ],
    },
    {
        id: 'ship',
        label: 'ship',
        command: 'Open a pull request',
        output: [
            { kind: 'say', text: 'Refresh wiki, check docs, open PR.' },
            { kind: 'tool', text: 'Bash(atomic signals scan)' },
            { kind: 'say', text: 'scan.md now lists shop/discounts.py' },
            { kind: 'say', text: 'New code field → docs need a line.' },
            { kind: 'out', text: 'you update docs/wiki/checkout.md' },
            { kind: 'tool', text: 'Bash(gh pr create)' },
            { kind: 'out', text: '→ PR #14 opened', tone: 'ok' },
        ],
    },
    {
        id: 'follow-up',
        label: 'follow-up',
        command: '/follow-up review',
        output: [
            { kind: 'say', text: 'Reviewing deferred work.' },
            { kind: 'out', text: 'use cap — deferred in planning' },
            { kind: 'say', text: 'Promote it to a GitHub issue?' },
            { kind: 'tool', text: 'Bash(gh issue create)' },
            { kind: 'out', text: '→ #15  cap SPRING10 per customer', tone: 'ok' },
        ],
    },
]
