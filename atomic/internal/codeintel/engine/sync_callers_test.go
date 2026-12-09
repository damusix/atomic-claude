// Sync must leave the graph as a fresh index would, including the edges that
// unchanged files have into a changed one (#368).
package engine_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/damusix/atomic-claude/atomic/internal/codeintel/engine"
	"github.com/damusix/atomic-claude/atomic/internal/codeintel/types"
)

// syncGraph mirrors `atomic code sync`: sync, framework nodes, resolve. On an
// empty index that is a fresh `atomic code index`.
func syncGraph(t *testing.T, e *engine.Engine) {
	t.Helper()
	ctx := context.Background()
	if err := e.Sync(ctx); err != nil {
		t.Fatal("Sync:", err)
	}
	if _, err := e.ExtractFrameworkNodes(ctx); err != nil {
		t.Fatal("ExtractFrameworkNodes:", err)
	}
	if err := e.ResolveReferences(ctx); err != nil {
		t.Fatal("ResolveReferences:", err)
	}
}

// openEngine initializes an empty index over dir.
func openEngine(t *testing.T, dir string) *engine.Engine {
	t.Helper()
	e, err := engine.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(e.Close)
	if err := e.Init(context.Background()); err != nil {
		t.Fatal("Init:", err)
	}
	return e
}

func indexedFixture(t *testing.T) (string, *engine.Engine) {
	t.Helper()
	dir := writeFixture(t)
	e := openEngine(t, dir)
	syncGraph(t, e)
	return dir, e
}

// callersOf lists "file:function" for every calls edge into the named function.
func callersOf(t *testing.T, e *engine.Engine, name string) []string {
	t.Helper()
	ctx := context.Background()
	nodes, err := e.GetNodesByName(ctx, name, types.NodeKindFunction)
	if err != nil {
		t.Fatal("GetNodesByName:", err)
	}
	var callers []string
	for _, n := range nodes {
		edges, err := e.GetIncomingEdges(ctx, n.ID)
		if err != nil {
			t.Fatal("GetIncomingEdges:", err)
		}
		for _, edge := range edges {
			if edge.Kind != types.EdgeKindCalls {
				continue
			}
			src, err := e.GetNode(ctx, edge.Source)
			if err != nil {
				t.Fatal("GetNode:", err)
			}
			callers = append(callers, src.FilePath+":"+src.Name)
		}
	}
	sort.Strings(callers)
	return callers
}

// graphEdges renders every edge as one comparable line, sorted, duplicates kept.
func graphEdges(t *testing.T, e *engine.Engine) []string {
	t.Helper()
	edges, err := e.GetAllEdges(context.Background())
	if err != nil {
		t.Fatal("GetAllEdges:", err)
	}
	lines := make([]string, 0, len(edges))
	for _, edge := range edges {
		lines = append(lines, fmt.Sprintf("%s -%s-> %s @%d:%d %s",
			edge.Source, edge.Kind, edge.Target, edge.Line, edge.Column, edge.Provenance))
	}
	sort.Strings(lines)
	return lines
}

// freshEdges indexes dir from nothing into a separate database.
func freshEdges(t *testing.T, dir string) []string {
	t.Helper()
	e, err := engine.NewWithDBPath(dir, filepath.Join(t.TempDir(), "fresh.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if err := e.Init(context.Background()); err != nil {
		t.Fatal("Init:", err)
	}
	syncGraph(t, e)
	return graphEdges(t, e)
}

func assertSameAsFreshIndex(t *testing.T, dir string, e *engine.Engine) {
	t.Helper()
	got, want := graphEdges(t, e), freshEdges(t, dir)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("edges after sync differ from a fresh index\nsynced:\n  %s\nfresh:\n  %s",
			strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

func TestSync_KeepsCallersWhenDefiningFileChanges(t *testing.T) {
	cases := []struct {
		name string
		edit func(src string) string
	}{
		// Node ids are unchanged: the nodes are deleted and re-inserted.
		{"comment appended", func(src string) string { return src + "\n// edited\n" }},
		// Node ids embed the line, so Greet becomes a different node.
		{"function moved down", func(src string) string {
			return strings.Replace(src, "// Greet returns", "var unrelated = 1\n\n// Greet returns", 1)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir, e := indexedFixture(t)
			want := []string{"main.go:main"}
			if got := callersOf(t, e, "Greet"); fmt.Sprint(got) != fmt.Sprint(want) {
				t.Fatalf("callers before the edit = %v, want %v", got, want)
			}

			if err := os.WriteFile(filepath.Join(dir, "greeter.go"), []byte(tc.edit(fixtureA)), 0o644); err != nil {
				t.Fatal(err)
			}
			syncGraph(t, e)

			if got := callersOf(t, e, "Greet"); fmt.Sprint(got) != fmt.Sprint(want) {
				t.Errorf("callers after sync = %v, want %v: main.go did not change and Greet still exists", got, want)
			}
			assertSameAsFreshIndex(t, dir, e)

			// A second sync with nothing changed must not add edges.
			syncGraph(t, e)
			assertSameAsFreshIndex(t, dir, e)
		})
	}
}

func TestSync_RestoresCallersWhenFunctionReturns(t *testing.T) {
	dir, e := indexedFixture(t)
	greeter := filepath.Join(dir, "greeter.go")

	if err := os.WriteFile(greeter, []byte("package greeter\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	syncGraph(t, e)
	if got := callersOf(t, e, "Greet"); len(got) != 0 {
		t.Fatalf("callers with Greet removed = %v, want none", got)
	}

	if err := os.WriteFile(greeter, []byte(fixtureA), 0o644); err != nil {
		t.Fatal(err)
	}
	syncGraph(t, e)
	if got, want := callersOf(t, e, "Greet"), []string{"main.go:main"}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("callers after Greet returned = %v, want %v", got, want)
	}
	assertSameAsFreshIndex(t, dir, e)
}

func TestSync_KeepsCallersWhenDefiningFileMoves(t *testing.T) {
	dir, e := indexedFixture(t)

	if err := os.Rename(filepath.Join(dir, "greeter.go"), filepath.Join(dir, "hello.go")); err != nil {
		t.Fatal(err)
	}
	syncGraph(t, e)

	if got, want := callersOf(t, e, "Greet"), []string{"main.go:main"}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("callers after the file moved = %v, want %v", got, want)
	}
	assertSameAsFreshIndex(t, dir, e)
}

// IndexFiles replaces a listed file's nodes the same way Sync does.
func TestIndexFiles_KeepsCallersOfReindexedFile(t *testing.T) {
	dir, e := indexedFixture(t)
	ctx := context.Background()
	greeter := filepath.Join(dir, "greeter.go")

	if err := os.WriteFile(greeter, []byte(fixtureA+"\n// edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := e.IndexFiles(ctx, []string{greeter}); err != nil {
		t.Fatal("IndexFiles:", err)
	}
	if err := e.ResolveReferences(ctx); err != nil {
		t.Fatal("ResolveReferences:", err)
	}

	if got, want := callersOf(t, e, "Greet"), []string{"main.go:main"}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("callers after IndexFiles = %v, want %v", got, want)
	}
	assertSameAsFreshIndex(t, dir, e)
}

// A SQL string in code becomes a string-match edge to the table it names, and
// the reference behind that edge is deleted like any other resolved one.
func TestSync_KeepsSQLStringEdgesWhenSchemaFileChanges(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"queries.ts", "schema.sql"} {
		src, err := os.ReadFile(filepath.Join(sqlStringMatchFixtureDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), src, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	e := openEngine(t, dir)
	syncGraph(t, e)

	stringMatches := func() int {
		n := 0
		for _, line := range graphEdges(t, e) {
			if strings.HasSuffix(line, " string-match") {
				n++
			}
		}
		return n
	}
	before := stringMatches()
	if before == 0 {
		t.Fatal("fixture produced no string-match edge from queries.ts into schema.sql")
	}

	schema := filepath.Join(dir, "schema.sql")
	src, err := os.ReadFile(schema)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(schema, append(src, []byte("\n-- edited\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	syncGraph(t, e)

	if got := stringMatches(); got != before {
		t.Errorf("string-match edges after sync = %d, want %d: queries.ts did not change and its tables still exist", got, before)
	}
	assertSameAsFreshIndex(t, dir, e)
}

// The caller changes in the same sync as the file it calls into.
func TestSync_DefiningFileAndCallerChangeTogether(t *testing.T) {
	dir, e := indexedFixture(t)

	moved := strings.Replace(fixtureA, "// Greet returns", "var unrelated = 1\n\n// Greet returns", 1)
	if err := os.WriteFile(filepath.Join(dir, "greeter.go"), []byte(moved), 0o644); err != nil {
		t.Fatal(err)
	}
	caller := strings.Replace(fixtureB, "func main()", "var alsoUnrelated = 2\n\nfunc main()", 1)
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(caller), 0o644); err != nil {
		t.Fatal(err)
	}
	syncGraph(t, e)

	if got, want := callersOf(t, e, "Greet"), []string{"main.go:main"}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("callers after both files changed = %v, want %v", got, want)
	}
	assertSameAsFreshIndex(t, dir, e)
}

// One unchanged file calls into two files that change in the same run.
func TestSync_TwoChangedFilesShareACaller(t *testing.T) {
	dir := t.TempDir()
	alpha := "package lib\n\nfunc Alpha() int {\n\treturn 1\n}\n"
	beta := "package lib\n\nfunc Beta() int {\n\treturn 2\n}\n"
	files := map[string]string{
		"alpha.go": alpha,
		"beta.go":  beta,
		"use.go":   "package lib\n\nfunc Use() int {\n\treturn Alpha() + Beta()\n}\n",
	}
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	e := openEngine(t, dir)
	syncGraph(t, e)

	for name, src := range map[string]string{"alpha.go": alpha, "beta.go": beta} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("// moved\n"+src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	syncGraph(t, e)

	for _, fn := range []string{"Alpha", "Beta"} {
		if got, want := callersOf(t, e, fn), []string{"use.go:Use"}; fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("callers of %s = %v, want %v", fn, got, want)
		}
	}
	assertSameAsFreshIndex(t, dir, e)
}

// A caller that cannot be read while its target changes has to be picked up
// by a later sync, although its own content never changed.
func TestSync_UnreadableCallerIsRefreshedOnceReadable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads a mode-000 file")
	}
	dir, e := indexedFixture(t)
	caller := filepath.Join(dir, "main.go")

	if err := os.Chmod(caller, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(caller, 0o644) })
	if err := os.WriteFile(filepath.Join(dir, "greeter.go"), []byte(fixtureA+"\n// edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	syncGraph(t, e)

	if err := os.Chmod(caller, 0o644); err != nil {
		t.Fatal(err)
	}
	syncGraph(t, e)

	if got, want := callersOf(t, e, "Greet"), []string{"main.go:main"}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("callers once main.go is readable again = %v, want %v", got, want)
	}
	assertSameAsFreshIndex(t, dir, e)
}

// Refresh is what the MCP daemon's poller and serve's reindex call: nothing
// else runs resolution for them.
func TestRefresh_ResolvesWhatSyncStored(t *testing.T) {
	dir := writeFixture(t)
	e := openEngine(t, dir)
	ctx := context.Background()
	if err := e.Refresh(ctx); err != nil {
		t.Fatal("Refresh:", err)
	}
	want := []string{"main.go:main"}
	if got := callersOf(t, e, "Greet"); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("callers after the first Refresh = %v, want %v", got, want)
	}

	if err := os.WriteFile(filepath.Join(dir, "greeter.go"), []byte(fixtureA+"\n// edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := e.Refresh(ctx); err != nil {
		t.Fatal("Refresh:", err)
	}
	if got := callersOf(t, e, "Greet"); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("callers after Refresh picked up the edit = %v, want %v", got, want)
	}
	assertSameAsFreshIndex(t, dir, e)

	// Nothing changed: the skipped resolution must leave the graph as it is.
	if err := e.Refresh(ctx); err != nil {
		t.Fatal("Refresh:", err)
	}
	assertSameAsFreshIndex(t, dir, e)
}
