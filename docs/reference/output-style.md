# Reply style


The Atomic output style is a set of rules for how the agent writes its replies: plain words, the answer first, and tables, trees, or numbered steps instead of paragraphs when the content has a shape. The point is that you can read a reply in seconds and decide. It is optional; commands, skills, agents, and wikis all work without it.


## Same answer, two styles


Question, asked in `shop-api`, the example repo of the fictional Acme Coffee shop: "Why does the refund email show the wrong amount?" Both replies below are illustrative.

Without the style:

> When a refund is issued, `refund_order` first looks up the order and the payment, then checks that the amount is not more than what is left on the order, and then charges the card and records the refund, and finally it builds the email by calling `refund_email_text`, which, as it turns out, formats the total of the order and not the amount that was refunded, so the customer sees the wrong number.

With the style, following the rules below (this is the "data passing between stages" shape):

```
Cause: refund_email_text formats order['total_cents'], not the refunded amount.

refund_order                           shop/refunds.py:21  has amount_cents
  -> refund_email_text(customer, order)  :31  amount_cents is not passed
  -> format_money(order['total_cents'])  :15  prints the order total

Order 5498: total $60.50, refunded $18.50. The email says $60.50.
```

The answer comes first, each stage is one line, and the arrows show where the refunded amount is lost.


## The rules


- Plain, literal words. Filler, hedging, and repetition are cut before reasoning or evidence is.
- The answer comes first, and a condition comes before its instruction.
- Technical terms, code blocks, and error messages are never altered.
- When code fully answers the question, the reply is the code.
- People evolved to recognize fruit and predators, not to read text. So content with a shape gets a matching format instead of a paragraph:

| Content | Format |
|---------|--------|
| Parent and child | Tree |
| Options with the same attributes | Table |
| Steps in order | Numbered list |
| Before and after | Diff |
| States | Arrow chain |
| Data passing between stages | Pipeline |
| Several items with the same fields | Aligned columns |

With two or fewer items, a reply stays a paragraph. Terminal replies use ASCII only, and files in `docs/` use Mermaid.

The style keeps Claude Code's built-in engineering guidance (`keep-coding-instructions: true`), so it adds to it and does not replace it. It applies to the main agent; subagents follow their own prompts.


## How it is selected


| Harness | What happens |
|---------|--------------|
| Claude Code | Install and the session-start hook set `"outputStyle": "Atomic"` in `~/.claude/settings.json` when the key is absent. An existing value is never overwritten |
| OMP | The style text is part of the Atomic block in the profile `AGENTS.md` |
| Codex | The style text is part of the Atomic block in `$CODEX_HOME/AGENTS.md`. Choosing another style is not supported there |

Only a user-level Claude install sets the key. An install into a project `.claude` folder writes nothing, because that file is committed and style is personal.

To choose a style for one project in Claude Code, run `/config` and pick **Output style**. This writes `.claude/settings.local.json`, which wins over the user-level value. The style is read at session start, so a change applies in the next session or after `/clear`.


## Opt out


```
atomic config set output_style.seed false
```

Then select another style with `/config`, or remove the `outputStyle` key from `~/.claude/settings.json`. Deleting the key alone does not work: with seeding on, the next session sets it again.

`atomic doctor` (check 14, `output-style`) reports the value in each settings file and flags a project-level `outputStyle` that may override the user-level one.
