package wiki_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/damusix/atomic-claude/atomic/internal/config"
	"github.com/damusix/atomic-claude/atomic/internal/wiki"
)

func fixedClock() func() time.Time {
	t := time.Date(2026, 6, 6, 12, 0, 0, 0, time.UTC)
	return func() time.Time { return t }
}

func makeGitRepo(t *testing.T, parent, name string) string {
	t.Helper()
	dir := filepath.Join(parent, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "init", dir)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Run(); err != nil {
		t.Fatalf("git init %s: %v", dir, err)
	}
	return dir
}

func writeSignals(t *testing.T, dir string) {
	t.Helper()
	p := filepath.Join(dir, ".claude", "project", "signals.md")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("# signals\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// setupFixtureTree builds:
//
//	root/
//	  repoA/           — git repo WITH signals  → indexed
//	  repoB/           — git repo WITHOUT signals → pending
//	  not-a-repo/
//	    repoC/         — git repo nested inside non-repo dir → pending
//	  node_modules/    — junk skip dir
//	  dist/            — junk skip dir
//	  tmp/             — junk skip dir
//
// root itself IS a git repo (must be excluded from membership).
func setupFixtureTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	// Make root a git repo itself — must NOT appear as a member.
	cmd := exec.Command("git", "init", root)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Run(); err != nil {
		t.Fatalf("git init root: %v", err)
	}

	// repoA — has signals
	repoA := makeGitRepo(t, root, "repoA")
	writeSignals(t, repoA)

	// repoB — no signals
	makeGitRepo(t, root, "repoB")

	// not-a-repo/repoC
	notRepo := filepath.Join(root, "not-a-repo")
	if err := os.MkdirAll(notRepo, 0o755); err != nil {
		t.Fatal(err)
	}
	makeGitRepo(t, notRepo, "repoC")

	for _, junk := range []string{"node_modules", "dist", "tmp"} {
		if err := os.MkdirAll(filepath.Join(root, junk), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	return root
}

func indexMDPath(root string) string {
	return filepath.Join(root, "index.md")
}

func readIndexMD(t *testing.T, root string) string {
	t.Helper()
	data, err := os.ReadFile(indexMDPath(root))
	if err != nil {
		t.Fatalf("read index.md: %v", err)
	}
	return string(data)
}

func TestScan_HappyPath(t *testing.T) {
	root := setupFixtureTree(t)
	opts := wiki.Options{Clock: fixedClock()}

	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("Scan: %v", err)
	}

	content := readIndexMD(t, root)
	if !strings.Contains(content, "capture buckets") || !strings.Contains(content, "member repos") {
		t.Errorf("index does not explain realm capture and indexing:\n%s", content)
	}
	if _, err := os.Lstat(filepath.Join(root, "wiki")); !os.IsNotExist(err) {
		t.Errorf("scan created a nested wiki: %v", err)
	}

	if !strings.Contains(content, `<wiki-scan`) {
		t.Error("index.md missing <wiki-scan open tag")
	}
	if !strings.Contains(content, `</wiki-scan>`) {
		t.Error("index.md missing </wiki-scan> close tag")
	}

	// root attribute present
	if !strings.Contains(content, `root="`) {
		t.Error("wiki-scan missing root attribute")
	}

	// generated attribute with injected date
	if !strings.Contains(content, `generated="2026-06-06"`) {
		t.Errorf("wiki-scan missing generated date; content:\n%s", content)
	}

	// repoA → indexed (has signals): both path AND status must appear together on the same line.
	{
		found := false
		for _, line := range strings.Split(content, "\n") {
			if strings.Contains(line, `path="repoA"`) && strings.Contains(line, `status="indexed"`) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("repoA not indexed (path and status must be on the same <repo/> tag); content:\n%s", content)
		}
	}

	// repoB → pending: both path AND status must appear together on the same line.
	{
		found := false
		for _, line := range strings.Split(content, "\n") {
			if strings.Contains(line, `path="repoB"`) && strings.Contains(line, `status="pending"`) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("repoB not pending (path and status must be on the same <repo/> tag); content:\n%s", content)
		}
	}

	// repoC (nested) → pending
	if !strings.Contains(content, `repoC`) {
		t.Errorf("repoC (nested in not-a-repo) not found; content:\n%s", content)
	}

	// root itself NOT a member
	if strings.Contains(content, `path="."`) || strings.Contains(content, `path=""`) {
		t.Errorf("root should not appear as a member; content:\n%s", content)
	}

	// Junk dirs not present as members
	for _, junk := range []string{"node_modules", "dist", "tmp"} {
		if strings.Contains(content, `path="`+junk+`"`) {
			t.Errorf("junk dir %q should not appear as member", junk)
		}
	}
}

func TestScan_IndexedStatus(t *testing.T) {
	root := t.TempDir()
	repoA := makeGitRepo(t, root, "repoA")
	writeSignals(t, repoA)
	makeGitRepo(t, root, "repoB") // no signals → pending

	opts := wiki.Options{Clock: fixedClock()}
	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("Scan: %v", err)
	}

	content := readIndexMD(t, root)
	if !strings.Contains(content, `status="indexed"`) {
		t.Errorf("repoA should be indexed: %s", content)
	}
	if !strings.Contains(content, `status="pending"`) {
		t.Errorf("repoB should be pending: %s", content)
	}
}

func TestScan_RootExcludedFromMembership(t *testing.T) {
	root := t.TempDir()
	// root is itself a git repo
	cmd := exec.Command("git", "init", root)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Run(); err != nil {
		t.Fatalf("git init: %v", err)
	}
	// Add one child repo so there's something in the block
	makeGitRepo(t, root, "child")

	opts := wiki.Options{Clock: fixedClock()}
	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("Scan: %v", err)
	}

	content := readIndexMD(t, root)
	// root must not appear
	if strings.Contains(content, `path="."`) || strings.Contains(content, `path=""`) {
		t.Errorf("root must not appear as member; content:\n%s", content)
	}
	// child must appear
	if !strings.Contains(content, `path="child"`) {
		t.Errorf("child repo not found in members; content:\n%s", content)
	}
}

func TestScan_Idempotent_NarrativePreserved(t *testing.T) {
	root := t.TempDir()
	makeGitRepo(t, root, "repoA")

	opts := wiki.Options{Clock: fixedClock()}
	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("first Scan: %v", err)
	}

	// Inject narrative content OUTSIDE the wiki-scan block
	narrative := "\n## My notes\n\nSome important context about this realm.\n"
	content := readIndexMD(t, root)
	contentWithNarrative := content + narrative
	if err := os.WriteFile(indexMDPath(root), []byte(contentWithNarrative), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("second Scan: %v", err)
	}

	afterRescan := readIndexMD(t, root)

	// Narrative must be preserved byte-for-byte
	if !strings.Contains(afterRescan, narrative) {
		t.Errorf("narrative lost after re-scan\nbefore rescan had: %q\nafter rescan: %s", narrative, afterRescan)
	}

	if !strings.Contains(afterRescan, `<wiki-scan`) {
		t.Error("wiki-scan block missing after re-scan")
	}
}

func TestScan_LeavesLegacyContentAlone(t *testing.T) {
	root := t.TempDir()
	makeGitRepo(t, root, "repoA")
	writeFile(t, root, "wiki/repos/repoA.md", "# Old summary\n")
	legacy := "<wiki-scan>\n<repo path=\"repoA\" status=\"summarized\" summary=\"repos/repoA.md\"/>\n</wiki-scan>\n"
	writeFile(t, root, "wiki/index.md", legacy)

	members, err := wiki.Scan(root, wiki.Options{Clock: fixedClock()})
	if err != nil || len(members) != 1 || members[0].Status != "pending" {
		t.Fatalf("scan classified from legacy content: %v, %v", members, err)
	}
	if got := readFileContent(t, filepath.Join(root, "wiki", "index.md")); got != legacy {
		t.Fatalf("legacy index changed:\n%s", got)
	}
}

func TestScan_RefusesUnsafeRootIndex(t *testing.T) {
	for _, kind := range []string{"directory", "symlink", "dangling symlink"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			indexPath := indexMDPath(root)
			target := filepath.Join(t.TempDir(), "target.md")
			sentinel := "# Do not rewrite\n"
			switch kind {
			case "directory":
				if err := os.Mkdir(indexPath, 0o755); err != nil {
					t.Fatal(err)
				}
			default:
				if kind == "symlink" {
					writeFile(t, filepath.Dir(target), filepath.Base(target), sentinel)
				}
				if err := os.Symlink(target, indexPath); err != nil {
					t.Fatal(err)
				}
			}

			if _, err := wiki.Scan(root, wiki.Options{Clock: fixedClock()}); err == nil || !strings.Contains(err.Error(), indexPath) {
				t.Fatalf("expected an error naming the unsafe index, got %v", err)
			}
			switch kind {
			case "symlink":
				if got := readFileContent(t, target); got != sentinel {
					t.Fatalf("target of index symlink changed: %q", got)
				}
			case "dangling symlink":
				if _, err := os.Lstat(target); !os.IsNotExist(err) {
					t.Fatalf("created target of dangling index symlink: %v", err)
				}
			}
		})
	}
}

func TestScan_RefusesMalformedRootMarkers(t *testing.T) {
	for _, damaged := range []string{
		"<wiki-scan root=\"x\">\n",
		"<wiki-scan>\n## Not generated data\n</wiki-scan>\n",
		"<wiki-member-list>\n",
		"<wiki-buckets>\n",
		"<wiki-bucket-list>\n",
	} {
		t.Run(strings.TrimSpace(damaged), func(t *testing.T) {
			root := t.TempDir()
			content := "# Authored realm\n\n" + damaged + "\nDo not erase this prose.\n"
			writeFile(t, root, "index.md", content)
			if _, err := wiki.Scan(root, wiki.Options{Clock: fixedClock()}); err == nil {
				t.Fatal("malformed root markers were accepted")
			}
			if got := readIndexMD(t, root); got != content {
				t.Fatalf("damaged root index changed:\n%s", got)
			}
		})
	}
}

func TestScan_PreservesAuthoredRootIndex(t *testing.T) {
	root := t.TempDir()
	makeGitRepo(t, root, "repoA")
	authored := "---\ntitle: Our realm\n---\n\n# Authored realm\n\n" +
		"```markdown\n<wiki-scan>\n<repo path=\"example\" status=\"indexed\"/>\n</wiki-scan>\n```\n\n" +
		"Do not rewrite `index.md`."
	writeFile(t, root, "index.md", authored)
	writeFile(t, root, "wiki/ordinary.md", "Unrelated legacy page.\n")
	if _, err := wiki.Scan(root, wiki.Options{Clock: fixedClock()}); err != nil {
		t.Fatal(err)
	}
	if got := readIndexMD(t, root); !strings.HasPrefix(got, authored) || !strings.Contains(got, "- [repoA](repoA/)") {
		t.Fatalf("scan did not preserve existing prose or list the member:\n%s", got)
	}
	legacy, err := os.ReadDir(filepath.Join(root, "wiki"))
	if err != nil || len(legacy) != 1 || legacy[0].Name() != "ordinary.md" {
		t.Fatalf("scan changed ordinary legacy content: %v, %v", legacy, err)
	}
	members, err := wiki.ReadScanMembers(indexMDPath(root))
	if err != nil || len(members) != 1 || members[0].Path != "repoA" {
		t.Fatalf("parsed the fenced example rather than the actual baseline: %v, %v", members, err)
	}
}

func TestScan_NestedRepoFound(t *testing.T) {
	root := t.TempDir()
	// not-a-repo/deeply/repoC
	deepDir := filepath.Join(root, "not-a-repo", "deeply")
	if err := os.MkdirAll(deepDir, 0o755); err != nil {
		t.Fatal(err)
	}
	makeGitRepo(t, deepDir, "repoC")

	opts := wiki.Options{Clock: fixedClock()}
	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("Scan: %v", err)
	}

	content := readIndexMD(t, root)
	if !strings.Contains(content, "repoC") {
		t.Errorf("nested repo repoC not found; content:\n%s", content)
	}
}

func TestScan_WikiDirSkippedDuringWalk(t *testing.T) {
	root := t.TempDir()
	makeGitRepo(t, root, "repoA")

	makeGitRepo(t, root, "wiki")
	opts := wiki.Options{Clock: fixedClock()}
	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	content := readIndexMD(t, root)
	if strings.Contains(content, `path="wiki"`) {
		t.Errorf("wiki dir must not be counted as member; content:\n%s", content)
	}
}

func TestScan_StableSort(t *testing.T) {
	root := t.TempDir()
	// Create repos in non-alphabetical order
	for _, name := range []string{"zebra", "alpha", "mango"} {
		makeGitRepo(t, root, name)
	}

	opts := wiki.Options{Clock: fixedClock()}
	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("Scan: %v", err)
	}

	content := readIndexMD(t, root)
	alphaIdx := strings.Index(content, `path="alpha"`)
	mangoIdx := strings.Index(content, `path="mango"`)
	zebraIdx := strings.Index(content, `path="zebra"`)

	if alphaIdx == -1 || mangoIdx == -1 || zebraIdx == -1 {
		t.Fatalf("not all repos in content:\n%s", content)
	}
	if !(alphaIdx < mangoIdx && mangoIdx < zebraIdx) {
		t.Errorf("repos not in stable sorted order: alpha=%d mango=%d zebra=%d", alphaIdx, mangoIdx, zebraIdx)
	}
}

// TestScan_IndexedMemberHasSignalsAttribute asserts that a repo classified as
// "indexed" emits a non-empty signals= attribute pointing at the repo's
// .claude/project/signals.md. This is the <wiki-scan> block contract for
// indexed members.
func TestScan_IndexedMemberHasSignalsAttribute(t *testing.T) {
	root := t.TempDir()
	repoA := makeGitRepo(t, root, "repoA")
	writeSignals(t, repoA)

	opts := wiki.Options{Clock: fixedClock()}
	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("Scan: %v", err)
	}

	content := readIndexMD(t, root)

	// Find the <repo .../> line for repoA.
	var repoALine string
	for _, line := range strings.Split(content, "\n") {
		if strings.Contains(line, `path="repoA"`) {
			repoALine = line
			break
		}
	}
	if repoALine == "" {
		t.Fatalf("repoA tag not found; content:\n%s", content)
	}

	// Must be indexed.
	if !strings.Contains(repoALine, `status="indexed"`) {
		t.Errorf("repoA should be indexed; line: %s", repoALine)
	}

	// Must carry a non-empty signals= attribute pointing at signals.md.
	if !strings.Contains(repoALine, `signals="`) {
		t.Errorf("indexed repoA missing signals= attribute; line: %s", repoALine)
	}
	// Extract the attribute value and verify it names signals.md.
	sigStart := strings.Index(repoALine, `signals="`) + len(`signals="`)
	sigEnd := strings.Index(repoALine[sigStart:], `"`)
	if sigEnd == -1 {
		t.Fatalf("malformed signals= attribute; line: %s", repoALine)
	}
	signalsVal := repoALine[sigStart : sigStart+sigEnd]
	if signalsVal == "" {
		t.Errorf("signals= attribute is empty; line: %s", repoALine)
	}
	if !strings.HasSuffix(signalsVal, "signals.md") {
		t.Errorf("signals= attribute %q should end with signals.md; line: %s", signalsVal, repoALine)
	}
}

// TestScan_MembersSectionPresent verifies that scan writes a managed members list.
func TestScan_MembersSectionPresent(t *testing.T) {
	root := t.TempDir()
	repoA := makeGitRepo(t, root, "repoA")
	writeSignals(t, repoA)
	makeGitRepo(t, root, "repoB") // pending

	opts := wiki.Options{Clock: fixedClock()}
	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("Scan: %v", err)
	}

	content := readIndexMD(t, root)
	if !strings.Contains(content, "<wiki-member-list>") {
		t.Errorf("index.md missing <wiki-member-list> open tag:\n%s", content)
	}
	if !strings.Contains(content, "</wiki-member-list>") {
		t.Errorf("index.md missing </wiki-member-list> close tag:\n%s", content)
	}
	if !strings.Contains(content, "## Members") {
		t.Errorf("index.md missing ## Members heading:\n%s", content)
	}
	if strings.Contains(content, "<!-- wiki-members:start -->") || strings.Contains(content, "<!-- wiki-members:end -->") {
		t.Errorf("index.md must not carry legacy comment markers on a fresh scan:\n%s", content)
	}
}

func TestScan_MembersSectionLinksIndexed(t *testing.T) {
	root := t.TempDir()
	repoA := makeGitRepo(t, root, "repoA")
	writeSignals(t, repoA)

	opts := wiki.Options{Clock: fixedClock()}
	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("Scan: %v", err)
	}

	content := readIndexMD(t, root)
	if !strings.Contains(content, "- [repoA](repoA/.claude/project/signals.md)") {
		t.Errorf("indexed repoA missing realm-relative signals.md link:\n%s", content)
	}
	if !strings.Contains(content, "[repoA]") {
		t.Errorf("indexed repoA missing [repoA] link text:\n%s", content)
	}
}

func TestScan_MembersSectionLinksPending(t *testing.T) {
	root := t.TempDir()
	makeGitRepo(t, root, "repoB") // no signals → pending

	opts := wiki.Options{Clock: fixedClock()}
	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("Scan: %v", err)
	}

	content := readIndexMD(t, root)
	if !strings.Contains(content, "- [repoB](repoB/)") {
		t.Errorf("pending repoB missing realm-relative repo link:\n%s", content)
	}
	if !strings.Contains(content, "[repoB]") {
		t.Errorf("pending repoB missing [repoB] link text:\n%s", content)
	}
}

func TestScan_MembersSectionIdempotent(t *testing.T) {
	root := t.TempDir()
	makeGitRepo(t, root, "repoA")

	opts := wiki.Options{Clock: fixedClock()}
	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("first Scan: %v", err)
	}

	after1 := readIndexMD(t, root)

	// Inject narrative outside the managed region.
	narrative := "\n## My realm notes\n\nThis realm contains interesting projects.\n"
	if err := os.WriteFile(indexMDPath(root), []byte(after1+narrative), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("second Scan: %v", err)
	}

	after2 := readIndexMD(t, root)
	// Narrative must be preserved.
	if !strings.Contains(after2, narrative) {
		t.Errorf("narrative lost after re-scan:\n%s", after2)
	}
	// Members region must still be present.
	if !strings.Contains(after2, "<wiki-member-list>") {
		t.Errorf("Members region missing after re-scan:\n%s", after2)
	}
	// Members region must appear exactly once.
	if strings.Count(after2, "<wiki-member-list>") > 1 {
		t.Errorf("Members region duplicated after re-scan:\n%s", after2)
	}
}

func TestScan_MembersSectionDoesNotBreakNarrativePreservation(t *testing.T) {
	root := t.TempDir()
	makeGitRepo(t, root, "repoA")

	opts := wiki.Options{Clock: fixedClock()}
	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("first Scan: %v", err)
	}

	content := readIndexMD(t, root)
	existingNarrative := "\n## My notes\n\nSome important context about this realm.\n"
	contentWithNarrative := content + existingNarrative
	if err := os.WriteFile(indexMDPath(root), []byte(contentWithNarrative), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("second Scan: %v", err)
	}

	afterRescan := readIndexMD(t, root)
	if !strings.Contains(afterRescan, existingNarrative) {
		t.Errorf("narrative lost after re-scan:\n%s", afterRescan)
	}
}

func TestDeriveMemberDescription_FrontmatterDescription(t *testing.T) {
	dir := t.TempDir()
	summaryPath := filepath.Join(dir, "repos", "repoA.md")
	if err := os.MkdirAll(filepath.Dir(summaryPath), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\ndescription: Handles user authentication and token lifecycle\n---\n\n## Overview\n\nSome body text here.\n"
	if err := os.WriteFile(summaryPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	got := wiki.DeriveMemberDescription(summaryPath)
	want := "Handles user authentication and token lifecycle"
	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestDeriveMemberDescription_FirstBodySentence(t *testing.T) {
	dir := t.TempDir()
	summaryPath := filepath.Join(dir, "repos", "repoB.md")
	if err := os.MkdirAll(filepath.Dir(summaryPath), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "# repoB\n\n## Overview\n\nManages billing and subscription state for the SaaS platform.\n\n## Another section\n\nMore text.\n"
	if err := os.WriteFile(summaryPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	got := wiki.DeriveMemberDescription(summaryPath)
	want := "Manages billing and subscription state for the SaaS platform."
	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

// A link-only entry is valid per OKF §6, so no usable description is not an error.
func TestDeriveMemberDescription_NoMatch(t *testing.T) {
	dir := t.TempDir()
	summaryPath := filepath.Join(dir, "repos", "repoC.md")
	if err := os.MkdirAll(filepath.Dir(summaryPath), 0o755); err != nil {
		t.Fatal(err)
	}
	// Only headings, no prose sentence.
	content := "# repoC\n\n## Overview\n\n## Details\n\n"
	if err := os.WriteFile(summaryPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	got := wiki.DeriveMemberDescription(summaryPath)
	if got != "" {
		t.Errorf("expected empty string, got %q", got)
	}
}

func TestDeriveMemberDescription_MissingFile(t *testing.T) {
	got := wiki.DeriveMemberDescription("/nonexistent/path/that/does/not/exist.md")
	if got != "" {
		t.Errorf("expected empty string for missing file, got %q", got)
	}
}

func TestDeriveMemberDescription_SingleLine(t *testing.T) {
	dir := t.TempDir()
	summaryPath := filepath.Join(dir, "repos", "repoD.md")
	if err := os.MkdirAll(filepath.Dir(summaryPath), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\ndescription: \"Line one\\nLine two\"\n---\n\nBody text.\n"
	if err := os.WriteFile(summaryPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	got := wiki.DeriveMemberDescription(summaryPath)
	if strings.Contains(got, "\n") {
		t.Errorf("description must not contain newlines, got %q", got)
	}
}

func TestDeriveMemberDescription_LengthBound(t *testing.T) {
	dir := t.TempDir()
	summaryPath := filepath.Join(dir, "repos", "repoE.md")
	if err := os.MkdirAll(filepath.Dir(summaryPath), 0o755); err != nil {
		t.Fatal(err)
	}
	// A very long first sentence.
	longSentence := strings.Repeat("a", 200) + "."
	content := "# repoE\n\n## Overview\n\n" + longSentence + "\n"
	if err := os.WriteFile(summaryPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	got := wiki.DeriveMemberDescription(summaryPath)
	if n := utf8.RuneCountInString(got); n > 120 {
		t.Errorf("description must be <= 120 chars, got %d: %q", n, got)
	}
}

// A nav bar reads as prose to a naive scan; the " | " separator rules it out.
func TestDeriveMemberDescription_NavLineSkipped(t *testing.T) {
	dir := t.TempDir()
	summaryPath := filepath.Join(dir, "repos", "accept.md")
	if err := os.MkdirAll(filepath.Dir(summaryPath), 0o755); err != nil {
		t.Fatal(err)
	}
	// First non-heading body line is a nav bar — must be skipped.
	// Second non-heading body line is real prose.
	content := "# accept\n\n" +
		"Repo: [../../repos/accept/](../../repos/accept/) | Signal: [signals](../../repos/accept/.claude/project/signals.md)\n\n" +
		"Handles incoming HTTP requests and route dispatching for the API layer.\n"
	if err := os.WriteFile(summaryPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	got := wiki.DeriveMemberDescription(summaryPath)
	if strings.Contains(got, "](") {
		t.Errorf("result contains markdown link syntax '](': %q", got)
	}
	if strings.Contains(got, " | ") {
		t.Errorf("result contains nav separator ' | ': %q", got)
	}
	// The real prose line should be used instead.
	if !strings.Contains(got, "Handles incoming HTTP requests") {
		t.Errorf("expected prose line to be returned, got: %q", got)
	}
}

func TestDeriveMemberDescription_NavLineOnlyBody(t *testing.T) {
	dir := t.TempDir()
	summaryPath := filepath.Join(dir, "repos", "navonly.md")
	if err := os.MkdirAll(filepath.Dir(summaryPath), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "# navonly\n\n" +
		"Repo: [../../repos/navonly/](../../repos/navonly/) | Signal: [signals](./signals.md)\n"
	if err := os.WriteFile(summaryPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	got := wiki.DeriveMemberDescription(summaryPath)
	if got != "" {
		t.Errorf("expected empty string (link-only fallback) for nav-only body, got %q", got)
	}
}

// One inline link must not disqualify an otherwise clean prose line.
func TestDeriveMemberDescription_ProseWithInlineLink(t *testing.T) {
	dir := t.TempDir()
	summaryPath := filepath.Join(dir, "repos", "alpha.md")
	if err := os.MkdirAll(filepath.Dir(summaryPath), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "# alpha\n\n## Overview\n\nAlpha depends on [Beta](../beta/) for retry orchestration and circuit-breaking.\n"
	if err := os.WriteFile(summaryPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	got := wiki.DeriveMemberDescription(summaryPath)
	// Must not contain raw link syntax.
	if strings.Contains(got, "](") {
		t.Errorf("result contains markdown link syntax '](': %q", got)
	}
	if strings.Contains(got, " | ") {
		t.Errorf("result contains nav separator ' | ': %q", got)
	}
	// Visible link text must be included, URL must not.
	if !strings.Contains(got, "Beta") {
		t.Errorf("expected link visible text 'Beta' in result, got: %q", got)
	}
	if strings.Contains(got, "../beta/") {
		t.Errorf("result must not contain the raw URL '../beta/': %q", got)
	}
	// Must be non-empty (real prose survives).
	if got == "" {
		t.Error("expected non-empty result for prose line with one inline link")
	}
}

func TestDeriveMemberDescription_TableRowSkipped(t *testing.T) {
	dir := t.TempDir()
	summaryPath := filepath.Join(dir, "repos", "tablerow.md")
	if err := os.MkdirAll(filepath.Dir(summaryPath), 0o755); err != nil {
		t.Fatal(err)
	}
	// Table row first, then real prose.
	content := "# tablerow\n\n| Col A | Col B |\n|-------|-------|\n| val1  | val2  |\n\nReal prose description here.\n"
	if err := os.WriteFile(summaryPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	got := wiki.DeriveMemberDescription(summaryPath)
	if strings.Contains(got, "|") {
		t.Errorf("result must not contain table-row pipe '|', got: %q", got)
	}
	if !strings.Contains(got, "Real prose description") {
		t.Errorf("expected prose line after table to be returned, got: %q", got)
	}
}

func TestDeriveMemberDescription_ListItemSkipped(t *testing.T) {
	dir := t.TempDir()
	summaryPath := filepath.Join(dir, "repos", "listfirst.md")
	if err := os.MkdirAll(filepath.Dir(summaryPath), 0o755); err != nil {
		t.Fatal(err)
	}
	// List items first (all four kinds), then real prose.
	content := "# listfirst\n\n- item one\n* item two\n+ item three\n1. ordered item\n\nActual description sentence.\n"
	if err := os.WriteFile(summaryPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	got := wiki.DeriveMemberDescription(summaryPath)
	// Must not start with a list marker.
	if len(got) > 0 && (got[0] == '-' || got[0] == '*' || got[0] == '+') {
		t.Errorf("result must not be a list item, got: %q", got)
	}
	// Digits-followed-by-dot is also rejected.
	if strings.HasPrefix(got, "1.") {
		t.Errorf("result must not be an ordered list item, got: %q", got)
	}
	if !strings.Contains(got, "Actual description sentence") {
		t.Errorf("expected prose sentence after list items, got: %q", got)
	}
}

// writeWikiIndex creates the docs/wiki/index.md file in dir (new layout).
func writeWikiIndex(t *testing.T, dir string) {
	t.Helper()
	p := filepath.Join(dir, "docs", "wiki", "index.md")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("# wiki index\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScan_IndexedByNewLayout(t *testing.T) {
	root := t.TempDir()
	repoA := makeGitRepo(t, root, "repoA")
	writeWikiIndex(t, repoA) // new layout only — no old signals.md

	opts := wiki.Options{Clock: fixedClock()}
	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("Scan: %v", err)
	}

	content := readIndexMD(t, root)
	if !strings.Contains(content, `status="indexed"`) {
		t.Errorf("repoA with docs/wiki/index.md should be indexed; content:\n%s", content)
	}
}

func TestScan_IndexedByNewLayout_LinksToWikiIndex(t *testing.T) {
	root := t.TempDir()
	repoA := makeGitRepo(t, root, "repoA")
	writeWikiIndex(t, repoA)

	opts := wiki.Options{Clock: fixedClock()}
	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("Scan: %v", err)
	}

	content := readIndexMD(t, root)
	if !strings.Contains(content, "- [repoA](repoA/docs/wiki/index.md)") {
		t.Errorf("new-layout indexed repoA should link to repoA/docs/wiki/index.md; content:\n%s", content)
	}
}

func TestScan_IndexedByOldLayout_BackCompat(t *testing.T) {
	root := t.TempDir()
	repoA := makeGitRepo(t, root, "repoA")
	writeSignals(t, repoA) // old layout only — no docs/wiki/index.md

	opts := wiki.Options{Clock: fixedClock()}
	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("Scan: %v", err)
	}

	content := readIndexMD(t, root)
	if !strings.Contains(content, `status="indexed"`) {
		t.Errorf("repoA with .claude/project/signals.md should still be indexed; content:\n%s", content)
	}
	// The Members section must still link to the old signals.md path.
	if !strings.Contains(content, ".claude/project/signals.md") {
		t.Errorf("old-layout indexed repoA should still link to .claude/project/signals.md; content:\n%s", content)
	}
}

// The legacy router lives under the member's state root, which is .atomic once
// a repo has moved off .claude.
func TestScan_IndexedByLegacySignalsUnderStateRoot(t *testing.T) {
	root := t.TempDir()
	repoA := makeGitRepo(t, root, "repoA")
	p := filepath.Join(repoA, ".atomic", "project", "signals.md")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("# signals\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := wiki.Scan(root, wiki.Options{Clock: fixedClock()}); err != nil {
		t.Fatalf("Scan: %v", err)
	}

	content := readIndexMD(t, root)
	if !strings.Contains(content, `status="indexed"`) || !strings.Contains(content, ".atomic/project/signals.md") {
		t.Errorf("repoA with .atomic/project/signals.md should be indexed and linked; content:\n%s", content)
	}
}

// A member whose state root is ambiguous still holds its legacy router in one
// of the candidates; refusing to pick a root must not demote it to pending.
func TestScan_IndexedByLegacySignalsInAnAmbiguousMember(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".atomic"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".atomic", "config.toml"), []byte("[state]\ndir = \".state\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(config.SetHomeDirForTest(home))

	root := t.TempDir()
	repoA := makeGitRepo(t, root, "repoA")
	if err := os.MkdirAll(filepath.Join(repoA, ".atomic", "project"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeSignals(t, repoA)
	if _, ok := config.QuietStateDir(repoA); ok {
		t.Fatal("fixture must make the member's state root ambiguous")
	}

	if _, err := wiki.Scan(root, wiki.Options{Clock: fixedClock()}); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	content := readIndexMD(t, root)
	if !strings.Contains(content, `status="indexed"`) || !strings.Contains(content, ".claude/project/signals.md") {
		t.Errorf("ambiguous repoA with .claude/project/signals.md should be indexed; content:\n%s", content)
	}
}

// TestScan_NewLayoutPreferredOverOld verifies that when a member has BOTH
// docs/wiki/index.md and .claude/project/signals.md, the new layout wins
// and the link points to docs/wiki/index.md.
func TestScan_NewLayoutPreferredOverOld(t *testing.T) {
	root := t.TempDir()
	repoA := makeGitRepo(t, root, "repoA")
	writeWikiIndex(t, repoA) // new layout
	writeSignals(t, repoA)   // old layout also present

	opts := wiki.Options{Clock: fixedClock()}
	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("Scan: %v", err)
	}

	content := readIndexMD(t, root)
	if !strings.Contains(content, `status="indexed"`) {
		t.Errorf("repoA should be indexed; content:\n%s", content)
	}
	// New layout must win: link to docs/wiki/index.md, not .claude/project/signals.md.
	if !strings.Contains(content, "docs/wiki/index.md") {
		t.Errorf("new-layout should be preferred; expected docs/wiki/index.md link; content:\n%s", content)
	}
}

func TestScan_MigratesLocalLegacyBucketRegistrations(t *testing.T) {
	for _, registry := range []string{
		"<wiki-buckets declined=\"true\">\n</wiki-buckets>",
		"<wiki-buckets>\n<bucket name=\"research\" path=\"research\"/>\n</wiki-buckets>",
	} {
		t.Run(registry, func(t *testing.T) {
			root := t.TempDir()
			legacy := "# Historical realm\n\n" + registry + "\n\nLeave these notes here.\n"
			writeFile(t, root, "wiki/index.md", legacy)
			writeFile(t, root, "research/note.md", "# Note\n")
			const authored = "# Our realm\n\nKeep these notes here.\n"
			writeFile(t, root, "index.md", authored)

			for range 2 {
				if _, err := wiki.Scan(root, wiki.Options{Clock: fixedClock()}); err != nil {
					t.Fatal(err)
				}
				got := readIndexMD(t, root)
				if !strings.HasPrefix(got, authored) || strings.Count(got, registry) != 1 || strings.Contains(got, "Leave these notes here") {
					t.Fatalf("expected only the previous registration block to carry forward:\n%s", got)
				}
				if strings.Contains(registry, `name="research"`) && !strings.Contains(got, "- [research](research/index.md)") {
					t.Fatalf("realm-relative bucket listing missing:\n%s", got)
				}
				if got := readFileContent(t, filepath.Join(root, "wiki", "index.md")); got != legacy {
					t.Fatalf("legacy index changed:\n%s", got)
				}
			}
		})
	}
}

func TestLegacyBucketMigrationSkipsUnusableRecords(t *testing.T) {
	for _, command := range []string{"scan", "bucket add"} {
		t.Run(command, func(t *testing.T) {
			root := t.TempDir()
			target := t.TempDir()
			if err := os.Symlink(target, filepath.Join(root, "linked")); err != nil {
				t.Fatal(err)
			}
			const legacy = `<wiki-buckets>
<bucket name="research" path="research"/>
<bucket name="linked" path="linked"/>
<bucket name="notes" path="wiki/notes"/>
</wiki-buckets>
`
			writeFile(t, root, "wiki/index.md", legacy)
			if command == "scan" {
				if _, err := wiki.Scan(root, wiki.Options{Clock: fixedClock()}); err != nil {
					t.Fatal(err)
				}
			} else if code := wiki.WikiAction([]string{"bucket", "add", "notes"}, t.TempDir(), nil, root, &bytes.Buffer{}, wiki.ActionOptions{}); code != 0 {
				t.Fatalf("bucket add could not reuse an ineligible registration's name: exit %d", code)
			}
			got := readIndexMD(t, root)
			if !strings.Contains(got, `<bucket name="research" path="research"/>`) ||
				strings.Contains(got, `<bucket name="linked"`) || strings.Contains(got, `path="wiki/notes"`) {
				t.Errorf("expected only usable registrations in the root index:\n%s", got)
			}
			if original := readFileContent(t, filepath.Join(root, "wiki", "index.md")); original != legacy {
				t.Errorf("migration changed the legacy registry:\n%s", original)
			}
		})
	}
}

func TestScan_LegacyRegistryDoesNotOverrideRootAuthority(t *testing.T) {
	const registry = "<wiki-buckets>\n<bucket name=\"legacy\" path=\"legacy\"/>\n</wiki-buckets>\n"
	const authored = "# Our realm\n\n"
	for _, kind := range []string{"linked wiki", "linked index", "malformed registry", "malformed entry", "fenced example", "canonical registry", "prior scan", "bound realm"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			legacyDir := filepath.Join(root, "wiki")
			legacy := registry
			canonical := authored
			opts := wiki.ActionOptions{}
			switch kind {
			case "linked wiki", "linked index":
				backing := t.TempDir()
				writeFile(t, backing, "index.md", legacy)
				if kind == "linked wiki" {
					if err := os.Symlink(backing, legacyDir); err != nil {
						t.Fatal(err)
					}
				} else {
					if err := os.Mkdir(legacyDir, 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink(filepath.Join(backing, "index.md"), filepath.Join(legacyDir, "index.md")); err != nil {
						t.Fatal(err)
					}
				}
			default:
				switch kind {
				case "malformed registry":
					legacy = strings.TrimSuffix(legacy, "</wiki-buckets>\n")
				case "malformed entry":
					legacy = strings.ReplaceAll(legacy, ` path="legacy"`, "")
				case "fenced example":
					legacy = "```markdown\n" + legacy + "```\n"
				case "canonical registry":
					canonical += "<wiki-buckets declined=\"true\">\n</wiki-buckets>\n"
				case "prior scan":
					canonical += "<wiki-scan root=\"prior\" generated=\"2026-06-06\">\n</wiki-scan>\n"
				case "bound realm":
					writeFile(t, root, "private/note.md", "# Private note\n")
					opts.Buckets = func(string) (wiki.BucketView, error) {
						return wiki.BucketView{
							Bound:   true,
							Private: []wiki.BucketEntry{{Name: "private", Path: filepath.Join(root, "private")}},
						}, nil
					}
				}
				writeFile(t, root, "wiki/index.md", legacy)
			}
			writeFile(t, root, "index.md", canonical)
			if kind == "malformed registry" || kind == "malformed entry" {
				if _, err := wiki.Scan(root, wiki.Options{Clock: fixedClock()}); err == nil {
					t.Fatal("malformed legacy registry was accepted")
				}
				if got := readIndexMD(t, root); got != canonical {
					t.Fatalf("a failed migration changed the root index:\n%s", got)
				}
				if got := readFileContent(t, filepath.Join(legacyDir, "index.md")); got != legacy {
					t.Fatalf("a failed migration changed the legacy index:\n%s", got)
				}
				return
			}

			steering := func() ([]string, error) { return nil, nil }
			code := wiki.WikiAction([]string{"scan", "--root=" + root}, t.TempDir(), steering, root, &bytes.Buffer{}, opts)
			if code != 0 {
				t.Fatalf("scan returned %d", code)
			}
			got := readIndexMD(t, root)
			if !strings.HasPrefix(got, authored) || strings.Contains(got, `name="legacy"`) {
				t.Fatalf("legacy registrations unexpectedly used:\n%s", got)
			}
			if kind == "bound realm" && !strings.Contains(got, "- [private](private/index.md)") {
				t.Fatalf("bound bucket missing from the root listing:\n%s", got)
			}
			if got := readFileContent(t, filepath.Join(legacyDir, "index.md")); got != legacy {
				t.Fatalf("legacy index changed:\n%s", got)
			}
		})
	}
}

// TestScan_RebuildsBucketIndexesAndSurvivesBrokenBucket verifies that Scan
// rebuilds both the realm <wiki-bucket-list> region and each registered
// bucket's own <bucket-docs> region, and that an unpaired region in one
// bucket does not fail the scan or block a sibling bucket's rebuild.
func TestScan_RebuildsBucketIndexesAndSurvivesBrokenBucket(t *testing.T) {
	root := t.TempDir()
	makeGitRepo(t, root, "repoA")

	researchDir := filepath.Join(root, "research")
	if err := os.MkdirAll(researchDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(researchDir, "index.md"), []byte("---\ndescription: Research capture bucket\n---\n\n## Conventions\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(researchDir, "seo.md"), []byte("---\ntitle: SEO\n---\n\nBody.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	brokenDir := filepath.Join(root, "broken")
	if err := os.MkdirAll(brokenDir, 0o755); err != nil {
		t.Fatal(err)
	}
	brokenOriginal := "# broken\n\n<bucket-docs>\n\nstray content, no close tag\n"
	if err := os.WriteFile(filepath.Join(brokenDir, "index.md"), []byte(brokenOriginal), 0o644); err != nil {
		t.Fatal(err)
	}

	opts := wiki.Options{Clock: fixedClock()}

	// Create the root index before adding registrations.
	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("first Scan: %v", err)
	}

	// Register both buckets by hand via the same <wiki-buckets> block shape
	// the registry writes — the external test package has no access to the
	// unexported bucket-registry helpers.
	content := readIndexMD(t, root)
	content += "\n<wiki-buckets>\n" +
		fmt.Sprintf("<bucket name=%q path=%q/>\n", "research", researchDir) +
		fmt.Sprintf("<bucket name=%q path=%q/>\n", "broken", brokenDir) +
		"</wiki-buckets>\n"
	if err := os.WriteFile(indexMDPath(root), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	// Second scan must rebuild both index levels; the broken bucket's
	// unpaired region must not fail the scan.
	if _, err := wiki.Scan(root, opts); err != nil {
		t.Fatalf("second Scan must not fail on a broken bucket region: %v", err)
	}

	after := readIndexMD(t, root)
	if !strings.Contains(after, "<wiki-member-list>") {
		t.Errorf("root index.md missing <wiki-member-list> region:\n%s", after)
	}
	if !strings.Contains(after, "<wiki-bucket-list>") {
		t.Errorf("root index.md missing <wiki-bucket-list> region:\n%s", after)
	}
	if !strings.Contains(after, "- [research](research/index.md) - Research capture bucket") {
		t.Errorf("realm bucket list missing research entry:\n%s", after)
	}

	researchIndex, err := os.ReadFile(filepath.Join(researchDir, "index.md"))
	if err != nil {
		t.Fatalf("read research index.md: %v", err)
	}
	if !strings.Contains(string(researchIndex), "<bucket-docs>") || !strings.Contains(string(researchIndex), "[SEO](seo.md)") {
		t.Errorf("research bucket-docs region not rebuilt:\n%s", researchIndex)
	}

	brokenAfter, err := os.ReadFile(filepath.Join(brokenDir, "index.md"))
	if err != nil {
		t.Fatalf("read broken index.md: %v", err)
	}
	if string(brokenAfter) != brokenOriginal {
		t.Errorf("broken bucket index.md must be left untouched by the unpaired region\ngot:  %q\nwant: %q", brokenAfter, brokenOriginal)
	}
}
