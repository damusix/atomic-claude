// Content for the home hero session player. Pure data — edit freely here without
// touching the player logic.
//
// Every slide replays work on one fictional project, Acme Coffee's shop-api
// (add a discount code to checkout). Nothing here is Atomic's own code.
//
// Each slide is one section the viewer can jump to:
//   command  → typed character by character (what you type)
//   output   → revealed line by line (the session that follows)
//
// Two axes control how a line renders:
//   kind  → the chrome / prefix, mirroring Claude Code's transcript:
//             'say'  ⏺ Claude speaking (a sentence)
//             'tool' ⏺ a tool call, e.g. Bash(python3 -m unittest) or Task(atomic-reviewer)
//             'out'  ⎿ a line of that tool's output
//             'cont'   continuation of an 'out' line (indented, no bracket)
//             'std'    raw shell stdout (no prefix) — for direct CLI commands
//             'gap'    a blank spacer line
//   tone  → a colour override on top of the kind's default:
//             'ok'   amber / success      'warn' orange / changes-requested
//             'muted' dimmer secondary
//
// Keep lines under ~50 chars so they don't clip; wrap longer prose with a
// 'cont' (under output) or a second 'say' line. Overflow scrolls — that's fine.

export type LineKind = 'say' | 'tool' | 'out' | 'cont' | 'std' | 'gap'
export type Tone = 'ok' | 'warn' | 'muted'

export interface OutputLine {
    text?: string
    kind?: LineKind
    tone?: Tone
}

export interface SessionSlide {
    id: string
    label: string // shown in the bottom navigation
    command: string // typed char-by-char (what you type)
    output: OutputLine[] // revealed line-by-line (the session)
}

const gap: OutputLine = { kind: 'gap' }

export const SESSION: SessionSlide[] = [
    {
        id: 'explore',
        label: 'explore',
        // a direct CLI command — output is plain shell stdout
        command: 'atomic code explore "checkout total"',
        output: [
            { kind: 'std', text: 'Exploring: checkout total', tone: 'muted' },
            gap,
            { kind: 'std', text: '7 symbols · 5 files · 2.2s', tone: 'muted' },
            gap,
            { kind: 'std', text: 'shop/orders.py' },
            { kind: 'std', text: '  cart_total()                  :23' },
            { kind: 'std', text: '  place_order()                 :27' },
            { kind: 'std', text: 'shop/app.py' },
            { kind: 'std', text: '  POST /checkout → checkout()   :18' },
            { kind: 'std', text: 'db/schema.sql' },
            { kind: 'std', text: '  column total_cents            :14' },
            gap,
            { kind: 'std', text: 'No discount code anywhere yet —', tone: 'ok' },
            { kind: 'std', text: 'totals are integer cents.', tone: 'ok' },
        ],
    },
    {
        id: 'evidence',
        label: 'evidence',
        command: '/gather-evidence is the cart total charged?',
        output: [
            { kind: 'say', text: 'Restating as a falsifiable claim,' },
            { kind: 'say', text: 'then scoping what would settle it.' },
            gap,
            { kind: 'tool', text: 'Grep(charge_card, shop/*.py)' },
            { kind: 'out', text: 'shop/orders.py:32' },
            { kind: 'cont', text: 'shop/refunds.py:28' },
            { kind: 'tool', text: 'Read(shop/orders.py)' },
            { kind: 'out', text: 'place_order charges cart_total' },
            { kind: 'cont', text: '→ one place to apply a discount' },
            gap,
            { kind: 'say', text: 'No counter-evidence after a' },
            { kind: 'say', text: 'directed search of shop/*.py.' },
            gap,
            { kind: 'say', text: 'VERDICT: SUPPORTED', tone: 'ok' },
            { kind: 'say', text: 'Proceed to /pressure-test.' },
        ],
    },
    {
        id: 'pressure',
        label: 'pressure',
        command: '/pressure-test @docs/design/discount-codes.md',
        output: [
            { kind: 'say', text: 'Three assumptions in the design.' },
            { kind: 'say', text: "I'll try to break each one." },
            gap,
            { kind: 'say', text: '1. 10% is always whole cents.' },
            { kind: 'out', text: 'no — 10% of 1,855¢ is 185.5¢.', tone: 'warn' },
            { kind: 'cont', text: '→ round down; test the odd cent.' },
            { kind: 'say', text: '2. SPRING10 is typed exactly so.' },
            { kind: 'out', text: 'no — customers type spring10.', tone: 'warn' },
            { kind: 'cont', text: '→ upper-case before the lookup.' },
            { kind: 'say', text: '3. refunds know about the code.' },
            { kind: 'out', text: 'out of scope. flag, don’t infer.' },
            gap,
            { kind: 'say', text: '2 tightened · 1 deferred. Updated.', tone: 'ok' },
        ],
    },
    {
        id: 'plan',
        label: 'plan',
        command: '/atomic-plan add a discount code to checkout',
        output: [
            { kind: 'say', text: 'Non-trivial. Writing a design doc,' },
            { kind: 'say', text: 'then a spec the build loop reads.' },
            gap,
            { kind: 'tool', text: 'Write(docs/design/discount-codes.md)' },
            { kind: 'tool', text: 'Write(<scratchpad>/SPEC.md)' },
            gap,
            { kind: 'say', text: 'Spec breaks into 3 checkpoints:' },
            { kind: 'out', text: '1  discounts.py: SPRING10 → 10%' },
            { kind: 'out', text: '2  place_order applies the code' },
            { kind: 'out', text: '3  POST /checkout takes "code"' },
            gap,
            { kind: 'say', text: 'Spec written. Approve to build.', tone: 'ok' },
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
            { kind: 'out', text: 'failing test → SPRING10 → pass' },
            { kind: 'cont', text: 'discounts.py  +14 −0' },
            { kind: 'tool', text: 'Task(atomic-reviewer, cp 1/3)' },
            { kind: 'out', text: 'float total; cents are integers.' },
            { kind: 'cont', text: 'CHANGES_REQUESTED', tone: 'warn' },
            { kind: 'tool', text: 'Task(atomic-implementer, cp 1/3)' },
            { kind: 'out', text: 'floor division · odd-cent test green' },
            { kind: 'tool', text: 'Task(atomic-reviewer, cp 1/3)' },
            { kind: 'out', text: 'PASS', tone: 'ok' },
            gap,
            { kind: 'say', text: 'cp 2/3, cp 3/3 — same loop:' },
            { kind: 'out', text: 'implementer → reviewer → PASS', tone: 'ok' },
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
            { kind: 'say', text: 'Staging, writing the message,' },
            { kind: 'say', text: 'opening a PR.' },
            gap,
            { kind: 'tool', text: 'Bash(git commit)' },
            { kind: 'out', text: 'feat(checkout): add discount codes' },
            { kind: 'cont', text: 'SPRING10 takes 10% off the total' },
            { kind: 'cont', text: '4 files  +61 −4   a3f9c21' },
            { kind: 'tool', text: 'Bash(git push -u origin)' },
            { kind: 'out', text: '→ discount-codes' },
            { kind: 'tool', text: 'Bash(gh pr create)' },
            { kind: 'out', text: 'github.com/…/pull/14', tone: 'ok' },
            gap,
            { kind: 'say', text: 'PR #14 opened.', tone: 'ok' },
        ],
    },
    {
        id: 'autopilot',
        label: 'autopilot',
        command: '/autopilot 12 squash-and-merge',
        output: [
            { kind: 'say', text: 'One command runs the whole' },
            { kind: 'say', text: 'lifecycle on issue #12, hands-off.' },
            gap,
            { kind: 'out', text: '#12  add a discount code', tone: 'muted' },
            { kind: 'say', text: 'plan → spec, 3 checkpoints' },
            { kind: 'say', text: 'implement → builder ⇄ reviewer, green' },
            { kind: 'say', text: 'review → fresh context, against spec' },
            { kind: 'say', text: 'ship → squash, merge, close' },
            gap,
            { kind: 'say', text: '#12 merged. You chose how. Done.', tone: 'ok' },
        ],
    },
]
