package wiki

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/damusix/atomic-claude/atomic/internal/bundlespec"
)

const bucketsMarkerClose = "</wiki-buckets>"

const captureSurfacesHeading = "## Capture surfaces"

func spliceBucketEntry(document, block string, start int, name, path string) string {
	entry := fmt.Sprintf(`<bucket name=%q path=%q/>`, name, path)
	if block == "" {
		return ensureTrailingBlankLine(document) + "<wiki-buckets>\n" + entry + "\n" + bucketsMarkerClose + "\n"
	}
	openEnd := strings.IndexByte(block, '>') + 1
	closeStart := strings.LastIndex(block, bucketsMarkerClose)
	body := block[openEnd:closeStart]
	if !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	open := strings.ReplaceAll(block[:openEnd], ` declined="true"`, "")
	updated := open + body + entry + "\n" + block[closeStart:]
	if start < 0 {
		return ensureTrailingBlankLine(document) + updated + "\n"
	}
	return document[:start] + updated + document[start+len(block):]
}

func readRealmBucketRegistry(root string) (document, block string, start int, err error) {
	indexPath := RealmIndexPath(root)
	document, err = readRealmIndex(indexPath)
	if err != nil && !os.IsNotExist(err) {
		return "", "", -1, err
	}
	block, start, err = bucketRegistryBlock(document)
	if err != nil {
		return "", "", -1, fmt.Errorf("read %s: %w", indexPath, err)
	}
	if block == "" {
		scan, err := findRealmBlock(document, "wiki-scan")
		if err != nil {
			return "", "", -1, fmt.Errorf("read %s: %w", indexPath, err)
		}
		if scan.end == 0 {
			block, err = readLegacyRealmBucketRegistry(root)
			return document, block, start, err
		}
	}
	return document, block, start, err
}

// ReadRealmBucketEntries returns local registrations with resolved paths.
// Before the first scan, it can read an existing, unlinked legacy registry.
func ReadRealmBucketEntries(root string) ([]BucketEntry, error) {
	_, block, start, err := readRealmBucketRegistry(root)
	if err != nil {
		return nil, err
	}
	if block != "" && start < 0 {
		_, entries := usableLegacyBucketRegistry(root, block)
		return entries, nil
	}
	return realmBucketEntries(root, resolveBucketEntries(root, parseBucketEntries(block))), nil
}

// ReadRawRealmBucketEntries retains paths as written and identifies a legacy source.
func ReadRawRealmBucketEntries(root string) (entries []BucketEntry, legacy bool, err error) {
	_, block, start, err := readRealmBucketRegistry(root)
	if err != nil {
		return nil, false, err
	}
	legacy = block != "" && start < 0
	if legacy {
		block, _ = usableLegacyBucketRegistry(root, block)
	}
	return parseBucketEntries(block), legacy, nil
}

// ReadBucketEntries reads the registrations in the given index without resolving paths.
func ReadBucketEntries(indexPath string) ([]BucketEntry, error) {
	data, err := os.ReadFile(indexPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("bucket registry: read %s: %w", indexPath, err)
	}
	block, _, err := bucketRegistryBlock(string(data))
	if err != nil {
		return nil, fmt.Errorf("bucket registry: read %s: %w", indexPath, err)
	}
	return parseBucketEntries(block), nil
}

// BucketEntry is one parsed <bucket> tag. Exported for consumers such as
// atomic serve's nav tree.
type BucketEntry struct {
	Name string
	Path string
}

// BucketView holds the private and verified linked bucket paths of a bound realm.
type BucketView struct {
	Bound      bool
	Private    []BucketEntry
	Shared     []BucketEntry
	SharedWiki bool
}

func (v BucketView) entries() []BucketEntry {
	if len(v.Private) == 0 {
		return v.Shared
	}
	if len(v.Shared) == 0 {
		return v.Private
	}
	entries := make([]BucketEntry, 0, len(v.Private)+len(v.Shared))
	entries = append(entries, v.Private...)
	return append(entries, v.Shared...)
}

func resolveBucketEntries(root string, entries []BucketEntry) []BucketEntry {
	resolved := entries[:0]
	for _, e := range entries {
		path := resolveBucketPath(root, e.Path)
		if path == "" {
			continue
		}
		e.Path = path
		resolved = append(resolved, e)
	}
	return resolved
}

func resolveBucketPath(root, stored string) string {
	bucket := filepath.FromSlash(stored)
	if !filepath.IsAbs(bucket) {
		if !filepath.IsLocal(bucket) {
			return ""
		}
		bucket = filepath.Join(root, bucket)
	}
	if IsUnder(bucket, root) {
		rel, err := filepath.Rel(root, bucket)
		if err != nil {
			return ""
		}
		link, info, err := firstSymlink(root, filepath.ToSlash(rel))
		if link != "" || err != nil && !os.IsNotExist(err) || info != nil && !info.IsDir() {
			return ""
		}
	}
	return bucket
}

func overlapsLegacyWiki(bucket, legacy, target string) bool {
	if IsUnder(bucket, legacy) || IsUnder(legacy, bucket) {
		return true
	}
	if target == "" {
		return false
	}
	physical, err := filepath.EvalSymlinks(bucket)
	return err == nil && (IsUnder(physical, target) || IsUnder(target, physical))
}

func usableLegacyBucketRegistry(root, block string) (string, []BucketEntry) {
	if block == "" {
		return "", nil
	}
	legacy := filepath.Join(root, "wiki")
	target, _ := filepath.EvalSymlinks(legacy)
	offset := strings.IndexByte(block, '\n') + 1
	end := strings.LastIndex(block, bucketsMarkerClose)
	var kept strings.Builder
	var entries []BucketEntry
	previous := 0
	for raw := range strings.SplitAfterSeq(block[offset:end], "\n") {
		start := offset
		offset += len(raw)
		entry, ok := parseBucketRecord(strings.TrimSpace(raw))
		if !ok {
			continue
		}
		entry.Path = resolveBucketPath(root, entry.Path)
		if validateBucketName(entry.Name) != nil || entry.Path == "" || overlapsLegacyWiki(entry.Path, legacy, target) {
			kept.WriteString(block[previous:start])
			previous = offset
			continue
		}
		entries = append(entries, entry)
	}
	if previous == 0 {
		return block, entries
	}
	kept.WriteString(block[previous:])
	return kept.String(), entries
}

func realmBucketEntries(root string, entries []BucketEntry) []BucketEntry {
	if len(entries) == 0 {
		return entries
	}
	legacy := filepath.Join(root, "wiki")
	legacyTarget, _ := filepath.EvalSymlinks(legacy)
	var filtered []BucketEntry
	for i, e := range entries {
		excluded := overlapsLegacyWiki(e.Path, legacy, legacyTarget)
		if excluded && filtered == nil {
			filtered = make([]BucketEntry, i, len(entries)-1)
			copy(filtered, entries[:i])
		}
		if !excluded && filtered != nil {
			filtered = append(filtered, e)
		}
	}
	if filtered == nil {
		return entries
	}
	return filtered
}

func parseBucketEntries(block string) []BucketEntry {
	if block == "" {
		return nil
	}
	body := block[strings.IndexByte(block, '>')+1 : strings.LastIndex(block, bucketsMarkerClose)]
	var entries []BucketEntry
	for raw := range strings.Lines(body) {
		if entry, ok := parseBucketRecord(strings.TrimSpace(raw)); ok {
			entries = append(entries, entry)
		}
	}
	return entries
}

func parseBucketRecord(line string) (BucketEntry, bool) {
	var entry BucketEntry
	ok := recordAttrs(line, "bucket", func(key, value string) bool {
		switch key {
		case "name":
			if entry.Name == "" {
				entry.Name = value
				return value != ""
			}
		case "path":
			if entry.Path == "" {
				entry.Path = value
				return value != ""
			}
		}
		return false
	})
	return entry, ok && entry.Name != "" && entry.Path != ""
}

// findCaptureSurfacesHeading matches only at a line start, so the heading text
// inside a paragraph, backtick span, or code fence cannot false-match.
func findCaptureSurfacesHeading(content string) int {
	if strings.HasPrefix(content, captureSurfacesHeading+"\n") ||
		content == captureSurfacesHeading {
		return 0
	}
	needle := "\n" + captureSurfacesHeading
	idx := strings.Index(content, needle)
	if idx == -1 {
		return -1
	}
	return idx + 1 // skip the anchoring newline
}

// captureSurfacesFile picks the file already holding the section, else a
// CLAUDE.md that does not import AGENTS.md, else the file mode makes Claude load.
func captureSurfacesFile(root string, mode bundlespec.SteeringMode) string {
	steering := bundlespec.ScopeSteering
	agents := filepath.Join(root, steering.Source)
	for _, path := range []string{agents, filepath.Join(root, steering.ClaudeTarget), filepath.Join(root, strings.ToLower(steering.ClaudeTarget))} {
		if data, err := os.ReadFile(path); err == nil && findCaptureSurfacesHeading(string(data)) != -1 {
			return path
		}
	}
	if loader := steering.LoaderWithoutImport(root); loader != "" {
		return loader
	}
	return filepath.Join(root, steering.GuidanceFile(mode))
}

// writeCaptureSurfacesSection adds the bucket's bullet to the section in path,
// creating file or section when absent; other bytes survive unchanged.
func writeCaptureSurfacesSection(path, name, absPath string) error {
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("capture surfaces: read %s: %w", path, err)
	}

	bullet := fmt.Sprintf("- `%s` <!-- describe what this bucket is for -->", filepath.Join(absPath, "index.md"))

	var newContent string
	if os.IsNotExist(err) || len(data) == 0 {
		newContent = captureSurfacesHeading + "\n\n" + bullet + "\n"
	} else {
		content := string(data)
		idx := findCaptureSurfacesHeading(content)
		if idx == -1 {
			// EOF-append only, so nothing lands inside an existing <...> block.
			if !strings.HasSuffix(content, "\n") {
				content += "\n"
			}
			newContent = content + "\n" + captureSurfacesHeading + "\n\n" + bullet + "\n"
		} else {
			// The section ends at the next line-anchored ## heading, or EOF.
			// Searching "\n## " rather than "## " makes it structurally
			// impossible to match our own heading at offset 0 of after.
			after := content[idx+len(captureSurfacesHeading):]
			nextH2 := strings.Index(after, "\n## ")
			var insertPos int
			if nextH2 == -1 {
				insertPos = len(content)
			} else {
				insertPos = idx + len(captureSurfacesHeading) + nextH2
			}
			before := strings.TrimRight(content[:insertPos], "\n")
			afterInsert := content[insertPos:]
			// A bullet written before buckets were indexed per folder names the
			// bare folder; it still counts as this bucket's entry.
			section := content[idx:insertPos]
			if strings.Contains(section, "`"+absPath+"`") || strings.Contains(section, "`"+filepath.Join(absPath, "index.md")+"`") {
				return nil
			}
			newContent = before + "\n" + bullet + "\n" + afterInsert
		}
	}

	return writeFileAtomic(path, []byte(newContent))
}

// createBucketIndexStub writes <bucketDir>/index.md, or nothing when one
// already exists. The stub includes an empty `<bucket-docs>` region so the
// first RebuildBucketTree fills a well-formed region in place instead of
// appending one at EOF.
func createBucketIndexStub(bucketDir, name string) error {
	indexPath := fmt.Sprintf("%s/index.md", bucketDir)
	if _, err := os.Lstat(indexPath); err == nil {
		return nil
	}

	var sb strings.Builder
	sb.WriteString("---\n")
	fmt.Fprintf(&sb, "title: %s\n", name)
	sb.WriteString("type: Bucket\n")
	sb.WriteString("description: <Describe what this bucket is for>\n")
	sb.WriteString("---\n\n")
	fmt.Fprintf(&sb, "# %s\n\n", name)
	sb.WriteString("<!-- Describe what this bucket is for -->\n\n")
	sb.WriteString("## Conventions\n\n")
	sb.WriteString("<!-- Add conventions for files in this bucket -->\n\n")
	sb.WriteString("<!-- Stages: list each numbered stage folder this bucket's items use, starting with 01_raw/, and what that stage's output looks like -->\n\n")
	sb.WriteString(renderManagedRegion(managedRegion{tag: "bucket-docs"}))
	sb.WriteString("\n")

	return writeFileAtomic(indexPath, []byte(sb.String()))
}
