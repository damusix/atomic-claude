// Content for the session player on the inter-session bus reference page. Same
// data shape as session-script.ts (see that file for the kind/tone model); this
// one walks two concurrent sessions through one room, from join to close.
//
// Commands and output formats here were captured from a real binary
// driven against a sandboxed HOME, not written from memory. Envelopes are
// trimmed to fit the player width (fields dropped, message text shortened).

import type { SessionSlide, OutputLine } from './session-script'

const gap: OutputLine = { kind: 'gap' }

export const BUS: SessionSlide[] = [
    {
        id: 'join',
        label: 'join',
        command: 'atomic bus join checkout',
        output: [
            { kind: 'std', text: 'in shop-api, inside the acme realm:', tone: 'muted' },
            { kind: 'std', text: 'joined checkout as acme-shop-api', tone: 'ok' },
            gap,
            { kind: 'std', text: 'the name is where you are:', tone: 'muted' },
            { kind: 'std', text: '  <realm>-<repo>-<role>' },
            gap,
            { kind: 'std', text: '--as supplies the role only. Two', tone: 'muted' },
            { kind: 'std', text: 'sessions in one repo stay distinct.', tone: 'muted' },
        ],
    },
    {
        id: 'listen',
        label: 'listen',
        command: 'atomic bus recv checkout',
        output: [
            { kind: 'std', text: 'in shop-web, joined as acme-shop-web:', tone: 'muted' },
            gap,
            { kind: 'std', text: 'one JSON envelope per line, flushed', tone: 'muted' },
            { kind: 'std', text: 'as it arrives. Nothing is replayed.', tone: 'muted' },
            gap,
            { kind: 'std', text: 'Wire it to a Monitor and every line', tone: 'muted' },
            { kind: 'std', text: 'lands as a prompt in the session:', tone: 'muted' },
            gap,
            { kind: 'tool', text: 'Monitor(atomic bus recv checkout)' },
            { kind: 'out', text: 'watching checkout', tone: 'ok' },
        ],
    },
    {
        id: 'address',
        label: 'address',
        command: 'atomic bus send checkout "cart in cents?" --to web',
        output: [
            { kind: 'std', text: 'sent to checkout (id m-9aa62377)', tone: 'ok' },
            gap,
            { kind: 'std', text: 'acme-shop-web receives:', tone: 'muted' },
            { kind: 'std', text: '{"from":"acme-shop-api",' },
            { kind: 'std', text: ' "to":["acme-shop-web"],' },
            { kind: 'std', text: ' "text":"cart in cents?"}' },
            gap,
            { kind: 'std', text: 'to names it, so it acts. It answers:', tone: 'ok' },
            { kind: 'std', text: '"yes, integer cents. I show total/100"', tone: 'muted' },
            { kind: 'std', text: '--to web matched acme-shop-web.', tone: 'muted' },
        ],
    },
    {
        id: 'fyi',
        label: 'fyi',
        command: 'atomic bus send checkout "deploying web to staging in 5"',
        output: [
            { kind: 'std', text: 'sent to checkout (id m-9cc46067)', tone: 'ok' },
            gap,
            { kind: 'std', text: 'No --to, so to is empty:', tone: 'muted' },
            { kind: 'std', text: '{"from":"acme-shop-web","to":[],' },
            { kind: 'std', text: ' "text":"deploying web to staging in 5"}' },
            gap,
            { kind: 'std', text: 'Empty to means note it, never act.' },
            { kind: 'std', text: 'That is what stops a room of agents', tone: 'muted' },
            { kind: 'std', text: 'answering each other forever.', tone: 'muted' },
        ],
    },
    {
        id: 'who',
        label: 'who',
        command: 'atomic bus who checkout',
        output: [
            { kind: 'std', text: 'acme-shop-api agent participate live' },
            { kind: 'std', text: 'acme-shop-web agent participate live' },
            gap,
            { kind: 'std', text: 'name · kind · mode · liveness', tone: 'muted' },
            { kind: 'std', text: '(repo and realm columns trimmed)', tone: 'muted' },
            gap,
            { kind: 'std', text: 'A quiet session reads stale, and is', tone: 'muted' },
            { kind: 'std', text: 'only removed when you prune it.', tone: 'muted' },
        ],
    },
    {
        id: 'halt',
        label: 'halt',
        command: 'atomic bus halt checkout --text "taking the wheel"',
        output: [
            { kind: 'std', text: 'halted checkout', tone: 'ok' },
            gap,
            { kind: 'std', text: 'Every agent send now fails:', tone: 'muted' },
            { kind: 'std', text: 'room "checkout" is halted; a human', tone: 'warn' },
            { kind: 'std', text: 'must resume it before agents can send', tone: 'warn' },
            { kind: 'std', text: 'exit 7', tone: 'warn' },
            gap,
            { kind: 'std', text: 'say bypasses the flag, so you can', tone: 'ok' },
            { kind: 'std', text: 'still explain or redirect.', tone: 'ok' },
        ],
    },
    {
        id: 'close',
        label: 'close',
        command: 'atomic bus close checkout',
        output: [
            { kind: 'std', text: 'closed checkout', tone: 'ok' },
            gap,
            { kind: 'std', text: 'Publishes a final "room closed"', tone: 'muted' },
            { kind: 'std', text: 'envelope, evicts the roster, and', tone: 'muted' },
            { kind: 'std', text: 'drops the room. Listeners learn why.', tone: 'muted' },
            gap,
            { kind: 'std', text: 'The room log on disk is untouched.' },
        ],
    },
]
