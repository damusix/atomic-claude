# Changelog

## Unreleased


### Features

- Share selected realm files, folders, and team guidance through Git. Review and approve what to publish or link. Private instructions, unselected files, and local harness settings stay local.

### Bug Fixes

- Let OMP sessions join and use `atomic bus` without passing `--session`.
- Back up edited managed artifacts before updates and retire removed artifacts without leaving obsolete commands installed.
- Recover transactions whose first staging operation fails.
- Preserve canonical wiki cards when an OMP card changes from a symlink to a copy.
- Preserve user hook handlers when removing Atomic from a shared Claude hook group.
- Record Codex session-context, edit-time wiki-card, and configured model/effort probes without claiming resumed-session support.
- Complete first-run adoption and migration when an older binary invokes the new Claude refresh path.
- Keep unsupported capability warnings manual instead of reporting them fixed by doctor convergence.
- Keep runtime evidence collection working when a harness removes temporary files during capture.

### Documentation

- Add the 6.10 to 7.0 upgrade guide, including custom state locations, staged repository moves, and recovery limits.

## [8.1.1](https://github.com/damusix/atomic-claude/compare/v8.1.0...v8.1.1) (2026-12-09)


### Bug Fixes

* **code:** keep callers when their target's file is re-indexed ([#370](https://github.com/damusix/atomic-claude/issues/370)) ([1e360a6](https://github.com/damusix/atomic-claude/commit/1e360a672e8e9edc52ed24e2ba3da47a0f8afad4)), closes [#368](https://github.com/damusix/atomic-claude/issues/368)

## [8.1.0](https://github.com/damusix/atomic-claude/compare/v8.0.1...v8.1.0) (2026-12-08)


### Features

* **docs:** one fictional example project across the public docs ([#367](https://github.com/damusix/atomic-claude/issues/367)) ([f0f994f](https://github.com/damusix/atomic-claude/commit/f0f994fb3d1b324e2d3d976e99e12ad41ea5c8fb))

## [8.0.1](https://github.com/damusix/atomic-claude/compare/v8.0.0...v8.0.1) (2026-12-08)


### Bug Fixes

* **codex:** default to ~/.codex for enrollment ([#363](https://github.com/damusix/atomic-claude/issues/363)) ([040b243](https://github.com/damusix/atomic-claude/commit/040b2439d06a493eaa90120f70e911717b9c2acb))

## [8.0.0](https://github.com/damusix/atomic-claude/compare/v7.0.0...v8.0.0) (2026-12-07)


### ⚠ BREAKING CHANGES

* simplify Atomic workflows

### Features

* **commands:** add /with-subagents ([#359](https://github.com/damusix/atomic-claude/issues/359)) ([9949b12](https://github.com/damusix/atomic-claude/commit/9949b12d621f56dde287e6bb54dc692cd54724ec))
* **git-discipline:** require proof of work on every PR ([513a60b](https://github.com/damusix/atomic-claude/commit/513a60b703195de39bf5b26d555dbfdb4739a3c7))
* **git-discipline:** require proof of work on every PR ([#354](https://github.com/damusix/atomic-claude/issues/354)) ([a1d9c8b](https://github.com/damusix/atomic-claude/commit/a1d9c8bf5d216a19ec3d7cb1757424c7fedff86a))
* **realm:** share selected realm content ([a60d870](https://github.com/damusix/atomic-claude/commit/a60d870e337a5009a420096402b5424448d9251e))
* **rules:** add docs/business for human-stated rules ([#355](https://github.com/damusix/atomic-claude/issues/355)) ([46e7128](https://github.com/damusix/atomic-claude/commit/46e7128cc79d77ae6ab461c1862862fd0331bb63))


### Bug Fixes

* **bus:** recognize OMP session IDs ([1bca39f](https://github.com/damusix/atomic-claude/commit/1bca39f445802045ee2c838b40cbd43ef4a0e884))
* **harness:** grade omp static scope partial and correct wiki card warning ([#357](https://github.com/damusix/atomic-claude/issues/357)) ([79354ce](https://github.com/damusix/atomic-claude/commit/79354cefa00d2117659c20b06e9eb8f3a4172a4e))
* **realm:** keep setup guidance personal ([f6602d1](https://github.com/damusix/atomic-claude/commit/f6602d18df9ba9ebb4f897b939fca2c06ff3c57c))
* **wiki:** clarify the realm index ([4d88223](https://github.com/damusix/atomic-claude/commit/4d88223d03d3cc7743a3802303d18145f2835405))
* **wiki:** use the realm root as the wiki ([#349](https://github.com/damusix/atomic-claude/issues/349)) ([bf6bb83](https://github.com/damusix/atomic-claude/commit/bf6bb835dc095f755ad3fe300f2e76a2a5208b96))


### Code Refactoring

* simplify Atomic workflows ([4f7139c](https://github.com/damusix/atomic-claude/commit/4f7139c775b6d96550d643eaeb5b23da9d6dd4f5))

## [7.0.0](https://github.com/damusix/atomic-claude/compare/v6.10.0...v7.0.0) (2026-11-18)


### ⚠ BREAKING CHANGES

* move repository state from .claude to .atomic and retire legacy harness settings, Pi overrides, and reminder commands. Run atomic update; custom-root and recovery steps are documented in docs/guides/upgrade-7.md.
* **followups:** extra positional arguments to followups, serve, migrate, and validate config|bundle now exit 2 instead of being ignored.
* **wiki:** `bucket doc` drops `--router` (exit 2) and scaffolds <slug>/index.md + <slug>/01_raw/; the next scan writes an index.md into every non-skipped bucket folder, with no router or orphan entries.
* **wiki:** `wiki stamp`, `wiki mark-dirty`, `wiki bucket diff` and `bucket promote` are gone, along with the session-start nudge, `reflects_*` fingerprints, and `wiki/knowledge/` synthesis. `wiki stale` reports membership drift only; `bucket list` prints name/path.

### Features

* **docs:** restyle Mermaid diagrams ([#316](https://github.com/damusix/atomic-claude/issues/316)) ([f91a218](https://github.com/damusix/atomic-claude/commit/f91a2184e8bd011c74d0e7a5ec314c87983e7668))
* draw branching artifact flows as Mermaid ([33ae2fc](https://github.com/damusix/atomic-claude/commit/33ae2fccc9de67e87b72614c1758ff1fc7a865b2))
* draw branching artifact flows as Mermaid ([a0ba4e9](https://github.com/damusix/atomic-claude/commit/a0ba4e95ca1cfbc3fa3c9c8b0c565e835c81342b)), closes [#298](https://github.com/damusix/atomic-claude/issues/298)
* install Atomic across Claude Code, OMP, and Codex ([6f00ce8](https://github.com/damusix/atomic-claude/commit/6f00ce86a757cc9ed39b30463739cc6386f937cc))
* **serve:** restyle diagrams, open them in a zoom viewer ([#318](https://github.com/damusix/atomic-claude/issues/318)) ([fc41ae2](https://github.com/damusix/atomic-claude/commit/fc41ae2ff93ede5c74cbd01dc1adb8f36023f464))
* **style:** keep grammar in human-facing output ([#323](https://github.com/damusix/atomic-claude/issues/323)) ([fa05717](https://github.com/damusix/atomic-claude/commit/fa0571762d40a60fb7cf5490b67e036fb9315ed4))
* **wiki:** index every bucket folder, scaffold items as stages ([4832510](https://github.com/damusix/atomic-claude/commit/48325106a80b4ca4bb24811ace0e124a37356b56)), closes [#299](https://github.com/damusix/atomic-claude/issues/299)
* **wiki:** prompt for bucket stages in index stub and skill ([eae5297](https://github.com/damusix/atomic-claude/commit/eae529725d274f2407df841561c64f0df2728b9e))
* **wiki:** prompt for bucket stages in index stub and skill ([64c4186](https://github.com/damusix/atomic-claude/commit/64c4186292c532875a10b90ee00d506ee3ea9d1b))
* **wiki:** scope realm discovery with [realm] repos ([dcf4b4b](https://github.com/damusix/atomic-claude/commit/dcf4b4bd6ed14ac769eda83c24cf8fb0180f3d5e))
* **wiki:** scope realm discovery with [realm] repos ([8ee744d](https://github.com/damusix/atomic-claude/commit/8ee744de11d48104569c38b799c0dadd348b792a)), closes [#300](https://github.com/damusix/atomic-claude/issues/300)


### Bug Fixes

* batch non-blocking checkpoint findings ([#332](https://github.com/damusix/atomic-claude/issues/332)) ([c2c11c7](https://github.com/damusix/atomic-claude/commit/c2c11c798dd491bcac56724487b9100f0e4ed8a4))
* **commit:** let pr and squash merge run past a no-op step ([#313](https://github.com/damusix/atomic-claude/issues/313)) ([1d9ee74](https://github.com/damusix/atomic-claude/commit/1d9ee740fb4a6bc8b9e84a067524de8c2105a75e))
* **doctor:** skip refs without a repo wiki ([#336](https://github.com/damusix/atomic-claude/issues/336)) ([e1d38df](https://github.com/damusix/atomic-claude/commit/e1d38dfbb3be1a49ecf229b4332a39aa0bb064f7))
* **followups:** honor or reject flags after positionals ([#312](https://github.com/damusix/atomic-claude/issues/312)) ([b138062](https://github.com/damusix/atomic-claude/commit/b1380629e1d57170ad44882fb4f183f2d859b6bd))
* require exact case for wiki path links ([e09897c](https://github.com/damusix/atomic-claude/commit/e09897cbf9086d0095518d3da70028014ef6a6f9)), closes [#329](https://github.com/damusix/atomic-claude/issues/329)
* **signals:** keep stale fresh after a wiki refresh ([#326](https://github.com/damusix/atomic-claude/issues/326)) ([eb134bb](https://github.com/damusix/atomic-claude/commit/eb134bb812bc2910562a1e033e3c0fd492297b87)), closes [#325](https://github.com/damusix/atomic-claude/issues/325)
* **validate:** count clean files as PASS ([#307](https://github.com/damusix/atomic-claude/issues/307)) ([2617d17](https://github.com/damusix/atomic-claude/commit/2617d17ce861db169a6f4edb8d63d43f9edce7da))
* **validate:** fail unknown verb paths, scan indented fences ([#311](https://github.com/damusix/atomic-claude/issues/311)) ([5a2607d](https://github.com/damusix/atomic-claude/commit/5a2607d94638745f154e579577a6b9cfd7a93419))
* **wiki:** drop the realm wiki refresh requirement ([378cbe4](https://github.com/damusix/atomic-claude/commit/378cbe4eb5e2d6a5087b2e4e62a8fb58e278a532)), closes [#301](https://github.com/damusix/atomic-claude/issues/301)
* **wiki:** let scan accept the wiki/ that init --scope realm wrote ([#310](https://github.com/damusix/atomic-claude/issues/310)) ([5783148](https://github.com/damusix/atomic-claude/commit/5783148a6a078893c9d03af0cd3582e0984b1b73))

## [6.10.0](https://github.com/damusix/atomic-claude/compare/v6.9.0...v6.10.0) (2026-10-01)


### Features

* **docs:** add atomic docs index [--check] ([86e0c00](https://github.com/damusix/atomic-claude/commit/86e0c00f35527b14bc1bf480cb1b6363c7f7c2c2))


### Bug Fixes

* cut index descriptions at a word boundary ([dd36c60](https://github.com/damusix/atomic-claude/commit/dd36c60e88da16a2f534269c96f1328ad3edc9cb))
* **wiki:** write the realm scope marker on scan ([115eb37](https://github.com/damusix/atomic-claude/commit/115eb374cf40fddaba5b6da4857d5aa430c247f3))

## [6.9.0](https://github.com/damusix/atomic-claude/compare/v6.8.0...v6.9.0) (2026-09-24)


### Features

* **bus:** add atomic bus remote add|list|test|remove ([7d35cd1](https://github.com/damusix/atomic-claude/commit/7d35cd1de904b957432695985cd08da64a33bdb9))


### Bug Fixes

* **config:** keep [bus.remotes] across config writes ([7d35cd1](https://github.com/damusix/atomic-claude/commit/7d35cd1de904b957432695985cd08da64a33bdb9))
* **config:** list and recognize every bundled agent ([7d35cd1](https://github.com/damusix/atomic-claude/commit/7d35cd1de904b957432695985cd08da64a33bdb9))

## [6.8.0](https://github.com/damusix/atomic-claude/compare/v6.7.0...v6.8.0) (2026-09-21)


### Features

* **atomic-writing:** add structural AI tells reference ([be5fd01](https://github.com/damusix/atomic-claude/commit/be5fd01a62601c87411c12170336d9bd712a0966))
* **bus:** shared gateway key via ATOMIC_BUS_KEY ([9598c82](https://github.com/damusix/atomic-claude/commit/9598c823cf9bbda18f42d8a42a3529cc2990cef2))
* **code:** add atomic code comments verb and [comments] max_lines ([f4ecc46](https://github.com/damusix/atomic-claude/commit/f4ecc461186ac1d2f98ae8507ae0466bbf7bda39))
* mermaid layout limits and design-diagram carry-over ([f6fd68f](https://github.com/damusix/atomic-claude/commit/f6fd68fd33686e38f3a2ea85ddcb15b299ee036a)), closes [#272](https://github.com/damusix/atomic-claude/issues/272)
* **retro:** add atomic retro extract and point the retrospective at it ([1a2bd5a](https://github.com/damusix/atomic-claude/commit/1a2bd5a417be175dfaaf9487ad7bd57c4893a8b3)), closes [#270](https://github.com/damusix/atomic-claude/issues/270)
* **review-gate:** gate ad-hoc completion claims with a named review ([f56ea06](https://github.com/damusix/atomic-claude/commit/f56ea068903b729fad39f8dab7e7a4a1dfd0e992)), closes [#271](https://github.com/damusix/atomic-claude/issues/271)
* **wiki:** ban counts of repo things from wiki pages ([f35ce98](https://github.com/damusix/atomic-claude/commit/f35ce98e1434aa303ca60db903b957b02af4c8d2))


### Bug Fixes

* **atomic-writing:** name the replacement when splitting a so-join ([39d1494](https://github.com/damusix/atomic-claude/commit/39d1494ed71dbb2029543011e72773bb3a74885e))
* **mdlink:** bracket link destinations with spaces ([ed00a6c](https://github.com/damusix/atomic-claude/commit/ed00a6c1e55bf3abdcbf85f2e3b7770b3b547e74)), closes [#262](https://github.com/damusix/atomic-claude/issues/262)
* **release:** anchor the next channel on v6.7.0 ([ffca359](https://github.com/damusix/atomic-claude/commit/ffca3599cca45c00448c6ef63bb65afeaadc4417))
* **release:** back-merge main into next and anchor on v6.7.0 ([d7e41a4](https://github.com/damusix/atomic-claude/commit/d7e41a44896699874a39c7c28f54ea297b9acbae))
* **release:** re-base the next channel above 6.7.0 ([a9b750f](https://github.com/damusix/atomic-claude/commit/a9b750ff04c5be9fd9b3be030d578f5998d97d58))
* **release:** restore the next channel's tagged anchor ([3691ee5](https://github.com/damusix/atomic-claude/commit/3691ee5a4b061c8d59215e75cd5daca2694fc9ec))
* **wiki:** match &lt;wikis&gt; tags as whole lines when reading ([ed4e436](https://github.com/damusix/atomic-claude/commit/ed4e4369f4863a7088619a24c1149468bba68672)), closes [#263](https://github.com/damusix/atomic-claude/issues/263)

## [6.7.0](https://github.com/damusix/atomic-claude/compare/v6.6.1...v6.7.0) (2026-09-16)


### Features

* add /deslop standing-code convention audit ([0e8d9a3](https://github.com/damusix/atomic-claude/commit/0e8d9a3e49715cf31ef5ed4c143f554116339c91))
* add /implement, main-agent implementation loop ([7534167](https://github.com/damusix/atomic-claude/commit/753416712e268d3303fbad7d004335e060081bd9))
* **bus:** host atomic bus over a network with per-machine keys ([2a0ce82](https://github.com/damusix/atomic-claude/commit/2a0ce82203b84fb56ffdb17cb1a180a3c6a1abc8))
* **docs:** generate sitemap, bump vitepress to alpha.20 ([e1c1dae](https://github.com/damusix/atomic-claude/commit/e1c1dae029a2d8e7d9b77f0dba93daba40def59a))
* gate main-agent code edits with a reviewer ([bd58f42](https://github.com/damusix/atomic-claude/commit/bd58f42e21a760acde847ce32e7c6d447859e9f2))
* seed the atomic output style at the user level ([ec5ae5e](https://github.com/damusix/atomic-claude/commit/ec5ae5e9051b33cd59f08aa8c66d504f1fefdd74))
* **serve:** sticky repo pick and plan provenance ([#235](https://github.com/damusix/atomic-claude/issues/235)) ([571ca70](https://github.com/damusix/atomic-claude/commit/571ca70797cbee39526b85afe2155e8b38dfddff)), closes [#234](https://github.com/damusix/atomic-claude/issues/234)
* share one loop across implementation verbs ([6f6f955](https://github.com/damusix/atomic-claude/commit/6f6f95584f93f69cf072a85a1550910976afef06))
* trim the output style and the global CLAUDE.md contract ([3211d2d](https://github.com/damusix/atomic-claude/commit/3211d2d8a3bff8ef2bdb069458be2252bcd7f88f))
* **update:** add --pre prerelease channel ([12eda46](https://github.com/damusix/atomic-claude/commit/12eda46cc524c54d0131272ef996eb57220812c2))
* **wiki:** path-scoped pointer cards per domain ([6469e19](https://github.com/damusix/atomic-claude/commit/6469e1957efe2e1e7e80de81b9e6bc67d8b86939))


### Bug Fixes

* **docs:** restore nav blur on vitepress alpha.20 ([a321b9a](https://github.com/damusix/atomic-claude/commit/a321b9ae14e4e3d0904d7fb38a7e805fd80c2dbc))
* **git-discipline:** require a conventional PR title for squash merges ([8ab70e3](https://github.com/damusix/atomic-claude/commit/8ab70e38e0e550282158b98eebe73bfb520365bd))
* stop two timing tests failing on CI hardware ([d8fce1f](https://github.com/damusix/atomic-claude/commit/d8fce1fa05a211b3d599d9c06e5a4f45a2d54030))
* **update:** tick download progress every 100ms ([a50e873](https://github.com/damusix/atomic-claude/commit/a50e87322b7204981b8a1558c772f1cd7942b0e7))
* **wiki:** nest pointer card collections one entry per line ([a116067](https://github.com/damusix/atomic-claude/commit/a116067445260eeefff08df69c95cf688215c07e))

## [6.6.1](https://github.com/damusix/atomic-claude/compare/v6.6.0...v6.6.1) (2026-08-24)


### Bug Fixes

* retire refresh-signals paths in shipped commands ([eb4b6af](https://github.com/damusix/atomic-claude/commit/eb4b6af5fd815516a3da38e262ec6e48c4ca8606))
* **selfupdate:** download progress + stall abort ([ec12c32](https://github.com/damusix/atomic-claude/commit/ec12c32dfeb0681cfaf3124b8f597a6f8f8a156e))
* **site:** keep nine player tabs on one line ([a8b9aa9](https://github.com/damusix/atomic-claude/commit/a8b9aa942ac76860d01f6ab7fbf19aeef41687e4))

## [6.6.0](https://github.com/damusix/atomic-claude/compare/v6.5.0...v6.6.0) (2026-08-23)


### Features

* /quick-fix ends with the auditor ([47b05e6](https://github.com/damusix/atomic-claude/commit/47b05e67b50cf9d1fcdbd06ec4dff5a7ad304adb))
* **marketing:** incremental demo scenes, search/external/about, cached graph ([7896113](https://github.com/damusix/atomic-claude/commit/78961132d7482669bf6bafc2f220b4acc2280bda))
* readability is a defect class across implementer, reviewer, and auditor ([4489fcc](https://github.com/damusix/atomic-claude/commit/4489fcc3dded2a9e2a45de6a69756ad9091e6b63))
* unpin the auditor's model and let it write findings to the scratchpad ([4b20d2d](https://github.com/damusix/atomic-claude/commit/4b20d2d449f887c24f734657b5de58ac306ba34f))


### Bug Fixes

* drop the 6-iteration soft-stop from the implement loop ([3552825](https://github.com/damusix/atomic-claude/commit/355282501bbbf60d13a406b69c2ba066b146ab40))
* ledger wording — readability 🟡 is not a non-blocking category ([cc55136](https://github.com/damusix/atomic-claude/commit/cc5513637250a3f601c0ac2e6f8625a6c07f753d))
* **marketing:** open the search scene inside a member so the plans tab has hits ([923e771](https://github.com/damusix/atomic-claude/commit/923e7713c00b0a6a9c0c307487ec514773a7ce35))
* **release:** scope release-please to the repo root ([2afcbaf](https://github.com/damusix/atomic-claude/commit/2afcbaf8bd48b2d0a564e625dca15f7abf546276))
* **serve:** plans cache sees commits, bundle fetch by own worktree ([0e0341d](https://github.com/damusix/atomic-claude/commit/0e0341d105ffcc79502c11a38c3a963abe5c6132))
* **serve:** plans page merged-ness and bundle attribution ([3892819](https://github.com/damusix/atomic-claude/commit/38928191e5d3fa10c910c83e75f79622fdbde3b7))
* **serve:** style the search page tabs for their Ark buttons ([2109671](https://github.com/damusix/atomic-claude/commit/21096716eebe84b80704c14b4a601717d6530d7d))

## [6.5.0](https://github.com/damusix/atomic-claude/compare/v6.4.0...v6.5.0) (2026-08-21)


### Features

* atomic scratchpad verb, project-keyed state home, and the Plans surface ([7d9645f](https://github.com/damusix/atomic-claude/commit/7d9645f4362a0df288bf067040f5af6021258a97))

## [6.4.0](https://github.com/damusix/atomic-claude/compare/v6.3.0...v6.4.0) (2026-08-19)


### Features

* [scan] config, writing floors, docs overhaul ([b18e5ef](https://github.com/damusix/atomic-claude/commit/b18e5ef50e8ac001eeb4345b6271be7178748cca))
* [scan] config, writing floors, docs overhaul ([a64ceb3](https://github.com/damusix/atomic-claude/commit/a64ceb313205cedc8f60a77d2890e71f0e0d08b5))
* **serve:** find in file, Message Bus session controls, and a cleaner index ([3405c30](https://github.com/damusix/atomic-claude/commit/3405c3085ed2e2f5eda5b3711a6d06e7a583e49c))
* **serve:** rework document rendering for legibility ([862c6d3](https://github.com/damusix/atomic-claude/commit/862c6d3348e51c0173a085d75f3d48b5e33e2636))
* **serve:** rework document rendering for legibility ([1f7102f](https://github.com/damusix/atomic-claude/commit/1f7102f518a39b3819d67ac585d494aa0e3413bc))

## [6.3.0](https://github.com/damusix/atomic-claude/compare/v6.2.1...v6.3.0) (2026-08-17)


### Features

* one voice for every file, preloaded agent skills ([#201](https://github.com/damusix/atomic-claude/issues/201)) ([226d5e3](https://github.com/damusix/atomic-claude/commit/226d5e3838f6e454dc18ace0f383610b3fa56336))
* **serve:** rework the viewer — focus canvas, schema wall, graph overhaul ([6e63153](https://github.com/damusix/atomic-claude/commit/6e63153e1b5a111a6b13e38bf4b040a375bb7b69))
* **wiki:** give docs a page contract and an agent that follows it ([f56c384](https://github.com/damusix/atomic-claude/commit/f56c3841326a0ceb331928e231f4cb84ed96eb9f))


### Bug Fixes

* **bundle:** let the mirror build without its own output ([1906f8a](https://github.com/damusix/atomic-claude/commit/1906f8a8048527fdae46777b1c44c4d38a448754))
* **wiki:** accept stamp flags after the file argument ([b194c06](https://github.com/damusix/atomic-claude/commit/b194c06fbab2f9a53a2afe0b3d71d62ef4af9873)), closes [#158](https://github.com/damusix/atomic-claude/issues/158)
* **wiki:** honor -- terminator in stamp arg parsing ([ea078c1](https://github.com/damusix/atomic-claude/commit/ea078c177679b32cf3ec1613d6f9784e94b074b7)), closes [#158](https://github.com/damusix/atomic-claude/issues/158)


### Performance Improvements

* **ci:** share the wasm compilation cache, stop refreshing profiles in tests ([2ee7042](https://github.com/damusix/atomic-claude/commit/2ee70428f9e39ff39797ddb8a94b651ef6b78aeb))

## [6.2.1](https://github.com/damusix/atomic-claude/compare/v6.2.0...v6.2.1) (2026-08-10)


### Bug Fixes

* **code:** replace __serve verb with mcp --daemon flag ([16bd5df](https://github.com/damusix/atomic-claude/commit/16bd5df62bc4e945a611f23693ce16b7216dd3fe)), closes [#193](https://github.com/damusix/atomic-claude/issues/193)
* **plan:** design docs pair implementation with usage sample ([ba99abf](https://github.com/damusix/atomic-claude/commit/ba99abfd7f424eab2617d8ca4946e58cba8dc2f1))
* **prompt:** serve implementer/reviewer briefs ([4def95e](https://github.com/damusix/atomic-claude/commit/4def95e2a500b720a0cdc4ed0fe064180a42c6f3))
* **serve:** bus transcript modal newest-first + layout ([#194](https://github.com/damusix/atomic-claude/issues/194)) ([d444c1b](https://github.com/damusix/atomic-claude/commit/d444c1b2f35f87ab0aa49abcbd46d2cab90abbf8))

## [6.2.0](https://github.com/damusix/atomic-claude/compare/v6.1.0...v6.2.0) (2026-08-09)


### Features

* **selfupdate:** staged updates via state.json ([5db4408](https://github.com/damusix/atomic-claude/commit/5db4408474274760be1a6be2fdc3d1f1a3f65664))


### Bug Fixes

* **plan:** allow multiple diagrams and pseudocode in design docs ([#190](https://github.com/damusix/atomic-claude/issues/190)) ([11bf44e](https://github.com/damusix/atomic-claude/commit/11bf44eba899d708b1a15a10c998211a5dd3b5f3))

## [6.1.0](https://github.com/damusix/atomic-claude/compare/v6.0.2...v6.1.0) (2026-08-09)


### Features

* **codeintel:** import resolution, local-var suppression, package hubs ([682e6bb](https://github.com/damusix/atomic-claude/commit/682e6bb3b5ae557960802dd447b7be0d3b3cddf4))
* **repl:** persistent interpreter sessions ([649032f](https://github.com/damusix/atomic-claude/commit/649032f9147655f05dfb74e6b6796c357c6cbd80))
* **serve:** bus chat page + atomic bus read ([2177d45](https://github.com/damusix/atomic-claude/commit/2177d45df5b24dd553a19d1765e620df8ce69b63))

## [6.0.2](https://github.com/damusix/atomic-claude/compare/v6.0.1...v6.0.2) (2026-08-04)


### Bug Fixes

* point stale CLI hints at current verbs ([4948573](https://github.com/damusix/atomic-claude/commit/4948573c3cf13a70774e1fbeeaa753c1bd8002d2))

## [6.0.1](https://github.com/damusix/atomic-claude/compare/v6.0.0...v6.0.1) (2026-08-04)


### Bug Fixes

* drop AI phrasing and align product messaging ([f3f981d](https://github.com/damusix/atomic-claude/commit/f3f981d7bab8e3c086de192b0c07172f4cc04bf0))

## [6.0.0](https://github.com/damusix/atomic-claude/compare/v5.9.0...v6.0.0) (2026-07-30)


### ⚠ BREAKING CHANGES

* per-user state now lives at ~/.atomic; the first run of any verb migrates the legacy dir and leaves a compat symlink at the old path. Installed CLAUDE.md @-refs update via atomic claude install.
* new worktrees land in .claude/worktrees/ instead of .worktrees/; repo init no longer scaffolds the root .worktrees/ rule.
* the four artifact names above change, and the retrospective-learning run-log paths move (improve-runs -> retro-runs), so prior /atomic-improve run logs are not read by the renamed command.
* **wiki:** fold /refresh-signals into /refresh-wiki via skill-router
* **wiki:** rename atomic-signals-inferrer to atomic-wiki-inferrer

### Features

* add /challenge-swarm multi-lens design gate ([#121](https://github.com/damusix/atomic-claude/issues/121)) ([a7806ab](https://github.com/damusix/atomic-claude/commit/a7806abd373d382c226e2e7b965ae38c91aca86e))
* add /quick-fix implement-review loop ([ee7dd61](https://github.com/damusix/atomic-claude/commit/ee7dd61e9a04cd57c7c9a4e2984d9926c0618a99))
* add atomic template doc-skeleton verb ([69f33cf](https://github.com/damusix/atomic-claude/commit/69f33cf8e86cb53fdffa58495b0444d66e569ea2))
* add atomic template doc-skeleton verb ([0187c4e](https://github.com/damusix/atomic-claude/commit/0187c4e588e1d296ab98fa2999e73944f364702f))
* **agents:** add atomic-where orientation convention, wire /atomic-help ([9b97086](https://github.com/damusix/atomic-claude/commit/9b97086d596e7d438657028c6507ddd4f857f3f4))
* **agents:** atomic config agents interactive tier selector ([53b62d8](https://github.com/damusix/atomic-claude/commit/53b62d803420b1030f154fe50792e6af4adeccfa))
* **agents:** config [agents] per-agent model-tier overrides ([99421b6](https://github.com/damusix/atomic-claude/commit/99421b6b1a85085a8d406320596813bdedd45e51))
* **agents:** patch model: frontmatter from config at install time ([afcded6](https://github.com/damusix/atomic-claude/commit/afcded62254e918c27558c5418f3db3765457c6c))
* **agents:** surface model overrides in resolved config + docs + help ([45e8061](https://github.com/damusix/atomic-claude/commit/45e80611741e294f998af1fa91e32d572251b0c4))
* atomic bus — inter-session messaging over named rooms ([#171](https://github.com/damusix/atomic-claude/issues/171)) ([db0b85d](https://github.com/damusix/atomic-claude/commit/db0b85dca904af169d56127d8012204284288671))
* atomic repo init + nested .claude/.gitignore ([d343655](https://github.com/damusix/atomic-claude/commit/d34365580f1579558d4d2c3082292709549b2d5f))
* atomic repo init + nested .claude/.gitignore ([8b2e9e6](https://github.com/damusix/atomic-claude/commit/8b2e9e65aab8d2f1cafb64d832d9d77fc97e5965)), closes [#125](https://github.com/damusix/atomic-claude/issues/125)
* **code-intel:** apply .claude/atomic.toml ignore globs at index discovery ([4e0482b](https://github.com/damusix/atomic-claude/commit/4e0482b1637ace6c926c8d6bb321808b2251c888))
* **codeintel:** index-anchored SQL string-match extraction ([e79ea29](https://github.com/damusix/atomic-claude/commit/e79ea29090312403aef4c6a60e6c88891f76fee5))
* **config:** auto-detect agent harness for repo path resolution ([7d311fc](https://github.com/damusix/atomic-claude/commit/7d311fc7d71b75f11660ff9e341c0baa6513e58c)), closes [#150](https://github.com/damusix/atomic-claude/issues/150)
* **config:** per-agent model + reasoning effort under [claude.agents] ([31e73af](https://github.com/damusix/atomic-claude/commit/31e73afb5c975d221bd928542ab225fc6d7a4bfa))
* **config:** repo-scoped .claude/atomic.toml loader + ignore matcher ([18650bf](https://github.com/damusix/atomic-claude/commit/18650bff3eb0eee0f26c3dcb941a7d3146631323))
* **config:** resolve Pi agent overrides via atomic config resolve ([7b38d44](https://github.com/damusix/atomic-claude/commit/7b38d44e5e99d1ded4c7f5c9489661374466ea22))
* declare repo and realm scope in .claude/atomic.toml ([#173](https://github.com/damusix/atomic-claude/issues/173)) ([ef64de2](https://github.com/damusix/atomic-claude/commit/ef64de2c1a6e8978e1d8ed970f4cc8cd85b7a35f))
* **doctor:** validate repo-scoped .claude/atomic.toml (category 13) ([9ee51f5](https://github.com/damusix/atomic-claude/commit/9ee51f561388065ebe55eb09a2c85bf9cac887f9))
* forbid AI bylines in PRs and subagent commits ([aded10a](https://github.com/damusix/atomic-claude/commit/aded10a5cca5a096809f93f78f9722d70ce41989))
* **git-discipline:** extend the skill to PR titles and bodies ([02eb01e](https://github.com/damusix/atomic-claude/commit/02eb01e6c20e4d5c22934dc0f9b84797f905e03b))
* **hooks:** surface atomic-where orientation nudge at session start ([8f2c3e6](https://github.com/damusix/atomic-claude/commit/8f2c3e6291d8558a1e4bbbe467f38f2274ce05fd))
* **migrate:** atomic migrate verb + signals relocation step + update hook ([84f7cf9](https://github.com/damusix/atomic-claude/commit/84f7cf9e02e276ca36ce46aef194bafc0becf771))
* **migrate:** config [install] schema v2 (version + artifacts manifest) ([509b0e2](https://github.com/damusix/atomic-claude/commit/509b0e26cbec751a34b5d5cf13257c56be3fb122))
* **migrate:** doctor migration-drift nudge + help + install guide ([d51d4fd](https://github.com/damusix/atomic-claude/commit/d51d4fde6f7100652fd8e5fc81541da62f6ec925))
* **migrate:** install manifest write + prune + uninstall scoping ([72ef891](https://github.com/damusix/atomic-claude/commit/72ef891db7492512e7f96efdaf2e9c13ee735ac0))
* **migrate:** versioned migration runner + exported CompareSemver ([3382605](https://github.com/damusix/atomic-claude/commit/3382605579995d4d48b4f91cb34c3e7705d044be))
* move user state to ~/.atomic; add harness.dir path routing ([6d7b7d0](https://github.com/damusix/atomic-claude/commit/6d7b7d091eaa0c240b02b872cc45422fb720dedd)), closes [#150](https://github.com/damusix/atomic-claude/issues/150)
* **output-style:** add sentence rules with examples ([78a8c0a](https://github.com/damusix/atomic-claude/commit/78a8c0aeb8a896b0576c1ea5dda340b194ce0b8f))
* **serve:** /api code-intel and dashboard endpoints (CP4) ([68a988e](https://github.com/damusix/atomic-claude/commit/68a988e43561032e293df84699b1f7d49bef3711))
* **serve:** /api content endpoints — page, file, rail, nav (CP2) ([cad9d5d](https://github.com/damusix/atomic-claude/commit/cad9d5d0bdf1ea4a9d92cb1d4406ad8e34cef68a))
* **serve:** /api search endpoints — md, code, stream (CP3) ([9efc581](https://github.com/damusix/atomic-claude/commit/9efc5817956f592e2ce8c315e4d10d957f79c417))
* **serve:** /code/graph/data exports a repo's full symbol graph ([7943b5d](https://github.com/damusix/atomic-claude/commit/7943b5dedb1500b528d71fa57256e751d4c1af96))
* **serve:** 8-hue two-band graph palette with degree shading ([328b3b9](https://github.com/damusix/atomic-claude/commit/328b3b98cec7753281735efb73a2740d8ea5687b))
* **serve:** bun react frontend baseline scaffold ([95abda7](https://github.com/damusix/atomic-claude/commit/95abda7ede2cd54eefd7f6a3148b5b4de8f2dc4f))
* **serve:** bun+react frontend build pipeline scaffold (CP1) ([9fb403c](https://github.com/damusix/atomic-claude/commit/9fb403c9e5a803b7d90ed11f8c799edca12b0e05))
* **serve:** code graph view profile renders the full symbol graph ([8f6a8ce](https://github.com/damusix/atomic-claude/commit/8f6a8ce669f5b4e6359c5c5ba2af24a2f303291a))
* **serve:** color Index and Domain graph nodes distinctly ([dd03b9d](https://github.com/damusix/atomic-claude/commit/dd03b9d1710dca15da83a2a0b2e055af9f38827f))
* **serve:** committed headless gate harness for the graph views ([2629b88](https://github.com/damusix/atomic-claude/commit/2629b884c06b7063455266d2062f6bd5a93ec415))
* **serve:** cosmos interaction and styling parity ([a111fb2](https://github.com/damusix/atomic-claude/commit/a111fb2ea56d413e8e4dd8e1f905367a0e62e316))
* **serve:** cosmos.gl graph engine and per-repo code graph view ([56c392b](https://github.com/damusix/atomic-claude/commit/56c392b0f5db027152dbd1c0a4f15550269d671b))
* **serve:** DOM label overlay with zoom fade ([9b83ecc](https://github.com/damusix/atomic-claude/commit/9b83ecc88940d24879e32aec2ca0470cc507e326))
* **serve:** font awesome file icons in the nav tree ([daf76b1](https://github.com/damusix/atomic-claude/commit/daf76b17a84800cc039e511ca7e5a6eae7411959))
* **serve:** graph hover highlighting, zoom clamps, 8-14px nodes, brighter edges ([742c833](https://github.com/damusix/atomic-claude/commit/742c8331145f91b95431ec0cff6f54cc8e70dab4))
* **serve:** graph pane gains Docs|Code switcher and realm member picker ([928f925](https://github.com/damusix/atomic-claude/commit/928f925cdc8facef49d523f4c82158f6e6be26d9))
* **serve:** left nav as one collapsible ark treeview ([9cc5a7f](https://github.com/damusix/atomic-claude/commit/9cc5a7f480d40272d31d9475addf8ca7d714d176))
* **serve:** live drag physics with overlap resolution ([4ae6fb2](https://github.com/damusix/atomic-claude/commit/4ae6fb249d4218774acdc22728e0268fdf82e7c7))
* **serve:** live-reload open tabs on filesystem change ([#122](https://github.com/damusix/atomic-claude/issues/122)) ([8144fb9](https://github.com/damusix/atomic-claude/commit/8144fb960612e811dfd2a55172a9e7b52708a4f6))
* **serve:** live-reload reconcile + retheme cascade (CP11) ([9998e15](https://github.com/damusix/atomic-claude/commit/9998e1506fa0ad917fe66d974a488b6fd71664b9))
* **serve:** mount system graph on cosmos.gl ([367a469](https://github.com/damusix/atomic-claude/commit/367a469b135f6184c784520f3fb99880367d172a))
* **serve:** react code modal — ark dialog, back-stack, dedup (CP9) ([3925ea7](https://github.com/damusix/atomic-claude/commit/3925ea71bc549a0b845979700e2d874b9d2e4b0f))
* **serve:** react dashboards — schema, status, external (CP10) ([2f17f26](https://github.com/damusix/atomic-claude/commit/2f17f26a867ddd1b0dae77cf4c51d45d89060090))
* **serve:** react graph mode via carried cosmos engine (CP8) ([3eab462](https://github.com/damusix/atomic-claude/commit/3eab46264a525c57d058436cf9df8e3f07f7eee6))
* **serve:** react page view + rail (CP6) ([a5fdf1b](https://github.com/damusix/atomic-claude/commit/a5fdf1b15397107ead1f3e9d4342591c3906b496))
* **serve:** react search — ark combobox palette + sse search page (CP7) ([a56ca97](https://github.com/damusix/atomic-claude/commit/a56ca97efdb02e0b70f65caae9653df1e5024e6d))
* **serve:** react shell — routing, theme, ark treeview nav (CP5) ([f94b5bc](https://github.com/damusix/atomic-claude/commit/f94b5bc529f25d32f37993dfb32da861937fc110))
* **serve:** realm nav repos expand as navigable folder trees ([d605251](https://github.com/damusix/atomic-claude/commit/d6052516b74abc43b5232c140b0569b7ea3156c2))
* **serve:** seed-and-pause cache, drag reheat, URL view state ([7874307](https://github.com/damusix/atomic-claude/commit/7874307b8cd00e5f60c5b594d51f012069bf10af))
* **serve:** shift-click pins node highlight, second shift-click opens ([23604eb](https://github.com/damusix/atomic-claude/commit/23604eb52df1f0e9cd965e6afcbb0017c2a3f89c))
* **serve:** vendor cosmos.gl, drop cola ([affdf1e](https://github.com/damusix/atomic-claude/commit/affdf1e93e11b09a8723c180a8e579c8d68786cc))
* **signals:** inferrer writes docs/wiki/ with OKF frontmatter + control blocks ([52c4023](https://github.com/damusix/atomic-claude/commit/52c4023e0121a9d98c2b60798a82a3615e7f24c6))
* **signals:** relocate deterministic scan to docs/wiki/scan.md ([ad5b49f](https://github.com/damusix/atomic-claude/commit/ad5b49f8736c68b3a19c2b663d912b9fbc1cb4df))
* **spec:** require change tree + flows in every spec ([#115](https://github.com/damusix/atomic-claude/issues/115)) ([02bdb3d](https://github.com/damusix/atomic-claude/commit/02bdb3dc8022adbf7741973af0c00514ff5d42bb))
* surface graphignore config across agents, help, docs; dogfood vendor exclusion ([9c54b1c](https://github.com/damusix/atomic-claude/commit/9c54b1c17436f73ef7c9ac07f25dd5e5ee3bdb53))
* **where:** add internal/where package + atomic where verb ([31fe495](https://github.com/damusix/atomic-claude/commit/31fe49564b4ebdf382075a02cfa46a83ead40c7b))
* **wiki:** add atomic wiki init --scope repo|realm verb ([c47aeca](https://github.com/damusix/atomic-claude/commit/c47aeca86bc7c03e241f797568bb975031602a02))
* **wiki:** atomic-setup writes &lt;wiki-type&gt; scope marker ([749a2b9](https://github.com/damusix/atomic-claude/commit/749a2b9437add9cd07ecf682a9e3ed21c8e72e71))
* **wiki:** deterministic two-level bucket index + doc/skill scaffold verbs ([f623a27](https://github.com/damusix/atomic-claude/commit/f623a27e95e84dce46e3d07a68896ba667ee9cb2))
* **wiki:** fold /refresh-signals into /refresh-wiki via skill-router ([2f4d73f](https://github.com/damusix/atomic-claude/commit/2f4d73f5d11796c2acd8bc674190e7e7956c36c3))
* **wiki:** git-as-prev-store drift baseline + scan-sha tiebreaker ([2691a08](https://github.com/damusix/atomic-claude/commit/2691a08a9eeeaf99a3a0714019ce97fe7557da20))
* **wiki:** register stamp as public subcommand ([efb3f8c](https://github.com/damusix/atomic-claude/commit/efb3f8cb3649c98bc94a69b9ea944dd150e31ffc))
* **wiki:** rename atomic-signals-inferrer to atomic-wiki-inferrer ([9dcacca](https://github.com/damusix/atomic-claude/commit/9dcaccab04688d80d75d9c6b6c317efcd58e3a33))


### Bug Fixes

* C5 email false-positive + /report-issue PII redaction ([#160](https://github.com/damusix/atomic-claude/issues/160)) ([7bb46b8](https://github.com/damusix/atomic-claude/commit/7bb46b84a08ec7a8f8a350cab197939aeeea722a))
* **ci:** install bun in test job and isolate frontend test state ([#156](https://github.com/damusix/atomic-claude/issues/156)) ([b81591d](https://github.com/damusix/atomic-claude/commit/b81591dc080acb0625b53bf92a177e1f058a63dc))
* **claudeinstall:** apply [agents] tier overrides in Diff ([#136](https://github.com/damusix/atomic-claude/issues/136)) ([c21d76b](https://github.com/damusix/atomic-claude/commit/c21d76b206abe2f1d36eb7efc8d4ec114d30e503)), closes [#129](https://github.com/damusix/atomic-claude/issues/129)
* **cli:** make the global --repo flag actually parse ([7bfb09f](https://github.com/damusix/atomic-claude/commit/7bfb09f73301c12ea26662409efed1911b2cc218))
* **code-intel:** dangling-owner refs no longer kill resolution ([eb26981](https://github.com/damusix/atomic-claude/commit/eb26981a7f0f833a65a30ec571f36a372946a87c))
* **code-intel:** rewire Svelte top-level script refs to component node ([d0e6557](https://github.com/damusix/atomic-claude/commit/d0e6557057a24c3112c9ade4877d15b6a6c004ef))
* comment discipline across artifacts ([#116](https://github.com/damusix/atomic-claude/issues/116)) ([bc7055e](https://github.com/damusix/atomic-claude/commit/bc7055eba984765feecdc4085667cfd8b6e1afd1))
* commit docs/wiki/scan.md in refresh flows ([ba43d2c](https://github.com/damusix/atomic-claude/commit/ba43d2c5a5e354bd29f57359164cbf1e105c3970)), closes [#126](https://github.com/damusix/atomic-claude/issues/126)
* **install:** dev builds must not record an unparseable version ([2e55540](https://github.com/damusix/atomic-claude/commit/2e55540ddcd139520b397d38fb60033185ae06ab))
* mention wiki init in help text, fix stray steering ref ([86be053](https://github.com/damusix/atomic-claude/commit/86be05374c08eb9a95908325bd7b56e09730a127))
* move worktrees to .claude/worktrees/ ([2cc19d1](https://github.com/damusix/atomic-claude/commit/2cc19d14a5389676faf30b37ce0c091dce257789))
* pin challenge-swarm lens dispatches to sonnet ([69d7b0e](https://github.com/damusix/atomic-claude/commit/69d7b0e2fbb623ecd24becc27b5006c45d8fba42)), closes [#141](https://github.com/damusix/atomic-claude/issues/141)
* rename four artifacts to clearer names ([4498d54](https://github.com/damusix/atomic-claude/commit/4498d5481714f4a6ff68dace83c47ebc7a730fc5))
* reword sonnet-pin rationale to cost, not capability ([9771e71](https://github.com/damusix/atomic-claude/commit/9771e71f02e09eddf271009587b6ed15a829aa41))
* **serve:** close F-1..F-5 follow-ups from the react frontend loop ([1376f40](https://github.com/damusix/atomic-claude/commit/1376f40ffa7280c3e8034f1494b4037c42479180))
* **serve:** code modal — impact names, back stack, source-pane sync ([b79d683](https://github.com/damusix/atomic-claude/commit/b79d683f772c8c10bfd8fd4ff8a834d3d153ce12))
* **serve:** converged layout in seconds, edges visible ([d7bcfe0](https://github.com/damusix/atomic-claude/commit/d7bcfe0618b15457042a2dbe6f202e44b207880d))
* **serve:** faster settle and larger click targets ([d640102](https://github.com/damusix/atomic-claude/commit/d6401022d1420ee035e492a6edd2f13db9fbc91b))
* **serve:** first-run visual QA fixes against a live realm ([80c66c2](https://github.com/damusix/atomic-claude/commit/80c66c2e8945f53cc36a953d5a58ff4b3cd066f7))
* **serve:** flush styling to GPU, orphan halo, measured sizes ([9c83b34](https://github.com/damusix/atomic-claude/commit/9c83b34d3ffd9a73f301fb13b81dd5ca0aa35044))
* **serve:** green the frontend CI job — script-load hang, mock leak, realm.changed flake ([#166](https://github.com/damusix/atomic-claude/issues/166)) ([cddafeb](https://github.com/damusix/atomic-claude/commit/cddafebf2ee85b7ea9c07dde925374eeca4803c2))
* **serve:** nav labels single-line with horizontal pane scroll ([e0bd8a9](https://github.com/damusix/atomic-claude/commit/e0bd8a9ebfeab870e32abbbff24ec01682b10828))
* **serve:** Obsidian-like graph proportions ([f92af26](https://github.com/damusix/atomic-claude/commit/f92af265665db545098a1e03411a6621867c1efc))
* **serve:** render before styling so cosmos allocates hover FBO ([37283b6](https://github.com/damusix/atomic-claude/commit/37283b6319a0ca79cffd7dddf907e934bccd675d))
* **serve:** repair over-climbed relative links instead of breaking them ([753e096](https://github.com/damusix/atomic-claude/commit/753e0963675440697f3fb82a089c6efe69fcd2e1))
* **serve:** search palette results scroll ([23870cd](https://github.com/damusix/atomic-claude/commit/23870cd7e8771e4cb33a0aa12a70a47a818fa0d9))
* **serve:** shift-gated graph interactivity + pixel-accurate point antialiasing ([6e8965d](https://github.com/damusix/atomic-claude/commit/6e8965d2aa2c6afd529f2032169e91eae0f1be9f))
* **serve:** six live-QA fixes — nulls, nav polish, external cache, layout ([4c3a203](https://github.com/damusix/atomic-claude/commit/4c3a20310d6f18a12a4bfaf4c83f18e7f4b63e54))
* **serve:** zoom-scaled point sizes + React-safe graph DOM (Docs|Code switch crash) ([671bc1a](https://github.com/damusix/atomic-claude/commit/671bc1a694eba932857c59d809187fc5308bc297))
* **setup-wiki:** wire post-relocation signals ref ([8371f1c](https://github.com/damusix/atomic-claude/commit/8371f1c3e0a181d69784ca625434aee16dd811d2)), closes [#151](https://github.com/damusix/atomic-claude/issues/151)
* **signals:** doctor router parser robust to pipes in cells ([90d66b1](https://github.com/damusix/atomic-claude/commit/90d66b1731ad47d3601832f54555e0d60cee873d))
* **signals:** doctor router parser tolerates intro paragraph ([05e5528](https://github.com/damusix/atomic-claude/commit/05e5528ecc8fcc87bd7feeccc461c355cef9c102))
* **signals:** exclude docs/wiki/ from the scan tree ([f28fd11](https://github.com/damusix/atomic-claude/commit/f28fd11ec221f3d10ca70324a4111f2976584302))
* **wiki:** atomic-setup.md creates docs/wiki/CLAUDE.md, not signals-steering.md ([bf57f54](https://github.com/damusix/atomic-claude/commit/bf57f54521816d288218d16f31661402121721d7))
* **wiki:** drop concrete names from steering scaffold examples ([529ec24](https://github.com/damusix/atomic-claude/commit/529ec241dfb500fc62ff5e080d095e1a5d4c7e41))
* **wiki:** help probes must not create buckets ([#165](https://github.com/damusix/atomic-claude/issues/165)) ([1bc13b1](https://github.com/damusix/atomic-claude/commit/1bc13b197a9c93c2b68c83457e98ca3e985067d4))
* **wiki:** realm member detection recognizes docs/wiki/index.md; doc ripple ([9103d68](https://github.com/damusix/atomic-claude/commit/9103d687575b3d455b7018df01f801f1be18d2cf))
* **wiki:** resolve summary repo dir from scan block ([#163](https://github.com/damusix/atomic-claude/issues/163)) ([a32356e](https://github.com/damusix/atomic-claude/commit/a32356e4e05251ccd9cb5fd7e523b9f61313ec6c))
* **wiki:** scaffold examples must not parse as live steering ([2c08b99](https://github.com/damusix/atomic-claude/commit/2c08b99ffa4b9325de52850804f9295db425eb30))
* **wiki:** steering note must be a real HTML comment ([5e59277](https://github.com/damusix/atomic-claude/commit/5e592773e29740584d3822e59a61681b1d2f3e64))
* **yagni:** codebase reuse outranks builtins ([#145](https://github.com/damusix/atomic-claude/issues/145)) ([5c6033f](https://github.com/damusix/atomic-claude/commit/5c6033f75637f2b26bcf5fcce0b7127b4ae98351))

## [5.9.0](https://github.com/damusix/atomic-claude/compare/v5.8.0...v5.9.0) (2026-06-29)


### Features

* **signals:** refresh at implementation-phase finalize, scoped to SHA range ([63d460b](https://github.com/damusix/atomic-claude/commit/63d460b22029c8843d3cb5c4e2a11940c7194a02))
* **signals:** SHA-range inferrer scoping + docs-only commit gate ([12cdf24](https://github.com/damusix/atomic-claude/commit/12cdf24077325f149fb8b15f6e56227fb29a9527))


### Bug Fixes

* **code-intel:** name-resolve Relationships edges ([496d7fb](https://github.com/damusix/atomic-claude/commit/496d7fb9b93bb457eaff663e81dcb3c10cfa7ef4))

## [5.8.0](https://github.com/damusix/atomic-claude/compare/v5.7.0...v5.8.0) (2026-06-25)


### Features

* **code-intel:** close T-SQL lineage gaps ([#70](https://github.com/damusix/atomic-claude/issues/70)) ([d54034f](https://github.com/damusix/atomic-claude/commit/d54034f33da7a0fbc93de49fdd064e9ed4493f67))

## [5.7.0](https://github.com/damusix/atomic-claude/compare/v5.6.3...v5.7.0) (2026-06-24)


### Features

* **code-intel:** emit calls edge for T-SQL CROSS/OUTER APPLY ([329f572](https://github.com/damusix/atomic-claude/commit/329f572b0889b06dd5fd5fb3295e51089a541e1c))
* **code-intel:** Snowflake + dbt SQL lineage extraction ([#104](https://github.com/damusix/atomic-claude/issues/104)) ([fd42185](https://github.com/damusix/atomic-claude/commit/fd421859f325e081337eb34f7f595d80025d9d64))
* slim CLAUDE.md, auto-index, YAGNI partial ([1bbc361](https://github.com/damusix/atomic-claude/commit/1bbc361b96230b20961f66c147c3c87bb60acf27))


### Bug Fixes

* burn down code-quality follow-ups ([d792921](https://github.com/damusix/atomic-claude/commit/d792921c21b392024d4c26461722a200860088fa))
* **cmd:** emit render-templates/bundle-mirror success message on stdout ([b5f33de](https://github.com/damusix/atomic-claude/commit/b5f33de14e963e2336470fe4e40f27f5d5643f43))
* **code-intel:** file-absolute node IDs for Vue/Svelte SFC symbols ([a641a89](https://github.com/damusix/atomic-claude/commit/a641a89943d70fcc20d4c000a2aac6f91150a05c))
* **doctor:** slugify cwd per-char for memory path ([136c922](https://github.com/damusix/atomic-claude/commit/136c922eac4234b7df04b34e337aba2a7add5eef))
* **doctor:** slugify cwd per-char for memory path ([4439616](https://github.com/damusix/atomic-claude/commit/44396167951debe2dc0d8bec2558ac438545eba1))
* **doctor:** stream repair output; struct-based repair seam ([46905ef](https://github.com/damusix/atomic-claude/commit/46905eff21ff476fc8eb3bb139c6e6a27b0574e4))
* **signals:** stop mutating caller opts; read each file once ([456005f](https://github.com/damusix/atomic-claude/commit/456005fbc1e36a54f42ed876ec78d263590ecc62))


### Performance Improvements

* **bundlemirror:** read each artifact once instead of twice ([3893720](https://github.com/damusix/atomic-claude/commit/3893720d487388c979f8b96bcc49057cfa0049b1))
* **doctor:** resolve git toplevel once per run, not per check ([9108f4d](https://github.com/damusix/atomic-claude/commit/9108f4d058c9f864416e03d29cbb23a9ac48a18a))

## [5.6.3](https://github.com/damusix/atomic-claude/compare/v5.6.2...v5.6.3) (2026-06-23)


### Bug Fixes

* **cli:** surface --host and wiki verbs in --help ([63ae3fd](https://github.com/damusix/atomic-claude/commit/63ae3fd1da853bd08dbb2b7977d4b75129d0cd8f))

## [5.6.2](https://github.com/damusix/atomic-claude/compare/v5.6.1...v5.6.2) (2026-06-23)


### Bug Fixes

* fall back to cwd outside a git repo ([334e3c3](https://github.com/damusix/atomic-claude/commit/334e3c3c5f326bbbbab7eae5d916103c9ed28639))
* **refresh-wiki:** default root to cwd not wiki/ ([49aa9f3](https://github.com/damusix/atomic-claude/commit/49aa9f30564c906cdda2c5e4894b076370b37c77))

## [5.6.1](https://github.com/damusix/atomic-claude/compare/v5.6.0...v5.6.1) (2026-06-22)


### Bug Fixes

* **code-intel:** prune deleted files from the index on sync ([b5e7eec](https://github.com/damusix/atomic-claude/commit/b5e7eecd3bdeacf35f05079fb1e90615730c0f3c))
* **code-intel:** prune deleted files from the index on sync ([0532b58](https://github.com/damusix/atomic-claude/commit/0532b5822f85e3c30d1bec0197f3231cf6ccb06f))

## [5.6.0](https://github.com/damusix/atomic-claude/compare/v5.5.0...v5.6.0) (2026-06-22)


### Features

* **code-intel:** self-sync the MCP daemon every 10s ([5caedef](https://github.com/damusix/atomic-claude/commit/5caedef639e397014f3afce09d0416147090172a))


### Bug Fixes

* **code-intel:** allow sync/status in realm scope ([79aba39](https://github.com/damusix/atomic-claude/commit/79aba39d2e56bc8b3240153f0bb69a2f9aa0df98))
* **code-intel:** graceful MCP self-sync shutdown; document per-repo MCP ([9a89db5](https://github.com/damusix/atomic-claude/commit/9a89db5726ff5702784c8b4fef8c6792919a4468))
* **code-intel:** index past unreadable files; aggregate multi-def callers ([c27ce5f](https://github.com/damusix/atomic-claude/commit/c27ce5f751662ffe00980037df919c6e3fee1831))
* **code-intel:** make call-graph queries return correct results ([7eae7f9](https://github.com/damusix/atomic-claude/commit/7eae7f9b842df481aa777fd0c9394b022922915a))
* **code-intel:** per-repo MCP (cwd-independent) + 10s self-sync + lazy-pool perf ([7e1c59e](https://github.com/damusix/atomic-claude/commit/7e1c59e6078cc067bfde6c73718f0f16daaacced))
* **code-intel:** repair call-graph edge resolution ([46b16c4](https://github.com/damusix/atomic-claude/commit/46b16c4d0cd80d1504d1aa05cd3e6beaa97bfcab))
* **code-intel:** serve MCP by explicit path, not cwd ([144269c](https://github.com/damusix/atomic-claude/commit/144269cabba57891e38f7b2ec4bbf1273dad0f5c))
* **serve:** highlighting, scroll, nav, search ([67ff19a](https://github.com/damusix/atomic-claude/commit/67ff19a2dfc741b8e1b47b7e487920405ce8d319))


### Performance Improvements

* **code-intel:** lazy-boot extraction pool on read queries ([e989d93](https://github.com/damusix/atomic-claude/commit/e989d933bd0217598e25cd2f7ee54dfae1dfc5f1))

## [5.5.0](https://github.com/damusix/atomic-claude/compare/v5.4.1...v5.5.0) (2026-06-20)


### Features

* **serve:** network view page + graph caching + viewer polish ([e39c4b6](https://github.com/damusix/atomic-claude/commit/e39c4b699d90b80e0465e2c69747027a665a140c))

## [5.4.1](https://github.com/damusix/atomic-claude/compare/v5.4.0...v5.4.1) (2026-06-19)


### Bug Fixes

* **serve:** make graph modal closable and rail graph interactive ([683fb97](https://github.com/damusix/atomic-claude/commit/683fb97b70414fe010d4a4a9dd7c946febefd9d4))
* **serve:** upgrade htmx 2.0.10 → 4.0.0-beta4 + add Vary: HX-Request ([94a119d](https://github.com/damusix/atomic-claude/commit/94a119d994f779ceae22dc9853ad6fb9877f227a))

## [5.4.0](https://github.com/damusix/atomic-claude/compare/v5.3.0...v5.4.0) (2026-06-18)


### Features

* **codeintel:** Elixir tree-sitter language support ([#77](https://github.com/damusix/atomic-claude/issues/77)) ([3f659a2](https://github.com/damusix/atomic-claude/commit/3f659a29a75c87ba80d52e5b0a4069758dc37bb5))
* **codeintel:** Erlang tree-sitter language support ([#80](https://github.com/damusix/atomic-claude/issues/80)) ([50118f8](https://github.com/damusix/atomic-claude/commit/50118f8454cb37af7d94901092cee25e7c93b7ae))
* **codeintel:** wire Phoenix route resolver to Elixir ([#83](https://github.com/damusix/atomic-claude/issues/83)) ([ca3eac0](https://github.com/damusix/atomic-claude/commit/ca3eac09616296d1d478911d31b55c97492a75fc))
* **serve:** visual redesign — light/dark themes + graph interactions ([4d82d35](https://github.com/damusix/atomic-claude/commit/4d82d35cc65220788d0a12f62678db747174dfd1))

## [5.3.0](https://github.com/damusix/atomic-claude/compare/v5.2.0...v5.3.0) (2026-06-18)


### Features

* align wiki + serve to Open Knowledge Format (OKF) ([58032ad](https://github.com/damusix/atomic-claude/commit/58032add85a89334aeaf2933a76c4ece60ce4611))

## [5.2.0](https://github.com/damusix/atomic-claude/compare/v5.1.0...v5.2.0) (2026-06-18)


### Features

* add atomic-visual-options planning skill ([345d72b](https://github.com/damusix/atomic-claude/commit/345d72baa24661b36532e6fe71cd56f958e385d5))
* reuse-first reflex in plan, build, review ([536d8fa](https://github.com/damusix/atomic-claude/commit/536d8fa8068a748e8500606bc66c4d4b58d62361))
* **serve:** show page frontmatter as a right-rail Properties panel ([3aeab83](https://github.com/damusix/atomic-claude/commit/3aeab83c90a5048e234494c2a4202c36f8a2f9dc))


### Bug Fixes

* **serve:** render [[wikilinks]] as in-shell links ([0b52d95](https://github.com/damusix/atomic-claude/commit/0b52d95d557c87f5e41d87d85e3678a51f2f81c0))

## [5.1.0](https://github.com/damusix/atomic-claude/compare/v5.0.0...v5.1.0) (2026-06-16)


### Features

* **serve:** add read-only HTTP knowledge-graph browser ([a7c2ff4](https://github.com/damusix/atomic-claude/commit/a7c2ff4f14f6a5eb778ae1660ffdbceb22679de2))

## [5.0.0](https://github.com/damusix/atomic-claude/compare/v4.5.0...v5.0.0) (2026-06-13)


### ⚠ BREAKING CHANGES

* consolidate artifact surface 50→35

### Features

* **code-intel:** realm federation for atomic code ([8be144b](https://github.com/damusix/atomic-claude/commit/8be144bcbeb7adf096eba04e2a8d5effe9290073))


### Bug Fixes

* **atomic-plan:** spec body is forward-only, no design duplication ([7f87ca7](https://github.com/damusix/atomic-claude/commit/7f87ca73c27f9d44822a44a84c9f39802997869a))
* consolidate artifact surface 50→35 ([3252e57](https://github.com/damusix/atomic-claude/commit/3252e5772faffd034ad27050191e5153a09b6c1c))
* **refresh-wiki:** commit the wiki automatically, never ask ([2411372](https://github.com/damusix/atomic-claude/commit/24113722289a12e7504bcc96c703e16fda68c6f6))

## [4.5.0](https://github.com/damusix/atomic-claude/compare/v4.4.0...v4.5.0) (2026-06-12)


### Features

* **wiki:** atomic-wiki skill — conversational entry point for buckets and realms ([22f52c3](https://github.com/damusix/atomic-claude/commit/22f52c3efd0c3d5aa3fd320951ef8486fc8667d6))
* **wiki:** capture buckets — fingerprinted folders synthesized into wiki knowledge ([c640602](https://github.com/damusix/atomic-claude/commit/c640602499da014d6429ec3931c81489ebbf5c35))


### Bug Fixes

* **wiki:** discover summaries on disk so summarized status is reachable ([e3b0f31](https://github.com/damusix/atomic-claude/commit/e3b0f319940202d3dc9c0a5d6eb96e505b4ce4e4))

## [4.4.0](https://github.com/damusix/atomic-claude/compare/v4.3.0...v4.4.0) (2026-06-11)


### Features

* **commit:** cap commit/PR verbosity, drop PR test plan ([167d7f3](https://github.com/damusix/atomic-claude/commit/167d7f3c86f1632654af2ed9ad266d965bc88264))
* **install:** block-aware CLAUDE.md update and diff ([badfb90](https://github.com/damusix/atomic-claude/commit/badfb90baac0a0b3f40103d3b09bcb6275713d84))
* **update:** auto-refresh ~/.claude artifacts before doctor ([b98f8b7](https://github.com/damusix/atomic-claude/commit/b98f8b7dd7171432f18386162543e82bed0523fd))
* **update:** make artifact refresh default; drop managed-install gate ([d7bc667](https://github.com/damusix/atomic-claude/commit/d7bc667b94f008dba3d8d38d42403bc7a3905906))


### Bug Fixes

* **update:** strip leading v from user-facing update version strings ([64d4c0c](https://github.com/damusix/atomic-claude/commit/64d4c0c8427010d75e5dd17eceb03c948788aea8))

## [4.3.0](https://github.com/damusix/atomic-claude/compare/v4.2.0...v4.3.0) (2026-06-10)


### Features

* **validate:** lint CLI verb/flag citations in artifacts ([09e9c27](https://github.com/damusix/atomic-claude/commit/09e9c275e04813e2418b7a1132f6336c6b8f6220))
* **verify:** add atomic validate to ship gate ([5f2c930](https://github.com/damusix/atomic-claude/commit/5f2c930edc158393cc85b7edd0d6bfbfd63514c9))

## [4.2.0](https://github.com/damusix/atomic-claude/compare/v4.1.0...v4.2.0) (2026-06-10)


### Features

* **codeintel:** extract embedded SQL across 20 host languages ([#44](https://github.com/damusix/atomic-claude/issues/44)) ([92935b0](https://github.com/damusix/atomic-claude/commit/92935b036530e1f482d19e913941f2d1a6b8e4d7))

## [4.1.0](https://github.com/damusix/atomic-claude/compare/v4.0.0...v4.1.0) (2026-06-08)


### Features

* code-intelligence engine + workflow integration ([045e5ce](https://github.com/damusix/atomic-claude/commit/045e5ce997e092b8e08fc2ce8f927d406c2da239))


### Bug Fixes

* surface atomic code explore across the workflow; correct CLI-coordination drift ([0d24f22](https://github.com/damusix/atomic-claude/commit/0d24f22ba8dc9afdbf7331879947e87f0e55c1aa))

## [4.0.0](https://github.com/damusix/atomic-claude/compare/v3.3.0...v4.0.0) (2026-06-07)


### ⚠ BREAKING CHANGES

* the output.intensity config key is removed. An existing config.toml entry for it now parses as an unknown key (warned and ignored) rather than erroring; no crash, but the key no longer does anything.

### Features

* output-style clarity overhaul; remove output.intensity ([b8fb5ec](https://github.com/damusix/atomic-claude/commit/b8fb5ec0861fbb7c5274acebcc5057228eb74e2b))

## [3.3.0](https://github.com/damusix/atomic-claude/compare/v3.2.0...v3.3.0) (2026-06-07)


### Features

* navigable markdown links in signals and wiki artifacts ([34613f2](https://github.com/damusix/atomic-claude/commit/34613f296e043f5977792961b8e4e5db758d1f63))

## [3.2.0](https://github.com/damusix/atomic-claude/compare/v3.1.1...v3.2.0) (2026-06-06)


### Features

* **wiki:** cross-repository project wikis ([049818b](https://github.com/damusix/atomic-claude/commit/049818bd551ba0f2e29274771d728b1f6653783e))

## [3.1.1](https://github.com/damusix/atomic-claude/compare/v3.1.0...v3.1.1) (2026-06-06)


### Bug Fixes

* skip bundle/manifest checks outside the atomic-claude repo ([af9a323](https://github.com/damusix/atomic-claude/commit/af9a3238a4a92d96f86ec1c0077dc8d34c34d70a))
* skip bundle/manifest checks outside the atomic-claude repo ([3204206](https://github.com/damusix/atomic-claude/commit/3204206d5184b752a4c4a4efbc72d20eebaa0f96)), closes [#35](https://github.com/damusix/atomic-claude/issues/35)

## [3.1.0](https://github.com/damusix/atomic-claude/compare/v3.0.1...v3.1.0) (2026-06-06)


### Features

* **agents:** prefer ast-grep for code search ([ad65d24](https://github.com/damusix/atomic-claude/commit/ad65d24101c4310d9f8edaf79c911759271c8c47))


### Bug Fixes

* **cli:** content-based stale + unified exit codes ([ea22b8c](https://github.com/damusix/atomic-claude/commit/ea22b8ccfe5d4c1119f3a0733a961d159e85cf5f))

## [3.0.1](https://github.com/damusix/atomic-claude/compare/v3.0.0...v3.0.1) (2026-05-31)


### Bug Fixes

* **docs:** detect deleted docs in stale check ([76950a0](https://github.com/damusix/atomic-claude/commit/76950a04140eb24e4deb1ff9edb72b3d2099dd35))
* **doctor:** realize --verbose, add remediation lines, double-dash help ([19c2f8a](https://github.com/damusix/atomic-claude/commit/19c2f8a9f67a3242304cb1c07d35f7709edb19d1))
* **validate:** scope C5 @-ref check to CLAUDE.md only ([2f108ab](https://github.com/damusix/atomic-claude/commit/2f108ab041c27214cd65b1a4e2ddd717c0de820d))

## [3.0.0](https://github.com/damusix/atomic-claude/compare/v2.1.0...v3.0.0) (2026-05-30)


### ⚠ BREAKING CHANGES

* `atomic hooks install` no longer creates .claude/hooks/session-start-reminders.sh. Existing installs migrate to the inline command on the next install/uninstall.

### Features

* **autopilot:** hands-off end-to-end delivery command ([7c6f836](https://github.com/damusix/atomic-claude/commit/7c6f8368e06c9141d3bbac6f7e2793206ee65452))
* **followups:** typed follow-up ledger (finding|plan) ([0ef7e15](https://github.com/damusix/atomic-claude/commit/0ef7e1537541fc4d11464ab3fa756c1b4f7629f5))
* **subagent-loop:** stuck-fix escalation + suppression awareness ([839895b](https://github.com/damusix/atomic-claude/commit/839895bec98297a19e87ee3437d1cae4d8449cec))


### Bug Fixes

* inline session-start hook, fix doctor scope ([3a48ede](https://github.com/damusix/atomic-claude/commit/3a48ede901a54f293d1748b2bec77a5e4f5992ad))
* **planning:** specs keep the body current, name the phase-gates ([5427e28](https://github.com/damusix/atomic-claude/commit/5427e281db998fa4cdcda400eff8b69acb4c8a2f))

## [2.1.0](https://github.com/damusix/atomic-claude/compare/v2.0.0...v2.1.0) (2026-05-29)


### Features

* **profile:** add no-hooks refresh fallback to CLAUDE.md preamble ([3e7af16](https://github.com/damusix/atomic-claude/commit/3e7af16ccde4bb2c7ba2824971398793fa277ed1))
* **profile:** bound per-tool version detection with a ~3s timeout ([b3ce841](https://github.com/damusix/atomic-claude/commit/b3ce8417a47d1ae0780da51357a514413f58c715))
* **profile:** name version managers, real elixir/mix versions, omz scripts ([61f8736](https://github.com/damusix/atomic-claude/commit/61f87369a0eebdfe86395747669a61a91c0c6055))
* **profile:** populate the env fingerprint at install/update ([4370114](https://github.com/damusix/atomic-claude/commit/437011480af1eb1248082f02355248be3da3fed6))
* **profile:** refresh dev-tooling env block in profile.md ([2e359ca](https://github.com/damusix/atomic-claude/commit/2e359ca5511b2e0d4a7fa3ec724fe3d608311242))


### Bug Fixes

* trim CLAUDE.md catalog bloat + internal refs ([bac3b33](https://github.com/damusix/atomic-claude/commit/bac3b3302c68a43a0a788ad3b803e7b09beab991))

## [2.0.0](https://github.com/damusix/atomic-claude/compare/v1.9.1...v2.0.0) (2026-05-28)


### ⚠ BREAKING CHANGES

* consolidate signals skill into agent; remove /atomic-compress; collapse voices; rewrite axiom 2

### Features

* add /atomic-improve, /gather-evidence; overhaul /atomic-help ([b21803d](https://github.com/damusix/atomic-claude/commit/b21803dc14361dae29ed8297283f2eec638cfffa))
* **profile:** implement global user-profile feature ([7945184](https://github.com/damusix/atomic-claude/commit/79451848c8c89d3cd1d6e7befd1624f5a6c70ebb))


### Bug Fixes

* consolidate signals skill into agent; remove /atomic-compress; collapse voices; rewrite axiom 2 ([0f3ca7d](https://github.com/damusix/atomic-claude/commit/0f3ca7dc723d916ce35a2a2fa2f273e00b6fbca1))
* **subagent-implementation:** auto-invoke /worktree-start on Yes ([b55e1e8](https://github.com/damusix/atomic-claude/commit/b55e1e8c5d4062e218aa112eab108c564dbf8a29))

## [1.9.1](https://github.com/damusix/atomic-claude/compare/v1.9.0...v1.9.1) (2026-05-26)


### Bug Fixes

* **version:** clarify default sentinel values in package doc ([27b323d](https://github.com/damusix/atomic-claude/commit/27b323d82f24b513a448db3f3c352bffb5d50db1))

## [1.9.0](https://github.com/damusix/atomic-claude/compare/v1.8.0...v1.9.0) (2026-05-26)


### Features

* **signals:** steering file bootstrap and inferrer pass-through ([9c94772](https://github.com/damusix/atomic-claude/commit/9c94772f5e2ccf93eca0c73676ff279eed341b8b))
* XML structural tags, &lt;atomic&gt; ownership boundary, single @-ref ([091d4ef](https://github.com/damusix/atomic-claude/commit/091d4ef0002eebb7d443775acbd6b92539859ff6))

## [1.8.0](https://github.com/damusix/atomic-claude/compare/v1.7.0...v1.8.0) (2026-05-25)


### Features

* documentation-as-maintenance system ([f3d1230](https://github.com/damusix/atomic-claude/commit/f3d1230ee37dd915cfc64be9faf603d20db42895))
* VitePress docs site, documentation rewrite, prompting best practices ([f9ff26c](https://github.com/damusix/atomic-claude/commit/f9ff26ca4b07e749107c7317153e47bf80be0011))


### Bug Fixes

* **prose:** add "ship" to marketing jargon blocklist ([ef46546](https://github.com/damusix/atomic-claude/commit/ef46546d1e3c86ba712383426aa27a4bee5b562e))

## [1.7.0](https://github.com/damusix/atomic-claude/compare/v1.6.0...v1.7.0) (2026-05-25)


### Features

* **signals:** steering file, dual-mode .signalsignore, docs ([c02187a](https://github.com/damusix/atomic-claude/commit/c02187a0453202b43cc7e391d42152964085c16b))

## [1.6.0](https://github.com/damusix/atomic-claude/compare/v1.5.1...v1.6.0) (2026-05-24)


### Features

* **install:** pre-install snapshot + `atomic claude uninstall` ([2c2c166](https://github.com/damusix/atomic-claude/commit/2c2c16621cfed852d4590b616a168aea2fbc3b9d))

## [1.5.1](https://github.com/damusix/atomic-claude/compare/v1.5.0...v1.5.1) (2026-05-23)


### Bug Fixes

* **signals:** replace stale inferred-signals.md refs with signals.md ([27eca57](https://github.com/damusix/atomic-claude/commit/27eca57520e2c0df68dc7692772518978e5c75f2))

## [1.5.0](https://github.com/damusix/atomic-claude/compare/v1.4.1...v1.5.0) (2026-05-23)


### Features

* **signals:** vertical-slice domain partitioning ([3a9c645](https://github.com/damusix/atomic-claude/commit/3a9c6454035d88293a652b55e744f41cbe1c0777))

## [1.4.1](https://github.com/damusix/atomic-claude/compare/v1.4.0...v1.4.1) (2026-05-23)


### Bug Fixes

* **docs,bundle:** sync docs with 1.2-1.4 reality + ship _templates ([b2f6514](https://github.com/damusix/atomic-claude/commit/b2f65144d2fb5e00a0c4a76790ec59fabfd248c9))

## [1.4.0](https://github.com/damusix/atomic-claude/compare/v1.3.0...v1.4.0) (2026-05-23)


### Features

* **pressure-test:** verify codebase claims before asserting ([ac096c8](https://github.com/damusix/atomic-claude/commit/ac096c810be2c0f76de9d0ee4da7e1ef4acaa1ff))
* **render:** add render-templates tool + bootstrap ([8347bbe](https://github.com/damusix/atomic-claude/commit/8347bbe1978d173b72badfdd62d99630134e7a51))
* **setup:** survey-driven CLAUDE.md scaffold ([cda3053](https://github.com/damusix/atomic-claude/commit/cda3053b0bea66b2d80f8f79e25a5f11d952b22a))
* **signals:** expand language detection to 26 languages ([6e5a0b7](https://github.com/damusix/atomic-claude/commit/6e5a0b7eaabf51a37b663ded25792396d012f135))
* **signals:** router-shaped signals.md + content-SHA change detection ([f15c325](https://github.com/damusix/atomic-claude/commit/f15c3256377f856a5814d6ff0ff01cc1489c2dd5))

## [1.3.0](https://github.com/damusix/atomic-claude/compare/v1.2.1...v1.3.0) (2026-05-23)


### Features

* **atomic-plan:** redesign for triviality tiers + spec loop ([cd43182](https://github.com/damusix/atomic-claude/commit/cd43182e853971864e522a899af0396d60e2b145))
* **config:** atomic config CLI + ~/.claude/.atomic/ state directory ([5c9d61c](https://github.com/damusix/atomic-claude/commit/5c9d61cc1ab3e82d260352261767002fdb8d4d7a))
* **documentation:** split skill from command, wire ship verbs ([4d7a7bf](https://github.com/damusix/atomic-claude/commit/4d7a7bf45e46699efb77553b32400b9aa0c4ddcb))
* **followups:** per-entry folder + INDEX + CLI ([1ff0a3b](https://github.com/damusix/atomic-claude/commit/1ff0a3bb7037c6b9a31fa03918221392d73c8e8a))
* **prompt:** add internal/prompt + axiom softenings + contrib skill ([2a06664](https://github.com/damusix/atomic-claude/commit/2a06664c70dc852086fdd9a42640339d148dc7a6))
* **update:** auto-run doctor after self-update ([bf54309](https://github.com/damusix/atomic-claude/commit/bf543099ed86fce523740c483e10f786227242c0))
* **worktree-start:** carry forward in-context specs ([d61ff4a](https://github.com/damusix/atomic-claude/commit/d61ff4a27d1d50b09776c456f8f86ecf1747da75))

## [1.2.1](https://github.com/damusix/atomic-claude/compare/v1.2.0...v1.2.1) (2026-05-18)


### Bug Fixes

* **commands:** add /atomic-help routing assistant ([633c7c7](https://github.com/damusix/atomic-claude/commit/633c7c7483671f3968be1717121a012e647aca8b))

## [1.2.0](https://github.com/damusix/atomic-claude/compare/v1.1.0...v1.2.0) (2026-05-18)


### Features

* **agents:** add atomic-strategist (opus) ([#3](https://github.com/damusix/atomic-claude/issues/3)) ([32db48c](https://github.com/damusix/atomic-claude/commit/32db48cb5dfb172b51bdf035bed276b50fb45f42))
* **commands:** /subagent-diagnose orchestrator (ci + bug modes) ([f1c4f3a](https://github.com/damusix/atomic-claude/commit/f1c4f3a2d1034e5525552f8cdab97630536119da))
* **commands:** add /pressure-test challenger ([#9](https://github.com/damusix/atomic-claude/issues/9)) ([3942a65](https://github.com/damusix/atomic-claude/commit/3942a65006b7c22af6d1de85da824da76f77e9e8))
* **doctor:** atomic doctor health-check subcommand ([#7](https://github.com/damusix/atomic-claude/issues/7)) ([26e3ab1](https://github.com/damusix/atomic-claude/commit/26e3ab1347fd88dd6d3fcde329fe931c86b2dd17))
* **reminder:** hybrid cron/Routines transport with past-due hook surfacing ([#4](https://github.com/damusix/atomic-claude/issues/4)) ([1616ad5](https://github.com/damusix/atomic-claude/commit/1616ad5428758793d3051e143c11279f49579bc8))
* **validate:** add atomic validate artifact linter (v1) ([82cd9cc](https://github.com/damusix/atomic-claude/commit/82cd9cc22fac5cd79b729459356771810c6a3c0d))

## [1.1.0](https://github.com/damusix/atomic-claude/compare/v1.0.0...v1.1.0) (2026-05-17)


### Features

* **commands:** add /commit-and-push and /push-only ([f971266](https://github.com/damusix/atomic-claude/commit/f971266893706aeaa71ed56f1927d6c371b01622))
* **commands:** add /refresh-signals + sync stale bundle ([8e4d40e](https://github.com/damusix/atomic-claude/commit/8e4d40e48f26d1c9a459e52e2123029986621750))
* **commands:** add /watch-ci for non-blocking CI observation ([42dbb48](https://github.com/damusix/atomic-claude/commit/42dbb485fe7ec22edea4b7d93a0713bc9ccee92e))
* **docker:** add dual-mode eval environment ([2a0dd89](https://github.com/damusix/atomic-claude/commit/2a0dd890d2a19e79e74690989ad2801b133271b1))
* **install-workflow:** /atomic-claude-merge command and atomic-claude-merger agent ([e6cf258](https://github.com/damusix/atomic-claude/commit/e6cf25856a4d62df01f2865d8959c96e0eda5013))
* **session-report:** add /session-report verb ([fc3e7fb](https://github.com/damusix/atomic-claude/commit/fc3e7fb7ba3697f5db6e0895f05711951cd02d4e))
* **signals,bundle:** thorough full-mode inference + permissive bundling ([49ca01f](https://github.com/damusix/atomic-claude/commit/49ca01f11b0e90327567bcecc0ac6b9add682719))


### Bug Fixes

* **commit-only:** drop source-extension allowlist from signals gate ([17c699c](https://github.com/damusix/atomic-claude/commit/17c699c41b13dd658635bc9716701b68b93b12a5))

## 1.0.0 (2026-05-17)


### Features

* **atomic:** CP-1 module skeleton ([e029254](https://github.com/damusix/atomic-claude/commit/e02925439ff8ff5ef2e478ebcb8f3d354a0f83cc))
* **atomic:** CP-2 signals subcommand ([0cb1362](https://github.com/damusix/atomic-claude/commit/0cb1362ab468a5facd7d5c6ff2df7731567c069c))
* **atomic:** CP-3 reminder subcommand ([7964274](https://github.com/damusix/atomic-claude/commit/7964274613a87da1af6bb78f2d7e8694fba78fb6))
* **atomic:** CP-4 hooks subcommand ([6117f9a](https://github.com/damusix/atomic-claude/commit/6117f9a035613c73893cac544497ddf38614ed05))
* **atomic:** CP-5 claude bundle subcommand ([93c7531](https://github.com/damusix/atomic-claude/commit/93c753186a5b7f07806f04acbede00feb579c9d9))
* **atomic:** CP-6 self-update + background check ([57f9d26](https://github.com/damusix/atomic-claude/commit/57f9d264e04321b25e06e2427ddc730e0d274a81))
* CP-7 release pipeline + installer ([fb4b20d](https://github.com/damusix/atomic-claude/commit/fb4b20deaf10092a1a13b81ea0b87eafd3b32d67))
* **signals:** annotate tree directories with child counts ([6c6941f](https://github.com/damusix/atomic-claude/commit/6c6941ff84018602dd4180fe8922bec15e6dfb52))


### Bug Fixes

* **bundlemirror:** source rules from repo root, not .claude/ ([e7eebeb](https://github.com/damusix/atomic-claude/commit/e7eebeb64bb1b8773e0fa1964894a96058fa2ea3))
* drain FOLLOWUPS — polish across all packages ([72cbcde](https://github.com/damusix/atomic-claude/commit/72cbcde2f01b959ddc854bf89de446b1136d90b6))
* iter-11 review fixups ([f5080d2](https://github.com/damusix/atomic-claude/commit/f5080d226604b0db845a66d0b002d245b637a317))
* **signals:** plural agreement + render dir entries at depth cap ([ee54fc0](https://github.com/damusix/atomic-claude/commit/ee54fc0883e586a380568fe3a7fe7bb00eee2ab7))
* **signals:** real tree shape, recursive manifests, ordered frontmatter ([eb2f979](https://github.com/damusix/atomic-claude/commit/eb2f979843622e039eab385298fcbea1b319cbb2))
