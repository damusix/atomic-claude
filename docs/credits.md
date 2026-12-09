# Credits


Atomic builds on the projects and ideas below. Each one is worth running on its own terms.


## Ideas behind the design


**[Interpretable Context Methodology: Folder Structure as Agentic Architecture](https://arxiv.org/abs/2603.16021)** by Jake Van Clief and David McDermott. A folder structure can steer an agent's workflow. Atomic's scan reads a repo's layout and turns it into context for the agent.

**[Andrej Karpathy's LLM Knowledge Bases](https://x.com/karpathy/status/2039805659525644595).** Karpathy described an LLM compiling raw sources into a markdown wiki with summaries, backlinks, and an index, then answering questions by reading it. The [repo wiki](/reference/concepts#repo-wiki) applies that to one codebase, and the [realm wiki](/reference/concepts#realm-wiki) applies it across many.

**[Karpathy-inspired CLAUDE.md principles](https://github.com/multica-ai/andrej-karpathy-skills)** by multica-ai. Four rules for avoiding common LLM coding mistakes: think before coding, simplicity first, surgical changes, goal-driven execution. The principles in Atomic's steering file descend from them.


## Projects Atomic borrows from


| Project | Author | What Atomic took |
|---|---|---|
| [caveman](https://github.com/JuliusBrussee/caveman) | Julius Brussee | The compressed-output pattern. Atomic's output style grew from it, but reads like a colleague: full sentences when they help, diagrams where they communicate better. |
| [superpowers](https://github.com/obra/superpowers) | Jesse Vincent | TDD discipline, verify-before-done, subagent-driven development, and worktree workflows. Atomic keeps them but moves most into explicit slash commands instead of auto-firing skills. |
| [stop-slop](https://github.com/hardikpandya/stop-slop) (MIT) | Hardik Pandya | The rules behind `atomic-writing`, adapted for developer documentation. For essays and blog posts, use stop-slop directly. |
| [claude-improve](https://github.com/TerenceBristol/claude-improve) | Terence Bristol | The idea behind `/retro`: use session evidence to propose improvements for your approval. |
| [STORM](https://github.com/stanford-oval/storm) ([paper](https://arxiv.org/abs/2402.14207)) | Stanford OVAL | Independent expert perspectives find what one pass misses. `/challenge-swarm` applies that to design review: isolated expert lenses attack a written design in parallel and the result maps where they disagree. |
