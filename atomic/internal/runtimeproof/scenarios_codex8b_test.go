// Codex CLI 0.147.0 proved only registration and list visibility; every runtime
// row stays uncovered and skips loudly. See docs/research/harness-capability-matrix.md.
package runtimeproof

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/damusix/atomic-claude/atomic/internal/artifacts"
	"github.com/damusix/atomic-claude/atomic/internal/config"
	"github.com/damusix/atomic-claude/atomic/internal/doctor"
	"github.com/damusix/atomic-claude/atomic/internal/embeddedcorpus"
	"github.com/damusix/atomic-claude/atomic/internal/harness"
	"github.com/damusix/atomic-claude/atomic/internal/harness/claude"
	"github.com/damusix/atomic-claude/atomic/internal/harness/codex"
	"github.com/damusix/atomic-claude/atomic/internal/install"
	"github.com/damusix/atomic-claude/atomic/internal/installstate"
	"github.com/damusix/atomic-claude/atomic/internal/managedfile"
	"github.com/damusix/atomic-claude/atomic/internal/rules"
	"github.com/damusix/atomic-claude/atomic/internal/wiki"
)

// codexShippedPlugin builds the production plugin from the embedded corpus, so
// every assertion observes the generation the selected binary would publish.
func codexShippedPlugin(t *testing.T) codex.Plugin {
	t.Helper()
	cat, err := embeddedcorpus.Load()
	if err != nil {
		t.Fatalf("load corpus: %v", err)
	}
	plugin, err := codex.BuildPlugin(cat, harness.CodexCapabilities())
	if err != nil {
		t.Fatalf("build plugin: %v", err)
	}
	return plugin
}

// codexPluginFile returns one plugin file by its plugin-relative path.
func codexPluginFile(p codex.Plugin, path string) (codex.PluginFile, bool) {
	for _, f := range p.Files {
		if f.Path == path {
			return f, true
		}
	}
	return codex.PluginFile{}, false
}

// codexWithheldRoles is every rule-delivery role unproven for Codex 0.147.0. The
// plugin names them all, so a missing hook reads as a reported gap.
var codexWithheldRoles = []harness.Role{
	harness.RoleStaticScope,
	harness.RoleSessionBaseline,
	harness.RolePreOperationTargets,
	harness.RoleContextReturn,
	harness.RoleDeterministicDeny,
}

// codexMatcherCorpus scopes two rules to docs/spec/**, so a matcher that stops at
// the first match or ignores canonical order fails the overlap assertion.
func codexMatcherCorpus(t *testing.T) *artifacts.Catalog {
	t.Helper()
	rule := func(source, body string, include ...string) artifacts.Artifact {
		var b strings.Builder
		b.WriteString("---\npaths:\n")
		for _, glob := range include {
			b.WriteString("  - \"" + glob + "\"\n")
		}
		b.WriteString("---\n\n" + body)
		return artifacts.Artifact{
			ID:     "rule:" + source,
			Kind:   artifacts.KindRule,
			Source: source,
			Body:   []byte(b.String()),
		}
	}
	cat, err := artifacts.NewCatalog([]artifacts.Artifact{
		{ID: "steering:AGENTS.md", Kind: artifacts.KindSteering, Source: "AGENTS.md", Body: []byte("# Atomic\n\n<atomic>\n\n## Principles\n\n- Surgical changes.\n\n</atomic>\n")},
		{ID: "output-style:output-styles/atomic.md", Kind: artifacts.KindOutputStyle, Source: "output-styles/atomic.md", Body: []byte("---\nname: atomic\n---\n\nTerse.\n")},
		rule("rules/ts/style.md", "# TypeScript\n", "**/*.ts"),
		rule("rules/docs/spec.md", "# Specs\n", "docs/spec/**/*.md"),
		rule("rules/markdown/style.md", "# Markdown\n", "**/*.md"),
	})
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	return cat
}

// codexMatcherDriver imports the generated matcher and writes one result
// document, so the module under proof is imported rather than reimplemented.
const codexMatcherDriver = `import { readFileSync, writeFileSync } from "node:fs";
import matcher from "./matcher.mjs";

const spec = JSON.parse(readFileSync(process.argv[2], "utf8"));
const paths = {};
for (const [name, candidate] of Object.entries(spec.paths)) {
	paths[name] = matcher.matchPath(candidate, spec.base);
}
const rebased = {};
for (const [name, candidate] of Object.entries(spec.rebase)) {
	rebased[name] = matcher.rebase(candidate, spec.base);
}
const operations = spec.operations.map((operation) => matcher.matchOperation(operation));
writeFileSync(process.argv[3], JSON.stringify({ paths, rebased, operations }, null, 2));
`

// codexMatcherSpec is the synthetic operation sequence one Bun run consumes.
// Base is the observed workspace root every candidate is rebased onto.
type codexMatcherSpec struct {
	Base       string            `json:"base"`
	Paths      map[string]string `json:"paths"`
	Rebase     map[string]string `json:"rebase"`
	Operations []map[string]any  `json:"operations"`
}

// codexMatcherResult is one driver run, decoded from the output document.
type codexMatcherResult struct {
	Paths      map[string][]string `json:"paths"`
	Rebased    map[string]any      `json:"rebased"`
	Operations []map[string]any    `json:"operations"`
}

// runCodexMatcher drives the generated matcher under Bun once and returns the
// decoded result plus the raw document, so a second run is byte-comparable.
func runCodexMatcher(t *testing.T, p codex.Plugin, spec codexMatcherSpec) (codexMatcherResult, string) {
	t.Helper()
	bun, err := exec.LookPath("bun")
	if err != nil {
		t.Skipf("bun is unavailable: %v", err)
	}
	matcher, ok := codexPluginFile(p, codex.MatcherPath)
	if !ok {
		t.Fatalf("plugin carries no matcher module")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "matcher.mjs"), matcher.Bytes, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "driver.ts"), []byte(codexMatcherDriver), 0o644); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "spec.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out.json")
	cmd := exec.Command(bun, "run", "driver.ts", "spec.json", out)
	cmd.Dir = dir
	if combined, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("bun matcher driver failed: %v\n%s", err, combined)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var got codexMatcherResult
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode matcher output: %v", err)
	}
	return got, string(raw)
}

// Registration is the only observed Codex row, so a global install must claim no
// runtime surface and report every unsupported one with its evidence.
func TestCodexGlobalInstall(t *testing.T) {
	home := isolatedHome(t)
	codexRoot := codexHomeRoot(t, home)
	steps := scenarioSteps(home)

	ev := ScenarioEvidence{
		Scenario:  "cp8b/codex/global-install",
		Group:     "codex",
		Engine:    "install + harness/codex",
		Criterion: "global install publishes the plugin package, registers no hook, names every withheld role, and claims no runtime surface",
		Command:   "install.Steps.Converge (codex, enroll)",
		Paths:     []string{home, codexRoot},
	}

	reports, err := steps.Converge(install.ConvergeRequest{Selection: install.Selection{Kind: harness.KindCodex}, Enroll: true})
	if err != nil {
		t.Fatalf("install codex: %v", err)
	}
	if len(reports) != 1 || reports[0].Status != harness.StatusConverged || len(reports[0].Blockers) > 0 {
		t.Fatalf("reports = %+v, want one converged Codex target", reports)
	}
	if !enrolledTarget(t, home, harness.KindCodex, codexRoot) {
		t.Fatalf("the Codex target was not enrolled")
	}
	packageRoot := codex.PackageResource(home)
	for _, path := range []string{codex.MarketplaceManifestPath, codex.PluginManifestPath, codex.MatcherPath, codex.RuleIndexPath} {
		if !fileExists(filepath.Join(packageRoot, filepath.FromSlash(path))) {
			t.Errorf("the published package is missing %s", path)
		}
	}
	if fileExists(codex.CachePath(codexRoot)) {
		t.Errorf("enrollment wrote the native cache tree; registration is a separate observed surface")
	}

	plugin := codexShippedPlugin(t)
	// No hook is registered: the plugin manifest carries no hooks key and no
	// hook configuration file is emitted.
	if plugin.Hooks.ConfigFile != "" {
		t.Errorf("plugin publishes a hook config file %q although no hook role is proven", plugin.Hooks.ConfigFile)
	}
	if len(plugin.Hooks.Registered) != 0 {
		t.Errorf("plugin registered events %+v although no hook role is proven", plugin.Hooks.Registered)
	}
	withheld := map[harness.Role]bool{}
	for _, c := range plugin.Hooks.Withheld {
		withheld[c.Role] = true
	}
	for _, role := range codexWithheldRoles {
		if !withheld[role] {
			t.Errorf("withheld hook roles omit %s", role)
		}
	}
	manifest, ok := codexPluginFile(plugin, codex.PluginManifestPath)
	if !ok {
		t.Fatalf("plugin carries no manifest")
	}
	if strings.Contains(string(manifest.Bytes), `"hooks"`) {
		t.Errorf("the plugin manifest wires a hooks key although no hook role is proven")
	}

	adapter := codexAdapter()
	for _, row := range adapter.RuntimeState(codexRoot) {
		if row.Evidence == "" {
			t.Errorf("runtime surface %q carries no evidence", row.Surface)
		}
		want := harness.StatusUnsupported
		if row.Surface == "session-context delivery" {
			want = harness.StatusPartial
		}
		if row.Status != want {
			t.Errorf("runtime surface %q reports %s, want %s", row.Surface, row.Status, want)
		}
	}
	_, lookErr := exec.LookPath("codex")
	if row := adapter.RegistrationStateRow(codexRoot); (row.Status == harness.StatusSupported) != (lookErr == nil) {
		t.Errorf("registration row = %s (%s); install registers exactly when codex is on PATH", row.Status, row.Evidence)
	}
	// Trust and disablement specifically: reported unproven, never fabricated.
	surfaces, statuses := codexRuntimeSurfaces(t, codexRoot)
	for _, want := range []string{"plugin-hook trust", "deliberate hook disablement"} {
		surface, ok := surfaceMatching(surfaces, want)
		if !ok {
			t.Errorf("no runtime surface names %q", want)
			continue
		}
		if statuses[surface] != harness.StatusUnsupported || surfaces[surface] == "" {
			t.Errorf("surface %q = %s (%q), want unsupported with evidence", surface, statuses[surface], surfaces[surface])
		}
	}

	ev.Outcome = "codex target converged; plugin package published; no hook registered; withheld roles named; every runtime surface unsupported with evidence"
	recordScenario(t, ev)
}

// Codex has no path-scoped surface, so a wiki refresh must reconverge only an
// enrolled target and never put a pointer card in the global AGENTS.md block.
func TestCodexWikiAutoConvergence(t *testing.T) {
	home := isolatedHome(t)
	codexRoot := codexHomeRoot(t, home)
	stateRoot := filepath.Join(home, ".claude")
	steps := scenarioSteps(home)

	ev := ScenarioEvidence{
		Scenario:  "cp8b/codex/wiki-auto-convergence",
		Group:     "codex",
		Engine:    "wiki + install + harness/codex",
		Criterion: "wiki refresh writes canonical pointer cards and auto-converges only the enrolled Codex target, whose steering block carries no card",
		Command:   "wiki.Refresh → install.Steps.RulesSync",
		Paths:     []string{home, codexRoot, stateRoot},
	}

	if _, err := steps.Converge(install.ConvergeRequest{Selection: install.Selection{Kind: harness.KindCodex}, Enroll: true}); err != nil {
		t.Fatalf("enroll codex: %v", err)
	}

	records, err := wiki.Refresh(stateRoot, "cp8b-key", wiki.RefreshRepo, []wiki.PointerCard{{
		Domain:  "typescript",
		Include: []string{"**/*.ts"},
		Body:    "Domain: typescript.\n\nMap:\n  - src/\n",
	}})
	if err != nil {
		t.Fatalf("wiki refresh: %v", err)
	}
	if len(records) != 1 || records[0].ID != "wiki:cp8b-key:typescript" {
		t.Fatalf("wiki records = %+v, want one producer-qualified card", records)
	}
	cardPath := filepath.Join(stateRoot, "rules", "wiki", "typescript.md")
	if !fileExists(cardPath) {
		t.Errorf("the canonical pointer card was not written at %s", cardPath)
	}

	reports, err := steps.RulesSync()
	if err != nil {
		t.Fatalf("rules sync: %v", err)
	}
	if len(reports) != 1 || reports[0].Target.Kind != harness.KindCodex || len(reports[0].Blockers) > 0 {
		t.Fatalf("rules sync reports = %+v, want the one enrolled Codex target reconverged", reports)
	}

	claims, err := codexAdapter().Claims(home, codexRoot)
	if err != nil {
		t.Fatalf("claims: %v", err)
	}
	agents := 0
	if entries, err := os.ReadDir(filepath.Join(codexRoot, "agents")); err == nil {
		agents = len(entries)
	}
	if len(claims) != 2+agents || claims[0].ID != codex.PackageResource(home) || claims[1].Path != codex.SteeringPath(codexRoot) {
		t.Fatalf("claims = %+v, want the package, the steering block, and one claim per agent file (%d)", claims, agents)
	}
	for _, c := range claims[2:] {
		if filepath.Dir(c.Path) != filepath.Join(codexRoot, "agents") {
			t.Errorf("claim %s is neither the package, the steering block, nor an agent file", c.Path)
		}
	}
	steering, err := os.ReadFile(codex.SteeringPath(codexRoot))
	if err != nil {
		t.Fatalf("steering: %v", err)
	}
	if strings.Contains(string(steering), "Domain: typescript.\n\nMap:\n  - src/\n") || strings.Contains(string(steering), cardPath) {
		t.Errorf("the pointer card reached the global steering block")
	}

	ev.Outcome = "pointer card written at the canonical path; enrolled Codex target reconverged; steering block claimed and free of the card"
	recordScenario(t, ev)
}

// The Codex plugin targets the enrolled home, so two repositories and a worktree
// must share one generation and no cwd may become a write target.
func TestCodexTwoReposCwdIndependent(t *testing.T) {
	root := isolatedHome(t)
	home := filepath.Join(root, "home")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	codexRoot := codexHomeRoot(t, root)
	main, worktree := codexWorktree(t, root)
	second := filepath.Join(root, "second-repo")
	if err := os.MkdirAll(second, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTree(t, second, map[string]string{"README.md": "second checkout\n"})
	guidanceGit(t, second, "init", "-q", "-b", "main")

	ev := ScenarioEvidence{
		Scenario:  "cp8b/codex/two-repos-cwd-independent",
		Group:     "codex",
		Engine:    "harness/codex",
		Criterion: "two repositories and a linked worktree produce one generation at the home-anchored package path; no cwd gains a plugin artifact",
		Command:   "codex.Enroll with cwd = repo | worktree | repo",
		Paths:     []string{home, codexRoot, main, worktree, second},
	}

	a := codexAdapter()
	var generations []string
	for _, cwd := range []struct{ dir, id string }{
		{main, "cp8b-two-main"},
		{worktree, "cp8b-two-worktree"},
		{second, "cp8b-two-second"},
	} {
		before := codexDirEntries(t, cwd.dir)
		t.Chdir(cwd.dir)
		result, err := a.Enroll(codex.EnrollRequest{Home: home, Root: codexRoot, OperationID: cwd.id})
		if err != nil {
			t.Fatalf("enroll from %s: %v", cwd.dir, err)
		}
		if result.PackageRoot != codex.PackageResource(home) {
			t.Errorf("enroll from %s published to %s, want %s", cwd.dir, result.PackageRoot, codex.PackageResource(home))
		}
		if result.Target.Instance != codexRoot {
			t.Errorf("enroll from %s targeted %s, want the enrolled CODEX_HOME %s", cwd.dir, result.Target.Instance, codexRoot)
		}
		generations = append(generations, result.Generation)
		if got := codexDirEntries(t, cwd.dir); strings.Join(got, ",") != strings.Join(before, ",") {
			t.Errorf("enrolling from %s changed the working directory: %v → %v", cwd.dir, before, got)
		}
	}
	for i := 1; i < len(generations); i++ {
		if generations[i] != generations[0] {
			t.Errorf("generation depends on cwd: %v", generations)
		}
	}

	ev.Outcome = "three cwds produced one generation at the CODEX_HOME-anchored package path; no cwd was written"
	recordScenario(t, ev)
}

// The generated matcher module is what ships, so its exact-path, overlap, and
// uncovered-operation behavior is proven on the module itself.
func TestCodexMatcherOffline(t *testing.T) {
	plugin, err := codex.BuildPlugin(codexMatcherCorpus(t), harness.CodexCapabilities())
	if err != nil {
		t.Fatalf("build plugin: %v", err)
	}
	ev := ScenarioEvidence{
		Scenario:  "cp8b/codex/matcher-offline",
		Group:     "codex",
		Engine:    "harness/codex + bun",
		Criterion: "match/nonmatch/overlap resolve exact paths in canonical order and uncovered operations receive no matched body",
		Command:   "bun run driver over the generated matcher.mjs",
	}
	if _, err := exec.LookPath("bun"); err != nil {
		recordScenarioSkip(t, ev, "bun is unavailable: the generated matcher cannot be driven")
		return
	}

	index, ok := codexPluginFile(plugin, codex.RuleIndexPath)
	if !ok {
		t.Fatalf("plugin carries no rule index")
	}
	var idx struct {
		Bound int               `json:"bound"`
		Rules []json.RawMessage `json:"rules"`
	}
	if err := json.Unmarshal(index.Bytes, &idx); err != nil {
		t.Fatalf("decode index: %v", err)
	}
	if idx.Bound != codex.InstructionByteBound || len(idx.Rules) != 3 {
		t.Fatalf("index bound/rules = %d/%d, want %d/3", idx.Bound, len(idx.Rules), codex.InstructionByteBound)
	}
	matcher, _ := codexPluginFile(plugin, codex.MatcherPath)
	for _, body := range []string{"# TypeScript", "# Specs", "# Markdown"} {
		if strings.Contains(string(matcher.Bytes), body) {
			t.Errorf("the matcher module carries rule body %q, so a matched body could be returned", body)
		}
	}

	spec := codexMatcherSpec{
		Base: "/repo",
		Paths: map[string]string{
			"match":       "src/a.ts",
			"overlap":     "docs/spec/x.md",
			"nonmatch":    "src/a.txt",
			"absolute":    "/etc/passwd",
			"escape":      "../escape.md",
			"absolute_in": "/repo/docs/spec/x.md",
		},
		Rebase: map[string]string{
			"absolute":    "/etc/passwd",
			"escape":      "../escape.md",
			"absolute_in": "/repo/docs/spec/x.md",
		},
		Operations: []map[string]any{
			{"tool": "bash", "input": map[string]any{"command": "cat docs/spec/x.md"}},
			{"tool": "apply_patch", "input": map[string]any{"path": "docs/spec/x.md"}},
			{"tool": "read", "input": map[string]any{"path": "docs/spec/x.md"}},
		},
	}
	got, first := runCodexMatcher(t, plugin, spec)
	if ids := got.Paths["match"]; len(ids) != 1 || ids[0] != "shipped:rules/ts/style.md" {
		t.Errorf("matchPath(src/a.ts) = %v, want the TypeScript rule", ids)
	}
	if ids := got.Paths["overlap"]; strings.Join(ids, ",") != "shipped:rules/docs/spec.md,shipped:rules/markdown/style.md" {
		t.Errorf("matchPath(docs/spec/x.md) = %v, want both overlapping identities in canonical order", ids)
	}
	if ids := got.Paths["nonmatch"]; len(ids) != 0 {
		t.Errorf("matchPath(src/a.txt) = %v, want no match", ids)
	}
	if ids := got.Paths["absolute"]; len(ids) != 0 {
		t.Errorf("matchPath accepted an absolute path: %v", ids)
	}
	if ids := got.Paths["escape"]; len(ids) != 0 {
		t.Errorf("matchPath accepted a parent-escaping path: %v", ids)
	}
	// An absolute path inside the observed base rebases onto the same
	// base-relative candidate; one outside it is refused.
	if ids := got.Paths["absolute_in"]; strings.Join(ids, ",") != "shipped:rules/docs/spec.md,shipped:rules/markdown/style.md" {
		t.Errorf("matchPath(/repo/docs/spec/x.md) = %v, want the rebased path's matches", ids)
	}
	if got.Rebased["absolute"] != nil || got.Rebased["escape"] != nil {
		t.Errorf("rebase accepted a non-exact relative candidate: %v", got.Rebased)
	}
	if got.Rebased["absolute_in"] != "docs/spec/x.md" {
		t.Errorf("rebase(/repo/docs/spec/x.md) = %v, want docs/spec/x.md", got.Rebased["absolute_in"])
	}
	for i, op := range got.Operations {
		if covered, _ := op["covered"].(bool); covered {
			t.Errorf("operation %d (%v) was covered although no structured input is proven", i, spec.Operations[i])
		}
		if matched, _ := op["matched"].([]any); len(matched) != 0 {
			t.Errorf("operation %d received a matched body: %v", i, matched)
		}
		if reason, _ := op["reason"].(string); reason == "" {
			t.Errorf("operation %d reports no uncovered reason", i)
		}
	}

	_, second := runCodexMatcher(t, plugin, spec)
	if first != second {
		t.Errorf("two matcher runs disagree")
	}

	ev.Outcome = "exact match and overlap resolved in canonical order; nonmatch empty; absolute/escape refused; every operation uncovered with no matched body"
	recordScenario(t, ev)
}

// An operation without a mediated exact path must stay uncovered end to end,
// even when its payload looks like a path.
func TestCodexNoFalseDelivery(t *testing.T) {
	plugin := codexShippedPlugin(t)
	ev := ScenarioEvidence{
		Scenario:  "cp8b/codex/no-false-delivery",
		Group:     "codex",
		Engine:    "harness/codex + bun",
		Criterion: "no proven tool input exists, so every operation is uncovered and receives no matched rule body",
		Command:   "codex.BuildPlugin(shipped corpus) → bun matcher driver",
	}
	if _, err := exec.LookPath("bun"); err != nil {
		recordScenarioSkip(t, ev, "bun is unavailable: the generated matcher cannot be driven")
		return
	}

	if len(plugin.Tools) != 0 {
		t.Fatalf("plugin proves tool inputs %+v although CP0 observed no hook event", plugin.Tools)
	}
	manifest, ok := codexPluginFile(plugin, codex.PluginManifestPath)
	if !ok {
		t.Fatalf("plugin carries no manifest")
	}
	if strings.Contains(string(manifest.Bytes), `"hooks"`) {
		t.Errorf("the shipped plugin manifest wires a hooks key")
	}
	matcher, _ := codexPluginFile(plugin, codex.MatcherPath)
	for _, body := range []string{"# TypeScript style", "# Specs: the body is current truth"} {
		if strings.Contains(string(matcher.Bytes), body) {
			t.Errorf("the matcher module carries rule body %q", body)
		}
	}
	if !strings.Contains(string(matcher.Bytes), "shipped:rules/typescript/style.md") {
		t.Errorf("the matcher module does not inline the shipped rule identities")
	}

	spec := codexMatcherSpec{
		Base:   "/repo",
		Paths:  map[string]string{"ts": "src/a.ts"},
		Rebase: map[string]string{},
		Operations: []map[string]any{
			// A matching path on a tool whose structured input was never
			// exercised must not be delivered a body.
			{"tool": "read", "input": map[string]any{"path": "src/a.ts"}},
			{"tool": "bash", "input": map[string]any{"command": "cat src/a.ts"}},
			{"tool": "web_search", "input": map[string]any{"query": "src/a.ts"}},
		},
	}
	got, _ := runCodexMatcher(t, plugin, spec)
	if ids := got.Paths["ts"]; len(ids) == 0 {
		t.Fatalf("the matcher did not resolve a shipped rule for src/a.ts; identities are missing")
	}
	for i, op := range got.Operations {
		if covered, _ := op["covered"].(bool); covered {
			t.Errorf("operation %d (%v) was covered despite no proven structured input", i, spec.Operations[i])
		}
		if matched, _ := op["matched"].([]any); len(matched) != 0 {
			t.Errorf("operation %d received a matched body: %v", i, matched)
		}
	}

	ev.Outcome = "shipped plugin proves no tool input, wires no hook, carries no rule body, and delivers nothing for every observed operation"
	recordScenario(t, ev)
}

// A stale or malformed card must never survive or reach a target, and a
// shipped/wiki native-name collision must fail before any mutation.
func TestCodexRuleProducers(t *testing.T) {
	stateRoot := filepath.Join(isolatedHome(t), ".claude")
	wikiDir := filepath.Join(stateRoot, "rules", "wiki")

	ev := ScenarioEvidence{
		Scenario:  "cp8b/codex/rule-producers",
		Group:     "codex",
		Engine:    "rules + wiki (generic producers)",
		Criterion: "rename and deletion prune wiki cards; malformed metadata and native-name collisions are refused before mutation",
		Command:   "wiki.Refresh → rules.LoadShipped/LoadWiki → rules.Validate",
		Paths:     []string{stateRoot},
	}

	card := func(domain string) wiki.PointerCard {
		return wiki.PointerCard{Domain: domain, Include: []string{"**/*." + domain}, Body: "Domain: " + domain + ".\n"}
	}
	// Rename: writing a new domain prunes the card whose domain left the set.
	if _, err := wiki.Refresh(stateRoot, "cp8b-producers", wiki.RefreshRepo, []wiki.PointerCard{card("typescript")}); err != nil {
		t.Fatalf("refresh typescript: %v", err)
	}
	if !fileExists(filepath.Join(wikiDir, "typescript.md")) {
		t.Fatalf("the typescript card was not written")
	}
	if _, err := wiki.Refresh(stateRoot, "cp8b-producers", wiki.RefreshRepo, []wiki.PointerCard{card("python")}); err != nil {
		t.Fatalf("refresh python: %v", err)
	}
	if fileExists(filepath.Join(wikiDir, "typescript.md")) {
		t.Errorf("a renamed domain left its stale card behind")
	}
	if !fileExists(filepath.Join(wikiDir, "python.md")) {
		t.Errorf("the renamed domain's card was not written")
	}
	// Deletion: an empty card set prunes every owned card.
	if _, err := wiki.Refresh(stateRoot, "cp8b-producers", wiki.RefreshRepo, nil); err != nil {
		t.Fatalf("refresh empty: %v", err)
	}
	if fileExists(filepath.Join(wikiDir, "python.md")) {
		t.Errorf("a deleted domain left its card behind")
	}

	// Malformed: a card with no include globs is refused before any write, and
	// a shipped rule with an absolute pattern is refused naming its source.
	if _, err := wiki.Refresh(stateRoot, "cp8b-producers", wiki.RefreshRepo, []wiki.PointerCard{{
		Domain: "broken",
		Body:   "no globs\n",
	}}); err == nil {
		t.Errorf("the wiki producer accepted a card with no include globs")
	}
	if fileExists(filepath.Join(wikiDir, "broken.md")) {
		t.Errorf("a refused malformed card was written")
	}
	malformed := filepath.Join(stateRoot, "rules", "broken.md")
	scenarioMkfile(t, malformed, "---\npaths:\n  - \"/absolute/**\"\n---\n\nBody.\n")
	if _, err := rules.LoadShipped(filepath.Join(stateRoot, "rules")); err == nil {
		t.Errorf("the shipped producer accepted an absolute pattern")
	} else if !strings.Contains(err.Error(), "broken.md") {
		t.Errorf("the refusal %q does not name the malformed source", err)
	}
	if err := os.Remove(malformed); err != nil {
		t.Fatal(err)
	}

	// Collision: a shipped `atomic/wiki/<domain>.md` and a wiki card of the same
	// domain share one native name, so the combined set must fail validation.
	scenarioMkfile(t, filepath.Join(stateRoot, "rules", "atomic", "wiki", "style.md"), "---\npaths:\n  - \"**/*.md\"\n---\n\nShipped body.\n")
	if _, err := wiki.Refresh(stateRoot, "cp8b-producers", wiki.RefreshRepo, []wiki.PointerCard{card("style")}); err != nil {
		t.Fatalf("refresh style: %v", err)
	}
	shipped, err := rules.LoadShipped(filepath.Join(stateRoot, "rules"))
	if err != nil {
		t.Fatalf("load shipped: %v", err)
	}
	cards, err := rules.LoadWiki(filepath.Join(stateRoot, "rules"), "cp8b-producers")
	if err != nil {
		t.Fatalf("load wiki: %v", err)
	}
	combined := append(append([]rules.RuleRecord(nil), shipped...), cards...)
	err = rules.Validate(combined)
	if err == nil {
		t.Fatalf("a native-name collision between the shipped rule %s and the wiki card passed validation", "rules/atomic/wiki/style.md")
	}
	if !strings.Contains(err.Error(), "collision") {
		t.Errorf("validation error %q does not name a collision", err)
	}

	ev.Outcome = "renamed and deleted domains pruned; malformed card and rule refused by source; shipped/wiki native-name collision failed validation"
	recordScenario(t, ev)
}

// A hand edit inside the owned plugin package is a conflict, and a read-only
// inspection must never overwrite it.
func TestCodexChangedDerivativeConflict(t *testing.T) {
	home := isolatedHome(t)
	codexRoot := codexHomeRoot(t, home)
	steps := scenarioSteps(home)

	ev := ScenarioEvidence{
		Scenario:  "cp8b/codex/changed-derivative-conflict",
		Group:     "codex",
		Engine:    "install + doctor",
		Criterion: "a changed derivative of an owned resource is reported as a conflict and no read-only inspection overwrites it",
		Command:   "Converge (codex, enroll) → hand edit → install.Steps.Status + doctor category 22",
		Paths:     []string{home, codexRoot},
	}

	if _, err := steps.Converge(install.ConvergeRequest{Selection: install.Selection{Kind: harness.KindCodex}, Enroll: true}); err != nil {
		t.Fatalf("enroll codex: %v", err)
	}
	target := filepath.Join(codex.PackageResource(home), filepath.FromSlash(codex.MatcherPath))
	tampered := "# hand edited derivative\n"
	if err := os.WriteFile(target, []byte(tampered), 0o644); err != nil {
		t.Fatal(err)
	}

	report, err := steps.Status(install.Selection{Kind: harness.KindCodex})
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	var conflicted bool
	for _, status := range report.Targets {
		for _, r := range status.Resources {
			if r.Resource == codex.PackageResource(home) && r.State == harness.RowConflict {
				conflicted = true
			}
		}
	}
	if !conflicted {
		t.Fatalf("read-only status did not report the edited package as a conflict: %+v", report.Targets)
	}

	results, err := doctor.RunWith(doctor.Opts{
		Home:     home,
		Only:     []int{22},
		RepoRoot: isolatedHome(t),
	}, false)
	if err != nil {
		t.Fatalf("doctor: %v", err)
	}
	if len(results) != 1 || results[0].Index != 22 {
		t.Fatalf("doctor results = %+v, want category 22", results)
	}
	if results[0].Severity != doctor.WARN {
		t.Errorf("conflicts category = %s, want WARN for a changed derivative", results[0].Severity)
	}
	if !strings.Contains(results[0].Detail, "carries bytes Atomic did not record") {
		t.Errorf("conflicts detail = %q, want the changed-derivative phrasing", results[0].Detail)
	}
	if got := mustRead(t, target); string(got) != tampered {
		t.Errorf("a read-only inspection overwrote the changed derivative")
	}

	ev.Outcome = "edited package reported RowConflict by status and WARN by category 22; the derivative was not overwritten"
	recordScenario(t, ev)
}

// The account rejected the model before any Codex hook event, so no session row
// has an observation.
func TestCodexSessionRowsUncovered(t *testing.T) {
	ev := ScenarioEvidence{
		Scenario:  "cp8b/codex/session-rows-uncovered",
		Group:     "codex",
		Engine:    "capability record",
		Criterion: "Codex primary, resumed, and child session delivery stays unsupported and uncovered",
		Command:   "none — CP0 rejected the model before any hook event",
	}
	recordScenarioSkip(t, ev, "CP0 codex-runtime reached thread creation and the account rejected the configured model before any hook event, so primary, resumed, and child session delivery have no observation (whether another credential or model resolves the rejection is unverified)")
}

// One physical resource has one ownership record however many targets see it;
// an unenrolled home that sees it is visibility, not a consumer.
func TestCodexSharedOwnership(t *testing.T) {
	home := isolatedHome(t)
	roots := []string{
		filepath.Join(home, "codex-a"),
		filepath.Join(home, "codex-b"),
		filepath.Join(home, "codex-c"),
	}
	unenrolled := filepath.Join(home, "codex-unenrolled")
	t.Setenv(codex.HomeEnv, roots[0])
	for _, root := range append(roots, unenrolled) {
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	ev := ScenarioEvidence{
		Scenario:  "cp8b/codex/shared-ownership",
		Group:     "codex",
		Engine:    "harness/codex",
		Criterion: "one physical package has one ownership record with three consumers while an unenrolled home is visibility only",
		Command:   "codex.Enroll (three roots) → harness.Resources",
		Paths:     []string{home, roots[0], roots[1], roots[2], unenrolled},
	}

	a := codexAdapter()
	for i, root := range roots {
		result, err := a.Enroll(codex.EnrollRequest{Home: home, Root: root, OperationID: "cp8b-shared-" + string(rune('a'+i))})
		if err != nil {
			t.Fatalf("enroll %s: %v", root, err)
		}
		if result.PackageRoot != codex.PackageResource(home) {
			t.Fatalf("enroll %s published to %s, want the one home-anchored package", root, result.PackageRoot)
		}
		if i > 0 && contains(result.Applied, codex.PackageResource(home)) {
			t.Errorf("enroll %s rewrote the already-converged shared package: %v", root, result.Applied)
		}
	}

	ledger, err := installstate.LoadLedger(config.LedgerPath(home))
	if err != nil {
		t.Fatal(err)
	}
	var instances []harness.Instance
	for _, root := range append(roots, unenrolled) {
		instances = append(instances, harness.Instance{Kind: harness.KindCodex, ID: root, NativeRoot: root, Home: home, Exists: true})
	}
	resources := harness.Resources(ledger, instances, harness.SharedRoots(home))
	var pkg *harness.Resource
	for i := range resources {
		if resources[i].ID == codex.PackageResource(home) {
			pkg = &resources[i]
		}
	}
	if pkg == nil {
		t.Fatalf("resources = %+v, want the shared package record", resources)
	}
	if len(pkg.Consumers) != 3 {
		t.Errorf("package consumers = %v, want the three enrolled homes", pkg.Consumers)
	}
	unenrolledKey := (harness.Target{Kind: harness.KindCodex, Instance: unenrolled}).Key()
	if !contains(pkg.VisibleTo, unenrolledKey) {
		t.Errorf("package visible-to = %v, want the unenrolled home %s", pkg.VisibleTo, unenrolledKey)
	}
	if contains(pkg.Consumers, unenrolledKey) {
		t.Errorf("an unenrolled home was counted as a consumer")
	}
	for _, root := range roots {
		if !contains(pkg.Consumers, (harness.Target{Kind: harness.KindCodex, Instance: root}).Key()) {
			t.Errorf("enrolled home %s missing from consumers %v", root, pkg.Consumers)
		}
	}

	ev.Outcome = "one package record with three consumers; the unenrolled home reported as visibility only"
	recordScenario(t, ev)
}

// Concurrent enrollment must serialize on the lifecycle lock, and a generation
// swap must move every enrolled consumer while an unenrolled row refuses.
func TestCodexConcurrentLifecycle(t *testing.T) {
	home := isolatedHome(t)
	first := filepath.Join(home, "codex-a")
	second := filepath.Join(home, "codex-b")
	for _, root := range []string{first, second} {
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	ev := ScenarioEvidence{
		Scenario:  "cp8b/codex/concurrent-lifecycle",
		Group:     "codex",
		Engine:    "harness/codex + installstate",
		Criterion: "a concurrent enrollment blocks while the lifecycle lock is held; a generation swap converges every enrolled consumer; an unenrolled consumer's row refuses before mutation",
		Command:   "hold AcquireLock → codex.Enroll; swap the corpus generation → codex.Enroll; pin an unenrolled row → codex.Enroll",
		Paths:     []string{home, first, second},
	}

	a := codexAdapter()
	if _, err := a.Enroll(codex.EnrollRequest{Home: home, Root: first, OperationID: "cp8b-concurrent-first"}); err != nil {
		t.Fatalf("enroll first: %v", err)
	}

	// A concurrent enrollment blocks while the lock is held.
	lock, err := installstate.AcquireLock(home, installstate.WriterIdentity{OperationID: "cp8b-concurrent-hold"})
	if err != nil {
		t.Fatalf("acquire lock: %v", err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := a.Enroll(codex.EnrollRequest{Home: home, Root: second, OperationID: "cp8b-concurrent-second"})
		done <- err
	}()
	select {
	case err := <-done:
		_ = lock.Release()
		t.Fatalf("enrollment completed while the lifecycle lock was held (err=%v)", err)
	case <-time.After(250 * time.Millisecond):
	}
	if err := lock.Release(); err != nil {
		t.Fatalf("release lock: %v", err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("enrollment after lock release: %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatalf("enrollment did not proceed after the lock was released")
	}

	// An enrolled consumer's row is rewritten with the tree, so a swap converges.
	// Codex publishes one corpus, so the swap goes through the corpus seam.
	ledgerPath := config.LedgerPath(home)
	ledger, err := installstate.LoadLedger(ledgerPath)
	if err != nil {
		t.Fatal(err)
	}
	firstKey := harness.Target{Kind: harness.KindCodex, Instance: first}.Key()
	previous, ok := ledger.Find(firstKey, codex.PackageResource(home))
	if !ok {
		t.Fatalf("no package ownership row recorded for the first enrolled home")
	}

	third := filepath.Join(home, "codex-c")
	if err := os.MkdirAll(third, 0o755); err != nil {
		t.Fatal(err)
	}
	swapped := codex.New()
	swapped.Corpus = func() (*artifacts.Catalog, error) { return codexMatcherCorpus(t), nil }
	result, err := swapped.Enroll(codex.EnrollRequest{Home: home, Root: third, OperationID: "cp8b-concurrent-third"})
	if err != nil {
		t.Fatalf("enrollment across a generation swap: %v", err)
	}
	if result.Generation == previous.Generation {
		t.Fatalf("the swapped corpus published the same generation %q; the scenario proves nothing", previous.Generation)
	}
	ledger, err = installstate.LoadLedger(ledgerPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, root := range []string{first, second, third} {
		key := harness.Target{Kind: harness.KindCodex, Instance: root}.Key()
		row, ok := ledger.Find(key, codex.PackageResource(home))
		if !ok {
			t.Errorf("no ownership row for enrolled consumer %s after the generation swap", root)
			continue
		}
		if row.Generation != result.Generation {
			t.Errorf("consumer %s records generation %q, want the converged %q", root, row.Generation, result.Generation)
		}
	}

	// A row for an unenrolled target is a genuine pin that nothing here moves,
	// so the operation refuses before any mutation.
	pinnedRoot := filepath.Join(home, "codex-pinned")
	pinnedKey := harness.Target{Kind: harness.KindCodex, Instance: pinnedRoot}.Key()
	fourth := filepath.Join(home, "codex-d")
	if err := os.MkdirAll(fourth, 0o755); err != nil {
		t.Fatal(err)
	}
	ledger, err = installstate.LoadLedger(ledgerPath)
	if err != nil {
		t.Fatal(err)
	}
	ledger.Upsert(installstate.Row{
		Target:     pinnedKey,
		Resource:   codex.PackageResource(home),
		Consumer:   pinnedKey,
		Generation: "incompatible-generation",
		Tier:       string(codex.Tier),
		Applied:    installstate.AppliedValue{Path: codex.PackageResource(home), Kind: "tree"},
	})
	if err := ledger.Save(ledgerPath); err != nil {
		t.Fatal(err)
	}
	before := treeDigest(t, codex.PackageResource(home))
	_, err = swapped.Enroll(codex.EnrollRequest{Home: home, Root: fourth, OperationID: "cp8b-concurrent-pinned"})
	if err == nil {
		t.Fatalf("enrollment succeeded despite a pin on an unenrolled consumer")
	}
	if !strings.Contains(err.Error(), "refuses before plugin tree mutation") {
		t.Errorf("refusal = %q, want the shared-generation refusal", err)
	}
	if after := treeDigest(t, codex.PackageResource(home)); after != before {
		t.Errorf("the package changed despite the refusal")
	}

	ev.Outcome = "concurrent enrollment blocked on the held lock then completed; a generation swap converged every enrolled consumer onto the new generation; an unenrolled consumer's pin refused before mutation"
	recordScenario(t, ev)
}

// A lifecycle operation must recover unresolved journals oldest-first before it
// plans any mutation, committing verified applied bytes.
func TestCodexInterruptionRecovery(t *testing.T) {
	home := isolatedHome(t)
	codexRoot := codexHomeRoot(t, home)
	steps := scenarioSteps(home)

	ev := ScenarioEvidence{
		Scenario:  "cp8b/codex/interruption-recovery",
		Group:     "codex",
		Engine:    "harness/codex + installstate",
		Criterion: "an unresolved journal is recovered before the enrollment plans any mutation",
		Command:   "Converge (codex, enroll) → applied-unrecorded journal → ConvergeEnrolled",
		Paths:     []string{home, codexRoot},
	}

	if _, err := steps.Converge(install.ConvergeRequest{Selection: install.Selection{Kind: harness.KindCodex}, Enroll: true}); err != nil {
		t.Fatalf("enroll codex: %v", err)
	}
	ledger, err := installstate.LoadLedger(config.LedgerPath(home))
	if err != nil {
		t.Fatal(err)
	}
	var row *installstate.Row
	for i := range ledger.Rows {
		if ledger.Rows[i].Resource == codex.PackageResource(home) {
			row = &ledger.Rows[i]
		}
	}
	if row == nil {
		t.Fatalf("no package ownership row to build the interrupted operation from")
	}
	// An applied-but-unrecorded tree write: the native bytes already match the
	// intended digest, so recovery commits them rather than discarding.
	m := installstate.Mutation{
		Unit: "cp8b-codex-recovery", Resource: row.Resource, Target: row.Target,
		Kind: row.Applied.Kind, Path: row.Applied.Path, Intended: row.Applied.Digest,
		PriorObserved: true, BackupSum: "unused",
	}
	journalPath := scenarioWriteJournal(t, home, scenarioJournal("cp8b-codex-recovery", []installstate.Mutation{m},
		[]installstate.Progress{{Unit: m.Unit, State: installstate.StateApplied, At: scenarioFixedTime()}}))
	if !fileExists(journalPath) {
		t.Fatalf("the unresolved journal was not written")
	}

	reports, err := steps.ConvergeEnrolled()
	if err != nil {
		t.Fatalf("converge enrolled: %v", err)
	}
	if len(reports) != 1 || len(reports[0].Blockers) > 0 {
		t.Fatalf("reports = %+v, want the enrolled Codex target converged", reports)
	}
	// The journal existed before enrollment, so its absence now means recovery
	// consumed it.
	if fileExists(journalPath) {
		t.Errorf("the recovered journal survived the enrollment; it was not consumed")
	}
	if n := scenarioJournalCount(home); n != 0 {
		t.Errorf("journal files remaining = %d, want 0 after recovery consumed them", n)
	}
	// The recovery effect: the committed applied bytes are the package's bytes,
	// so the owned tree still verifies at the digest its ledger row records.
	after, err := installstate.LoadLedger(config.LedgerPath(home))
	if err != nil {
		t.Fatal(err)
	}
	committed, ok := after.Find(row.Target, row.Resource)
	if !ok {
		t.Fatalf("the package ownership row was dropped by the recovery")
	}
	obs, err := managedfile.Observe(codex.PackageResource(home), managedfile.KindTree)
	if err != nil {
		t.Fatal(err)
	}
	if obs.Digest != committed.Applied.Digest {
		t.Errorf("package digest = %q, want the ledger's committed applied digest %q", obs.Digest, committed.Applied.Digest)
	}

	ev.Outcome = "applied-unrecorded journal recovered and consumed before the enrollment converged"
	recordScenario(t, ev)
}

// Repair must restore drift on enrolled targets only, never enrolling a newly
// discovered instance as a side effect.
func TestCodexRepair(t *testing.T) {
	home := isolatedHome(t)
	codexRoot := codexHomeRoot(t, home)
	steps := scenarioSteps(home)

	ev := ScenarioEvidence{
		Scenario:  "cp8b/codex/repair",
		Group:     "codex",
		Engine:    "install + harness/codex",
		Criterion: "repair restores drift on an enrolled Codex target and refuses, without enrolling, an unenrolled one",
		Command:   "Converge (codex, enroll) → corrupt package → Converge (repair) + unenrolled refusal",
		Paths:     []string{home, codexRoot},
	}

	if _, err := steps.Converge(install.ConvergeRequest{Selection: install.Selection{Kind: harness.KindCodex}, Enroll: true}); err != nil {
		t.Fatalf("enroll codex: %v", err)
	}
	packageRoot := codex.PackageResource(home)
	target := filepath.Join(packageRoot, filepath.FromSlash(codex.MatcherPath))
	plugin := codexShippedPlugin(t)
	want, ok := codexPluginFile(plugin, codex.MatcherPath)
	if !ok {
		t.Fatalf("plugin carries no matcher module")
	}
	if err := os.WriteFile(target, []byte("drift\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	reports, err := steps.Converge(install.ConvergeRequest{Selection: install.Selection{Kind: harness.KindCodex}})
	if err != nil {
		t.Fatalf("repair: %v", err)
	}
	if len(reports) != 1 || len(reports[0].Blockers) > 0 {
		t.Fatalf("repair reports = %+v, want one unblocked target", reports)
	}
	if got := mustRead(t, target); string(got) != string(want.Bytes) {
		t.Errorf("repair did not restore the published matcher module")
	}

	// An unenrolled home refuses repair and is not enrolled by the attempt.
	fresh := isolatedHome(t)
	freshRoot := codexHomeRoot(t, fresh)
	if _, err := scenarioSteps(fresh).Converge(install.ConvergeRequest{Selection: install.Selection{Kind: harness.KindCodex}}); err == nil {
		t.Errorf("repair of an unenrolled Codex target succeeded")
	}
	if enrolledTarget(t, fresh, harness.KindCodex, freshRoot) {
		t.Errorf("the refused repair enrolled a newly discovered instance")
	}

	ev.Outcome = "repair restored the edited package; an unenrolled target refused and was never enrolled"
	recordScenario(t, ev)
}

// A missing capability row must read as unsupported, so no promised Codex
// surface besides registration reads as parity.
func TestCodexPromisedCapabilitiesUnsupported(t *testing.T) {
	plugin := codexShippedPlugin(t)
	root := isolatedHome(t)
	t.Setenv(codex.HomeEnv, root)

	ev := ScenarioEvidence{
		Scenario:  "cp8b/codex/promised-capabilities-unsupported",
		Group:     "codex",
		Engine:    "harness/codex",
		Criterion: "every promised Codex capability outside the observed registration row is unsupported with evidence",
		Command:   "codex.BuildPlugin + Adapter.RuntimeState + CodexCapabilities",
		Paths:     []string{root},
	}

	matrix := harness.CodexCapabilities()
	for _, role := range codexWithheldRoles {
		row := matrix.Capability(role)
		if row.Status == harness.StatusSupported {
			t.Errorf("capability %s reports supported although CP0 proved no hook event", role)
		}
		if row.Evidence == "" && row.Limitation == "" {
			t.Errorf("capability %s carries neither evidence nor a limitation", role)
		}
	}
	for _, gap := range plugin.Gaps {
		if gap.Status == harness.StatusSupported {
			t.Errorf("plugin gap %s reports supported", gap.Role)
		}
		if gap.Evidence == "" && gap.Limitation == "" {
			t.Errorf("plugin gap %s carries neither evidence nor a limitation", gap.Role)
		}
	}
	for _, gap := range plugin.Unproven {
		if gap.Surface == "" || gap.Evidence == "" {
			t.Errorf("unproven surface %+v is missing its identity or evidence", gap)
		}
	}
	if len(plugin.Hooks.Registered) != 0 || plugin.Hooks.ConfigFile != "" {
		t.Errorf("plugin registered hooks %+v although every justifying row is unsupported", plugin.Hooks)
	}
	for _, row := range codexAdapter().RuntimeState(root) {
		want := harness.StatusUnsupported
		if row.Surface == "session-context delivery" {
			want = harness.StatusPartial
		}
		if row.Status != want || row.Evidence == "" {
			t.Errorf("runtime surface %q = %s (%q), want %s with evidence", row.Surface, row.Status, row.Evidence, want)
		}
	}

	ev.Outcome = "session-context delivery is partial and other runtime surfaces remain unsupported with evidence; no plugin hook registered; no unproven surface omitted"
	recordScenario(t, ev)
}

func TestCodexDefaultHomeDiscovery(t *testing.T) {
	home := isolatedHome(t)
	root := filepath.Join(home, ".codex")
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv(codex.HomeEnv, "")
	if err := os.Unsetenv(codex.HomeEnv); err != nil {
		t.Fatal(err)
	}
	steps := scenarioStepsWith(home, claude.New(), codexAdapter())
	ev := ScenarioEvidence{
		Scenario:  "cp8b/codex/default-home-discovery",
		Group:     "codex",
		Engine:    "install + harness/codex",
		Criterion: "with CODEX_HOME unset, explicit selection resolves ~/.codex even when missing; autodetection selects it only once it exists, without changing user files",
		Command:   "install.Steps.Resolve (explicit selection and installed-harness detection)",
		Paths:     []string{home, root},
	}
	defer func() { recordScenario(t, ev) }()

	selected, err := steps.Resolve(install.Selection{Kind: harness.KindCodex})
	if err != nil || len(selected) != 1 || selected[0].NativeRoot != root || selected[0].Exists {
		t.Fatalf("explicit selection = %+v, %v; want missing Codex root %s", selected, err, root)
	}
	all, err := steps.Resolve(install.Selection{All: true})
	if err != nil {
		t.Fatal(err)
	}
	inst, err := harness.Select(all, harness.Selector{Kind: harness.KindCodex})
	if err != nil || inst.NativeRoot != root || inst.Exists {
		t.Fatalf("--all selected %+v, %v; want missing Codex root %s", inst, err, root)
	}
	detected, err := steps.Resolve(install.Selection{Detect: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, inst := range detected {
		if inst.Kind == harness.KindCodex {
			t.Fatalf("autodetection returned absent Codex instance %+v", inst)
		}
	}
	if _, err := os.Stat(root); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("selection created or could not inspect %s: %v", root, err)
	}

	writeTree(t, root, map[string]string{"config.toml": "# user configuration\n"})
	before := treeDigest(t, home)
	detected, err = steps.Resolve(install.Selection{Detect: true})
	if err != nil || len(detected) != 1 || detected[0].Kind != harness.KindCodex || detected[0].NativeRoot != root || !detected[0].Exists {
		t.Fatalf("autodetection = %+v, %v; want existing Codex root %s", detected, err, root)
	}
	if treeDigest(t, home) != before {
		t.Fatal("autodetection changed the temporary home")
	}
	ev.Outcome = "explicit selection resolved the missing root without creating it; autodetection found the populated root without modifying the home"
}

func TestCodexDefaultHomeNativeConfig(t *testing.T) {
	ev := ScenarioEvidence{
		Scenario:  "cp8b/codex/default-home-native-config",
		Group:     "codex",
		Engine:    "codex CLI",
		Criterion: "with CODEX_HOME unset, Codex reads a disabled server's configuration from ~/.codex/config.toml outside the working directory",
		Command:   "codex mcp get runtimeproof --json",
	}
	binary, err := exec.LookPath("codex")
	if err != nil {
		recordScenarioSkip(t, ev, "codex binary unavailable: cannot observe its default configuration root")
	}
	home := isolatedHome(t)
	root := filepath.Join(home, ".codex")
	const marker = "runtimeproof-default-home-command"
	writeTree(t, root, map[string]string{"config.toml": "[mcp_servers.runtimeproof]\nenabled = false\ncommand = \"" + marker + "\"\n"})
	ev.Paths = []string{root}
	defer func() { recordScenario(t, ev) }()

	cmd := exec.Command(binary, "mcp", "get", "runtimeproof", "--json")
	cmd.Dir = t.TempDir()
	cmd.Env = []string{"HOME=" + home, "USERPROFILE=" + home, "PATH=" + os.Getenv("PATH")}
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("codex mcp get: %v", err)
	}
	var server struct {
		Transport struct {
			Command string `json:"command"`
		} `json:"transport"`
	}
	if err := json.Unmarshal(out, &server); err != nil || server.Transport.Command != marker {
		t.Fatalf("codex mcp get = %s (%v); want command from %s", out, err, root)
	}
	ev.Outcome = "the native CLI returned the command present only in the temporary home's default Codex configuration"
}
