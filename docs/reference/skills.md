# Skills


Atomic ships 11 skills. The agent loads one when your request matches the trigger in the tables below, or when you name it. A skill sets how the agent is told to work; whether to load it is the agent's decision. The workflows you start yourself are on the [Commands](/reference/commands) page.


## Engineering habits


| Skill | Loads when you say... | What it does |
|-------|----------------------|--------------|
| `atomic-tdd` | "add a discount code to checkout", "fix the refund email" | Writes a failing test before the production code |
| `atomic-verify` | "done", "fixed", "passing", "ready to merge" | Checks the claim against fresh evidence. Code edited outside `/implement` also gets an independent review |
| `atomic-debug` | You paste a failing `python3 -m unittest` run, or say "the refund email is broken" | Finds the cause by testing hypotheses instead of patching symptoms |


## Shipping and review


| Skill | Loads when you say... | What it does |
|-------|----------------------|--------------|
| `atomic-git-discipline` | You ask for a commit, PR description, or to ship | Writes conventional commit messages and tells the agent to attach proof of work to every PR |
| `atomic-review` | "review this PR", "review the diff" | Applies one set of review rules for correctness, reuse, readability, and actionable findings |
| `atomic-planning` | You plan or test a proposal | Picks the method that settles the biggest uncertainty: evidence, pressure test, or challenge swarm |
| `atomic-retro` | `/retro`, "review this session" | Proposes evidence-backed improvements for your approval |


## Writing and knowledge


| Skill | Loads when you say... | What it does |
|-------|----------------------|--------------|
| `atomic-writing` | "draft the README", "write the docs", "write the spec" | Writes repo files in plain, literal language, with a diagram where the content has a shape |
| `atomic-documentation` | "doc this change", "what docs does this touch" | Finds the docs a change affects and updates them |
| `atomic-wiki` | You set up a bucket, capture notes, or query the wiki | Handles capture buckets, their indexes, and wiki questions. Repo wiki refresh stays manual with `/refresh-wiki` |
| `atomic-bus` | "join the bus", "ask the shop-api session", "watch the room" | Joins a named room so sessions can message each other. See [Message bus](/reference/bus) |
