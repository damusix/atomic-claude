package wiki

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// StaleResult codes mirror the signals stale convention.
const (
	StaleCodeFresh = 0
	StaleCodeStale = 1
	StaleCodeError = 2
)

// Stale writes one DRIFT line per member added, removed, or reclassified since
// the <wiki-scan> block, returning 0 / 1 drift / 2 error. Read-only.
func Stale(root string, out io.Writer) (int, error) {
	indexPath := RealmIndexPath(root)
	content, err := readRealmIndex(indexPath)
	if err != nil && !os.IsNotExist(err) {
		return StaleCodeError, fmt.Errorf("read index.md: %w", err)
	}
	block, err := findRealmBlock(content, "wiki-scan")
	if err != nil {
		return StaleCodeError, fmt.Errorf("%s: %w", indexPath, err)
	}
	if block.end == 0 {
		fmt.Fprintln(out, "DRIFT no realm index baseline")
		return StaleCodeStale, nil
	}
	recorded, err := parseScanBaseline(content[block.bodyStart:block.bodyEnd])
	if err != nil {
		return StaleCodeError, fmt.Errorf("%s: %w", indexPath, err)
	}

	current, warns, err := discoverMembers(root, filepath.Join(root, "wiki"))
	for _, w := range warns {
		fmt.Fprintf(os.Stderr, "atomic wiki stale: warning: %s\n", w)
	}
	if err != nil {
		return StaleCodeError, fmt.Errorf("discover members: %w", err)
	}

	classified := classifyMembers(root, current)
	currentByPath := make(map[string]struct{}, len(classified))
	for _, m := range classified {
		currentByPath[m.Path] = struct{}{}
	}

	var lines []string
	for path := range recorded {
		if _, ok := currentByPath[path]; !ok {
			lines = append(lines, fmt.Sprintf("DRIFT removed %s", path))
		}
	}

	for _, m := range classified {
		rec, inBlock := recorded[m.Path]
		if !inBlock {
			lines = append(lines, fmt.Sprintf("DRIFT added %s", m.Path))
			continue
		}
		if rec != m.Status {
			lines = append(lines, fmt.Sprintf("DRIFT status %s %s→%s", m.Path, rec, m.Status))
		}
	}

	sort.Strings(lines)
	for _, l := range lines {
		fmt.Fprintln(out, l)
	}

	if len(lines) > 0 {
		return StaleCodeStale, nil
	}
	return StaleCodeFresh, nil
}

func parseScanBaseline(body string) (map[string]string, error) {
	recorded := map[string]string{}
	for raw := range strings.Lines(body) {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		var path, status, signals, summary string
		if !recordAttrs(line, "repo", func(key, value string) bool {
			var field *string
			switch key {
			case "path":
				field = &path
			case "status":
				field = &status
			case "signals":
				field = &signals
			case "summary":
				field = &summary
			default:
				return false
			}
			if *field != "" || value == "" {
				return false
			}
			*field = value
			return true
		}) || !filepath.IsLocal(path) || path == "." ||
			(status != "indexed" && status != "pending" && status != "summarized") {
			return nil, fmt.Errorf("malformed <wiki-scan> entry: %q", line)
		}
		if _, duplicate := recorded[path]; duplicate {
			return nil, fmt.Errorf("duplicate <wiki-scan> member %q", path)
		}
		recorded[path] = status
	}
	return recorded, nil
}
