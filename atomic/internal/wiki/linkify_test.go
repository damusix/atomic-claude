package wiki_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/damusix/atomic-claude/atomic/internal/config"
	"github.com/damusix/atomic-claude/atomic/internal/wiki"
)

// setupLinkifyRealm creates a realm directory with:
//   - root/index.md (with a token pointing at root/README.md)
//   - root/wiki/concerns/cross.md (with a token pointing at root/README.md)
//   - root/wiki/repos/repoA.md (with repo: repoA in frontmatter, and a token pointing at repoA/main.go)
//   - root/README.md (target for index and concerns)
//   - root/repoA/main.go (target for repoA summary)
func setupLinkifyRealm(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	// Targets
	writeFile(t, root, "README.md", "# realm\n")
	writeFile(t, root, "repoA/main.go", "package main\n")

	// Wiki artifacts
	writeFile(t, root, "index.md",
		"# index\n\nSee `README.md` for realm overview.\n")
	writeFile(t, root, "wiki/concerns/cross.md",
		"# cross\n\nSee `README.md` for details.\n")
	writeFile(t, root, "wiki/repos/repoA.md",
		"---\nrepo: repoA\n---\n\n# repoA\n\nKey file: `repoA/main.go`\n")

	return root
}

// writeFile writes content to root/rel, creating parent dirs.
func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	abs := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
}

// readFile reads a file and returns its content.
func readFileContent(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func TestLinkifyWiki_IndexLinked(t *testing.T) {
	root := setupLinkifyRealm(t)
	if err := wiki.LinkifyWiki(root); err != nil {
		t.Fatalf("LinkifyWiki: %v", err)
	}
	content := readFileContent(t, filepath.Join(root, "index.md"))
	if !strings.Contains(content, "[`README.md`](README.md)") {
		t.Errorf("index.md token not linkified:\n%s", content)
	}
}

func TestLinkifyWiki_ConcernLinked(t *testing.T) {
	root := setupLinkifyRealm(t)
	if err := wiki.LinkifyWiki(root); err != nil {
		t.Fatalf("LinkifyWiki: %v", err)
	}
	content := readFileContent(t, filepath.Join(root, "wiki", "concerns", "cross.md"))
	if !strings.Contains(content, "[`README.md`]") {
		t.Errorf("concern not linkified:\n%s", content)
	}
}

func TestLinkifyWiki_LeavesNestedRealmNamedWikiAlone(t *testing.T) {
	root := setupLinkifyRealm(t)
	nested := filepath.Join(root, "wiki")
	if _, err := config.EnsureScopeMarker(nested, "realm"); err != nil {
		t.Fatal(err)
	}
	concern := filepath.Join(nested, "concerns", "cross.md")
	before := readFileContent(t, concern)
	if err := wiki.LinkifyWiki(root); err != nil {
		t.Fatal(err)
	}
	if got := readFileContent(t, concern); got != before {
		t.Errorf("linkify modified a separate realm's notes: %s", got)
	}
}

func TestLinkifyWiki_RepoSummaryLinked(t *testing.T) {
	root := setupLinkifyRealm(t)
	if err := wiki.LinkifyWiki(root); err != nil {
		t.Fatalf("LinkifyWiki: %v", err)
	}
	content := readFileContent(t, filepath.Join(root, "wiki", "repos", "repoA.md"))
	if strings.Contains(content, "[`repoA/main.go`]") {
		t.Errorf("cross-base token was incorrectly linked:\n%s", content)
	}
}

func TestLinkifyWiki_RepoSummaryLinked_CorrectBase(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "repoA/main.go", "package main\n")
	// Use a repo-relative token: `main.go`
	writeFile(t, root, "wiki/repos/repoA.md",
		"---\nrepo: repoA\n---\n\n# repoA\n\nKey file: `main.go`\n")

	if err := wiki.LinkifyWiki(root); err != nil {
		t.Fatalf("LinkifyWiki: %v", err)
	}
	content := readFileContent(t, filepath.Join(root, "wiki", "repos", "repoA.md"))
	if !strings.Contains(content, "[`main.go`]") {
		t.Errorf("repo-relative token not linkified:\n%s", content)
	}
}

func TestLinkifyWiki_MissingRepoKey(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "README.md", "# realm\n")
	writeFile(t, root, "wiki/repos/unknown.md",
		"# unknown\n\nSee `README.md`.\n")

	if err := wiki.LinkifyWiki(root); err != nil {
		t.Fatalf("LinkifyWiki should not error on missing repo: key: %v", err)
	}
	// Content should be unchanged (no linkification without a valid base).
	content := readFileContent(t, filepath.Join(root, "wiki", "repos", "unknown.md"))
	if strings.Contains(content, "[`README.md`]") {
		t.Errorf("file without repo: key was incorrectly linkified:\n%s", content)
	}
}

func TestLinkifyWiki_Idempotent(t *testing.T) {
	root := setupLinkifyRealm(t)

	if err := wiki.LinkifyWiki(root); err != nil {
		t.Fatalf("first run: %v", err)
	}
	after1 := readFileContent(t, filepath.Join(root, "index.md"))

	if err := wiki.LinkifyWiki(root); err != nil {
		t.Fatalf("second run: %v", err)
	}
	after2 := readFileContent(t, filepath.Join(root, "index.md"))

	if after1 != after2 {
		t.Errorf("not idempotent:\nafter1: %q\nafter2: %q", after1, after2)
	}
}

func TestLinkifyWiki_EmptyWikiDir(t *testing.T) {
	root := t.TempDir()
	if err := wiki.LinkifyWiki(root); err != nil {
		t.Errorf("expected no error on empty realm: %v", err)
	}
}

func TestLinkifyWiki_DoesNotModifyLinkedLegacyFiles(t *testing.T) {
	root := t.TempDir()
	backing := t.TempDir()
	const original = "# Historical content\n\nSee `README.md`.\n"
	writeFile(t, root, "README.md", "# Readme\n")
	writeFile(t, backing, "index.md", original)
	writeFile(t, backing, "concerns/old.md", original)
	if err := os.Symlink(backing, filepath.Join(root, "wiki")); err != nil {
		t.Fatal(err)
	}
	if err := wiki.LinkifyWiki(root); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"index.md", "concerns/old.md"} {
		if got := readFileContent(t, filepath.Join(backing, rel)); got != original {
			t.Fatalf("linked legacy %s changed: %q", rel, got)
		}
	}
}
