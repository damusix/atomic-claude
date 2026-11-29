// Package wiki discovers realm members and maintains their local index.
package wiki

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/damusix/atomic-claude/atomic/internal/config"
	"github.com/damusix/atomic-claude/atomic/internal/frontmatter"
)

// skipDirs mirrors the skip set in internal/signals/tree.go, plus .worktrees.
var skipDirs = map[string]bool{
	"node_modules": true,
	"dist":         true,
	"build":        true,
	"target":       true,
	"vendor":       true,
	".worktrees":   true,
	"tmp":          true,
	".git":         true,
}

// Options configures a Scan run.
type Options struct {
	// Clock returns the current time; nil means time.Now().UTC().
	Clock   func() time.Time
	buckets BucketView
}

func (o Options) clock() time.Time {
	if o.Clock != nil {
		return o.Clock()
	}
	return time.Now().UTC()
}

// Member represents a discovered git repository under the scan root.
type Member struct {
	// Path is the repo path relative to root, e.g. "repoA" or "not-a-repo/repoC".
	Path string
	// Status is one of "indexed", "pending", or "summarized".
	Status string
	// SignalsPath is the absolute router path when Status == "indexed":
	// docs/wiki/index.md, or the legacy <state-root>/project/signals.md.
	SignalsPath string
	// SummaryPath is the wiki-relative summary path when Status == "summarized".
	SummaryPath string
}

// Scan updates the local realm index and rebuilds its registered buckets.
func Scan(root string, opts Options) ([]Member, error) {
	indexPath := RealmIndexPath(root)
	existing, err := readRealmIndex(indexPath)
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("wiki scan: read index: %w", err)
	}
	scan, err := findRealmBlock(existing, "wiki-scan")
	if err != nil {
		return nil, fmt.Errorf("wiki scan: %s: %w", indexPath, err)
	}
	if scan.end != 0 {
		if _, err := parseScanBaseline(existing[scan.bodyStart:scan.bodyEnd]); err != nil {
			return nil, fmt.Errorf("wiki scan: %s: %w", indexPath, err)
		}
	}
	memberList, err := findRealmBlock(existing, "wiki-member-list")
	if err != nil {
		return nil, fmt.Errorf("wiki scan: %s: %w", indexPath, err)
	}
	bucketList, err := findRealmBlock(existing, "wiki-bucket-list")
	if err != nil {
		return nil, fmt.Errorf("wiki scan: %s: %w", indexPath, err)
	}
	registry, registryStart, err := bucketRegistryBlock(existing)
	if err != nil {
		return nil, fmt.Errorf("wiki scan: %s: %w", indexPath, err)
	}
	blocks := []realmIndexBlock{scan, memberList, bucketList, {start: registryStart, end: registryStart + len(registry)}}
	for i, a := range blocks {
		for _, b := range blocks[:i] {
			if a.end > 0 && b.end > 0 && a.start < b.end && b.start < a.end {
				return nil, fmt.Errorf("wiki scan: overlapping managed blocks in %s", indexPath)
			}
		}
	}

	entries := opts.buckets.entries()
	imported := ""
	if opts.buckets.Bound {
		entries = realmBucketEntries(root, entries)
	} else if registry == "" && scan.end == 0 {
		legacy, err := readLegacyRealmBucketRegistry(root)
		if err != nil {
			return nil, fmt.Errorf("wiki scan: %w", err)
		}
		imported, entries = usableLegacyBucketRegistry(root, legacy)
	} else {
		entries = realmBucketEntries(root, resolveBucketEntries(root, parseBucketEntries(registry)))
	}

	rawMembers, warns, err := discoverMembers(root, filepath.Join(root, "wiki"))
	for _, w := range warns {
		fmt.Fprintf(os.Stderr, "atomic wiki scan: warning: %s\n", w)
	}
	if err != nil {
		return nil, fmt.Errorf("wiki scan: discover: %w", err)
	}
	classified := classifyMembers(root, rawMembers)

	content := existing
	if content == "" {
		content = "## Realm overview\n\nUse this index to find member repos and capture buckets. Keep repository-specific documentation in the member repos.\n"
	}
	scanText := buildScanBlock(root, opts.clock().Format("2006-01-02"), classified)
	memberText := renderManagedRegion(managedRegion{tag: "wiki-member-list", content: buildMembersSection(root, classified)})
	if scan.end != 0 && memberList.start > scan.start {
		content = scan.replace(memberList.replace(content, memberText), scanText)
	} else {
		content = memberList.replace(scan.replace(content, scanText), memberText)
	}
	if imported != "" {
		content = ensureTrailingBlankLine(content) + imported + "\n"
	}
	if content != existing {
		if err := writeFileAtomic(indexPath, []byte(content)); err != nil {
			return nil, fmt.Errorf("wiki scan: write index: %w", err)
		}
	}

	_, rebuildErrs := rebuildBucketTrees(entries)
	if err := rebuildRealmBucketList(root, entries); err != nil {
		rebuildErrs = append(rebuildErrs, err)
	}
	reportTreeErrors("atomic wiki scan: bucket index rebuild", rebuildErrs)
	return classified, nil
}

func readRealmIndex(indexPath string) (string, error) {
	if _, err := regularWikiFile(indexPath); err != nil {
		return "", err
	}
	data, err := os.ReadFile(indexPath)
	return string(data), err
}

func readLegacyRealmBucketRegistry(root string) (string, error) {
	legacy := filepath.Join(root, "wiki")
	info, err := os.Lstat(legacy)
	if os.IsNotExist(err) || err == nil && !info.IsDir() {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if isMarkedRealmRoot(legacy) {
		return "", nil
	}
	indexPath := legacyRealmIndexPath(root)
	info, err = os.Lstat(indexPath)
	if os.IsNotExist(err) || err == nil && !info.Mode().IsRegular() {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(indexPath)
	if err != nil {
		return "", err
	}
	block, _, err := bucketRegistryBlock(string(data))
	if err != nil {
		return "", fmt.Errorf("%s: %w", indexPath, err)
	}
	return block, nil
}

func bucketRegistryBlock(content string) (string, int, error) {
	block, err := findRealmBlock(content, "wiki-buckets")
	if err != nil || block.end == 0 {
		return "", -1, err
	}
	for raw := range strings.Lines(content[block.bodyStart:block.bodyEnd]) {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if _, ok := parseBucketRecord(line); !ok {
			return "", -1, fmt.Errorf("malformed <wiki-buckets> entry: %q", line)
		}
	}
	return content[block.start:block.end], block.start, nil
}

type realmIndexBlock struct {
	start, bodyStart, bodyEnd, end int
}

func (b realmIndexBlock) replace(document, rendered string) string {
	if b.end == 0 {
		return ensureTrailingBlankLine(document) + rendered + "\n"
	}
	return document[:b.start] + rendered + document[b.end:]
}

// Match tag lines outside Markdown examples, retaining offsets to splice only the managed bytes.
func findRealmBlock(document, tag string) (realmIndexBlock, error) {
	open, close := "<"+tag, "</"+tag
	block := realmIndexBlock{start: -1}
	var fence string
	inComment := false
	next := 0
	for raw := range strings.Lines(document) {
		offset := next
		next += len(raw)
		if strings.HasPrefix(raw, "    ") || strings.HasPrefix(raw, "\t") {
			continue
		}
		line := strings.TrimSpace(raw)
		if inComment {
			inComment = !strings.Contains(line, "-->")
			continue
		}
		if fence != "" {
			if strings.HasPrefix(line, fence) && strings.Trim(line, fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(line, "<!--") {
			inComment = !strings.Contains(line, "-->")
			continue
		}
		if len(line) >= 3 && (strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~")) {
			run := len(line) - len(strings.TrimLeft(line, line[:1]))
			fence = line[:run]
			continue
		}

		switch {
		case isRealmMarker(line, open):
			if block.start != -1 || !validRealmOpening(tag, line[len(open):]) {
				return realmIndexBlock{}, fmt.Errorf("malformed <%s> opening tag", tag)
			}
			block.start, block.bodyStart = offset, next
		case isRealmMarker(line, close):
			if block.start == -1 || block.end != 0 || line != close+">" {
				return realmIndexBlock{}, fmt.Errorf("malformed </%s> closing tag", tag)
			}
			block.bodyEnd, block.end = offset, offset+len(strings.TrimRight(raw, "\r\n"))
		}
	}
	if block.start != -1 && block.end == 0 {
		return realmIndexBlock{}, fmt.Errorf("missing </%s>", tag)
	}
	return block, nil
}

func isRealmMarker(line, prefix string) bool {
	rest, ok := strings.CutPrefix(line, prefix)
	return ok && (rest == "" || strings.ContainsRune(" \t>/", rune(rest[0])))
}

func validRealmOpening(tag, rest string) bool {
	if rest == ">" {
		return true
	}
	attrs, ok := strings.CutSuffix(rest, ">")
	if !ok {
		return false
	}
	switch tag {
	case "wiki-scan":
		var root, date bool
		return realmAttrs(attrs, func(key, value string) bool {
			switch key {
			case "root":
				if !root {
					root = true
					return value != ""
				}
			case "generated":
				if !date {
					date = true
					return value != ""
				}
			}
			return false
		})
	case "wiki-buckets":
		var declined bool
		return realmAttrs(attrs, func(key, value string) bool {
			if declined || key != "declined" || value != "true" && value != "false" {
				return false
			}
			declined = true
			return true
		})
	}
	return false
}

func recordAttrs(line, tag string, set func(string, string) bool) bool {
	attrs, ok := strings.CutPrefix(line, "<"+tag)
	if !ok {
		return false
	}
	attrs, ok = strings.CutSuffix(attrs, "/>")
	return ok && realmAttrs(attrs, set)
}

func realmAttrs(attrs string, set func(string, string) bool) bool {
	for attrs != "" {
		trimmed := strings.TrimLeft(attrs, " \t")
		if len(trimmed) == len(attrs) {
			return false
		}
		if trimmed == "" {
			return true
		}
		key, rest, ok := strings.Cut(trimmed, "=")
		if !ok || !strings.HasPrefix(rest, `"`) {
			return false
		}
		token, err := strconv.QuotedPrefix(rest)
		if err != nil {
			return false
		}
		value, err := strconv.Unquote(token)
		if err != nil || !set(key, value) {
			return false
		}
		attrs = rest[len(token):]
	}
	return true
}

// extractBlockContent returns the content between <wiki-scan ...> and
// </wiki-scan>, or "" when the block is absent or malformed.
func extractBlockContent(content string) string {
	block, err := findRealmBlock(content, "wiki-scan")
	if err != nil || block.end == 0 {
		return ""
	}
	return content[block.bodyStart:block.bodyEnd]
}

// attrValue reads an attribute off a tag line: `<repo path="foo"/>`, "path" → "foo".
func attrValue(line, attr string) string {
	needle := attr + `="`
	idx := strings.Index(line, needle)
	if idx == -1 {
		return ""
	}
	start := idx + len(needle)
	end := strings.Index(line[start:], `"`)
	if end == -1 {
		return ""
	}
	return line[start : start+end]
}

// discoverMembers returns sorted root-relative repo paths under the [realm] repos
// roots, or all of root when unset, plus warnings. Root is never a member.
func discoverMembers(root, wikiDir string) ([]string, []string, error) {
	roots, warns := declaredRoots(root, wikiDir)
	if roots == nil {
		members, err := walkRoot(root, wikiDir)
		return members, warns, err
	}

	var members []string
	for _, r := range roots {
		found, err := walkForRepos(root, filepath.Join(root, filepath.FromSlash(r)), wikiDir)
		if err != nil {
			return nil, warns, err
		}
		members = append(members, found...)
	}
	sort.Strings(members)
	return slices.Compact(members), warns, nil
}

// declaredRoots expands [realm] repos into slash-separated roots to walk. nil
// means walk all of root; empty non-nil means no entry was usable.
func declaredRoots(root, wikiDir string) ([]string, []string) {
	cfgPath := config.RepoConfigPath(root)
	cfg, cfgWarns, err := config.LoadRepoConfig(cfgPath)
	if err != nil {
		return nil, []string{fmt.Sprintf("%v; ignoring [realm] repos and scanning all of %s", err, root)}
	}
	var warns []string
	for _, w := range cfgWarns {
		if strings.HasPrefix(w.Key, "realm.") {
			warns = append(warns, fmt.Sprintf("%s in %s", w.Message, cfgPath))
		}
	}
	if cfg.Realm.Repos == nil {
		return nil, warns
	}
	if len(cfg.Realm.Repos) == 0 {
		return nil, append(warns, fmt.Sprintf("[realm] repos is empty; scanning all of %s; list repo paths in %s or remove the key", root, cfgPath))
	}

	warn := func(entry, problem string) {
		warns = append(warns, fmt.Sprintf("[realm] repos entry %q %s (realm root %s); fix or remove it in %s", entry, problem, root, cfgPath))
	}

	wikiRel, _ := filepath.Rel(root, wikiDir)
	wikiRel = filepath.ToSlash(wikiRel)
	fsys := os.DirFS(root)
	var matched []string
	wholeRoot := false
	for _, entry := range cfg.Realm.Repos {
		if entry == "" {
			warn(entry, "is empty")
			continue
		}
		slashed := filepath.ToSlash(entry)
		clean := path.Clean(slashed)
		if path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") {
			warn(entry, "must stay inside the realm root")
			continue
		}
		// path.Clean drops a trailing "/", which doublestar needs to match directories only.
		if strings.HasSuffix(slashed, "/") && clean != "." {
			clean += "/"
		}
		hits, err := doublestar.Glob(fsys, clean, doublestar.WithNoFollow())
		if err != nil {
			warn(entry, "is not a valid pattern")
			continue
		}
		if len(hits) == 0 {
			warn(entry, "matches nothing")
			continue
		}
		dirs, problems, whole := classifyHits(root, wikiRel, hits, strings.ContainsAny(clean, "*?[{"))
		for _, p := range problems {
			warn(entry, p)
		}
		wholeRoot = wholeRoot || whole
		matched = append(matched, dirs...)
	}
	if wholeRoot {
		return nil, warns
	}

	sort.Strings(matched)
	roots := []string{}
	for _, r := range matched {
		if !slices.ContainsFunc(roots, func(outer string) bool { return outer == r || strings.HasPrefix(r, outer+"/") }) {
			roots = append(roots, r)
		}
	}
	return roots, warns
}

// classifyHits sorts one entry's glob hits into directory roots and at most one
// problem per kind (symlinks, unreadable, files). wholeRoot reports a "." hit.
func classifyHits(root, wikiRel string, hits []string, isPattern bool) (dirs, problems []string, wholeRoot bool) {
	var files, linked, unreadable []string
	var firstLink string
	var firstErr error
	for _, h := range hits {
		h = strings.TrimSuffix(h, "/")
		if h == "." {
			wholeRoot = true
			continue
		}
		if skippedRoot(h, wikiRel) {
			continue
		}
		link, info, err := firstSymlink(root, h)
		switch {
		case err != nil:
			if unreadable == nil {
				firstErr = err
			}
			unreadable = append(unreadable, h)
		case link != "":
			if linked == nil {
				firstLink = link
			}
			linked = append(linked, h)
		case !info.IsDir():
			files = append(files, h)
		default:
			dirs = append(dirs, h)
		}
	}
	switch {
	case len(linked) == 1 && linked[0] == firstLink:
		problems = append(problems, fmt.Sprintf("matches %s, which is a symbolic link; declare the real path inside the realm root", firstLink))
	case len(linked) == 1:
		problems = append(problems, fmt.Sprintf("matches %s, which passes through the symbolic link %s; declare the real path inside the realm root", linked[0], firstLink))
	case len(linked) > 1 && linked[0] == firstLink:
		problems = append(problems, fmt.Sprintf("matches %d paths through symbolic links (first: %s); declare the real path inside the realm root", len(linked), firstLink))
	case len(linked) > 1:
		problems = append(problems, fmt.Sprintf("matches %d paths through symbolic links (first: %s, through %s); declare the real path inside the realm root", len(linked), linked[0], firstLink))
	}
	switch {
	case len(unreadable) == 1:
		problems = append(problems, fmt.Sprintf("matches %s, which could not be read: %v", unreadable[0], firstErr))
	case len(unreadable) > 1:
		problems = append(problems, fmt.Sprintf("matches %d paths that could not be read (first: %s: %v)", len(unreadable), unreadable[0], firstErr))
	}
	if len(files) > 0 {
		problem := fmt.Sprintf("matches %s, which is not a directory", files[0])
		if len(files) > 1 {
			problem = fmt.Sprintf("matches %d files, not directories (first: %s)", len(files), files[0])
		}
		if isPattern {
			problem += `; end the pattern with "/" to match directories only`
		}
		problems = append(problems, problem)
	}
	return dirs, problems, wholeRoot
}

// firstSymlink returns the shortest prefix of the slash-separated rel that is a
// symbolic link, or "" and rel's own info when no segment is one.
func firstSymlink(root, rel string) (string, fs.FileInfo, error) {
	segs := strings.Split(rel, "/")
	var info fs.FileInfo
	for i := range segs {
		prefix := strings.Join(segs[:i+1], "/")
		var err error
		info, err = os.Lstat(filepath.Join(root, filepath.FromSlash(prefix)))
		if err != nil {
			return "", nil, err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return prefix, info, nil
		}
	}
	return "", info, nil
}

// skippedRoot reports whether a declared root is the wiki itself, under it, or
// inside a directory the whole-root walk would never enter.
func skippedRoot(rel, wikiRel string) bool {
	if rel == wikiRel || strings.HasPrefix(rel, wikiRel+"/") {
		return true
	}
	return slices.ContainsFunc(strings.Split(rel, "/"), func(seg string) bool { return skipDirs[seg] })
}

// walkRoot walks root's children for git repos, returning sorted relative paths.
func walkRoot(root, wikiDir string) ([]string, error) {
	var members []string

	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("read root dir: %w", err)
	}

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		base := e.Name()
		if skipDirs[base] {
			continue
		}
		absDir := filepath.Join(root, base)
		if absDir == wikiDir {
			continue
		}

		found, err := walkForRepos(root, absDir, wikiDir)
		if err != nil {
			return nil, err
		}
		members = append(members, found...)
	}

	sort.Strings(members)
	return members, nil
}

// walkForRepos returns dir as the sole member when it is a git repo, without
// recursing into it; otherwise it recurses into dir's children.
func walkForRepos(root, dir, wikiDir string) ([]string, error) {
	if isGitMember(dir) {
		rel, err := filepath.Rel(root, dir)
		if err != nil {
			return nil, err
		}
		return []string{rel}, nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		// An unreadable directory is skipped, never fatal to the walk.
		return nil, nil
	}

	var found []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		base := e.Name()
		if skipDirs[base] {
			continue
		}
		child := filepath.Join(dir, base)
		if child == wikiDir {
			continue
		}
		sub, err := walkForRepos(root, child, wikiDir)
		if err != nil {
			return nil, err
		}
		found = append(found, sub...)
	}
	return found, nil
}

// isGitMember reports whether dir has a .git entry, file or directory — the
// file form is a worktree, which counts.
func isGitMember(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, ".git"))
	return err == nil
}

func fileExists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func classifyMembers(root string, members []string) []Member {
	result := make([]Member, 0, len(members))
	for _, rel := range members {
		absRepo := filepath.Join(root, rel)
		if indexAbs := filepath.Join(absRepo, "docs", "wiki", "index.md"); fileExists(indexAbs) {
			result = append(result, Member{
				Path:        rel,
				Status:      "indexed",
				SignalsPath: indexAbs,
			})
			continue
		}
		if signalsAbs := legacySignals(absRepo); signalsAbs != "" {
			result = append(result, Member{
				Path:        rel,
				Status:      "indexed",
				SignalsPath: signalsAbs,
			})
			continue
		}

		result = append(result, Member{
			Path:   rel,
			Status: "pending",
		})
	}

	return result
}

// legacySignals returns the first project/signals.md under repo's state roots,
// or "".
func legacySignals(repo string) string {
	for _, root := range config.QuietStateRoots(repo) {
		if p := filepath.Join(root, "project", "signals.md"); fileExists(p) {
			return p
		}
	}
	return ""
}

func buildScanBlock(root, date string, members []Member) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "<wiki-scan root=%q generated=%q>\n", root, date)
	for _, m := range members {
		sb.WriteString(repoTag(m))
		sb.WriteString("\n")
	}
	sb.WriteString("</wiki-scan>")
	return sb.String()
}

func repoTag(m Member) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, `<repo path=%q status=%q`, m.Path, m.Status)
	if m.Status == "indexed" && m.SignalsPath != "" {
		fmt.Fprintf(&sb, ` signals=%q`, m.SignalsPath)
	}
	sb.WriteString("/>")
	return sb.String()
}

// DeriveMemberDescription reads a summary file and returns a one-line
// description for an OKF §6 Members listing: the frontmatter "description"
// key, else the first prose line of the body, else "" (link-only is valid per
// §6 SHOULD semantics). Always single-line and at most 120 characters; a cut
// lands at a word boundary and ends in "…". Unreadable files return "".
func DeriveMemberDescription(summaryFilePath string) string {
	data, err := os.ReadFile(summaryFilePath)
	if err != nil {
		return ""
	}

	meta, body, _ := frontmatter.Parse(string(data))
	return deriveDescriptionFrom(meta, body)
}

// deriveDescriptionFrom applies DeriveMemberDescription's ladder to
// already-parsed frontmatter and body, sparing callers that have read the file
// (bucketindex.go's readTopicMeta) a second read.
func deriveDescriptionFrom(meta map[string]any, body string) string {
	if meta != nil {
		if v, ok := meta["description"]; ok {
			if s, ok := v.(string); ok {
				s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
				return truncate(s, 120)
			}
		}
	}

	for _, raw := range strings.Split(body, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") ||
			strings.HasPrefix(line, ">") ||
			strings.HasPrefix(line, "<") ||
			strings.HasPrefix(line, "|") {
			continue
		}
		if isListItem(line) {
			continue
		}
		normalized := normalizeLine(line)
		// Reject nav rows and fragments too short to be a sentence.
		if strings.Contains(normalized, " | ") {
			continue
		}
		if letterCount(normalized) < 15 {
			continue
		}
		return truncate(normalized, 120)
	}
	return ""
}

// isListItem reports whether line is a markdown list item, ordered or not.
func isListItem(line string) bool {
	if len(line) == 0 {
		return false
	}
	switch line[0] {
	case '-', '*', '+':
		// A space must follow, else this is an em-dash or a horizontal rule.
		return len(line) == 1 || line[1] == ' '
	}
	i := 0
	for i < len(line) && line[i] >= '0' && line[i] <= '9' {
		i++
	}
	return i > 0 && i < len(line) && line[i] == '.' && (i+1 == len(line) || line[i+1] == ' ')
}

// normalizeLine reduces markdown inline syntax to plain text for prose
// detection: links to their visible text, inline code and emphasis unwrapped,
// whitespace runs collapsed.
func normalizeLine(line string) string {
	var sb strings.Builder
	i := 0
	for i < len(line) {
		if line[i] == '[' {
			closeText := strings.Index(line[i+1:], "]")
			if closeText >= 0 {
				afterClose := i + 1 + closeText + 1 // index of ']'+1
				if afterClose < len(line) && line[afterClose] == '(' {
					closeURL := strings.Index(line[afterClose+1:], ")")
					if closeURL >= 0 {
						sb.WriteString(line[i+1 : i+1+closeText])
						i = afterClose + 1 + closeURL + 1
						continue
					}
				}
			}
		}
		sb.WriteByte(line[i])
		i++
	}
	out := sb.String()

	out = stripDelimited(out, '`', '`')
	out = strings.ReplaceAll(out, "**", "")
	out = strings.ReplaceAll(out, "__", "")
	// Whatever * and _ survive the paired forms are single-char emphasis.
	out = strings.ReplaceAll(out, "*", "")
	out = strings.ReplaceAll(out, "_", "")

	fields := strings.Fields(out)
	return strings.Join(fields, " ")
}

// stripDelimited unwraps every open…close span, keeping the inner content.
func stripDelimited(s string, open, close byte) string {
	var sb strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == open {
			j := strings.IndexByte(s[i+1:], close)
			if j >= 0 {
				sb.WriteString(s[i+1 : i+1+j])
				i = i + 1 + j + 1
				continue
			}
		}
		sb.WriteByte(s[i])
		i++
	}
	return sb.String()
}

func letterCount(s string) int {
	n := 0
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
			n++
		}
	}
	return n
}

// truncate cuts s to at most n runes ending in "…", at a word boundary unless
// the first word alone overflows.
func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	cut := string(runes[:n-1])
	if runes[n-1] != ' ' {
		if i := strings.LastIndexByte(cut, ' '); i > 0 {
			cut = cut[:i]
		}
	}
	return strings.TrimRight(cut, " ") + "…"
}

func buildMembersSection(root string, members []Member) string {
	var sb strings.Builder
	sb.WriteString("## Members")
	if len(members) > 0 {
		sb.WriteString("\n")
	}
	for _, m := range members {
		target := filepath.ToSlash(m.Path) + "/"
		if m.SignalsPath != "" {
			if rel, err := filepath.Rel(root, m.SignalsPath); err == nil {
				target = filepath.ToSlash(rel)
			}
		}
		fmt.Fprintf(&sb, "\n- [%s](%s)", filepath.Base(m.Path), target)
	}
	return sb.String()
}
