---
layout: home
hero:
    name: Atomic
    text: "Make your AI coding agent plan and build in a way you can read and check."
    tagline: "Atomic is a free add-on for AI coding tools: Claude Code, Oh My Pi, and Codex. Plans arrive as diagrams, tables, and options instead of walls of text. Work lands in small reviewed changes, and pull requests carry proof of the work. Everything runs locally."
    actions:
        - theme: brand
          text: Get Started
          link: /guides/install
        - theme: alt
          text: How it works
          link: /reference/concepts
        - theme: alt
          text: GitHub
          link: https://github.com/damusix/atomic-claude
features:
    - icon: "\uF5AE"
      title: Plans you can read
      details: "<code>/atomic-plan</code> shows the result you get, the options side by side in a table, and the logic as a diagram. You approve that, not a wall of text. Nothing is built until you do."
    - icon: "\uF058"
      title: Small changes, each reviewed
      details: "<code>/implement</code> splits the work into pieces. A separate reviewer agent checks each piece against the plan before it is committed."
    - icon: "\uE13C"
      title: Pull requests with proof
      details: "Give <code>/autopilot</code> a description or an issue number. It plans, builds test first, has a second agent review the diff, and opens a PR whose description carries proof of the work."
    - icon: "\uF0E8"
      title: A map of your repo
      details: "<code>/refresh-wiki</code> writes a markdown wiki of your repo: frameworks, build and test commands, and where things live. <code>atomic code index</code> adds a code graph of 31 languages, SQL files included, so the agent looks up callers instead of guessing."
    - icon: "\uE4E2"
      title: See what your agent sees
      details: "<code>atomic serve</code> opens the wiki, graph, and search the agent reads as a read-only site on localhost. <code>atomic bus</code> gives concurrent agent sessions named rooms, so one hands work to another."
    - icon: "\uF5FD"
      title: Three AI coding tools
      details: "One install covers Claude Code, Oh My Pi, and Codex. Which commands, agents, and skills load depends on the tool."
      link: /guides/install#harnesses-and-targets
---

<div class="vp-doc home-extra">

## See it run


A tour of `atomic serve`: wiki pages, search, a SQL schema, two agents on the bus, plans, and the code graph.

<video src="/atomic-serve.mp4" autoplay loop muted playsinline style="width:100%;border-radius:8px;"></video>

## Try it on your repo


Install Atomic with two commands, build the wiki for one repo, and give the agent a real task.

<div class="home-cta">

[Run your first task →](/guides/getting-started)

</div>

</div>
