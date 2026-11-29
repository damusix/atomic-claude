package wiki

import (
	"path/filepath"
	"strings"

	"github.com/damusix/atomic-claude/atomic/internal/config"
)

// RealmLocation is a realm found for a directory and its canonical index.
type RealmLocation struct {
	Root      string
	IndexPath string
	Source    config.ScopeSource
}

// RealmIndexPath returns the canonical machine-local index for a realm.
func RealmIndexPath(root string) string {
	return filepath.Join(root, "index.md")
}

func legacyRealmIndexPath(root string) string {
	return filepath.Join(root, "wiki", "index.md")
}

// RealmRootFromIndexPath interprets an absolute registry entry, including the
// legacy wiki/index.md spelling. Neither index file needs to exist.
func RealmRootFromIndexPath(indexPath string) (string, bool) {
	indexPath, ok := entryPath(indexPath)
	if !ok || filepath.Base(indexPath) != "index.md" {
		return "", false
	}
	root := filepath.Dir(indexPath)
	if filepath.Base(root) == "wiki" && !isMarkedRealmRoot(root) {
		root = filepath.Dir(root)
	}
	return root, true
}

func isMarkedRealmRoot(dir string) bool {
	root, found := config.FindScopeRoot(dir, "realm")
	absolute, err := filepath.Abs(dir)
	return err == nil && found && root == absolute
}

// FindRealm prefers the nearest scope="realm" marker above dir, falling back
// to the wiki registry (see RegisteredIndexPaths for claudeMDPath).
func FindRealm(dir, claudeMDPath string) (RealmLocation, bool, error) {
	if root, found := config.FindScopeRoot(dir, "realm"); found {
		return RealmLocation{
			Root:      root,
			IndexPath: RealmIndexPath(root),
			Source:    config.ScopeSourceMarker,
		}, true, nil
	}

	indexPaths, err := RegisteredIndexPaths(claudeMDPath)
	if err != nil {
		return RealmLocation{}, false, err
	}
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	for _, indexPath := range indexPaths {
		root, ok := RealmRootFromIndexPath(indexPath)
		if ok && IsUnder(dir, root) {
			return RealmLocation{
				Root:      root,
				IndexPath: RealmIndexPath(root),
				Source:    config.ScopeSourceRegistry,
			}, true, nil
		}
	}
	return RealmLocation{}, false, nil
}

// IsUnder compares normalized path prefixes; it does not resolve symlinks.
func IsUnder(child, parent string) bool {
	child = filepath.Clean(child)
	parent = filepath.Clean(parent)
	if child == parent {
		return true
	}
	return strings.HasPrefix(child, parent+string(filepath.Separator))
}
