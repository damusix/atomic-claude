// Nav tree data behind /api/nav: five realm-scope groups with drift badges on
// repos, or the repo-scope docs tree plus a Code placeholder.
package serve

import (
	"io/fs"
	"net/http"
	"path/filepath"
	"sort"
	"strings"

	"github.com/damusix/atomic-claude/atomic/internal/wiki"
)

// StalenessFn computes the drifted-member set that badges nav nodes.
// Implementations must be read-only.
type StalenessFn func(realmRoot, wikiIndexPath string) (staleMembers map[string]bool)

// NavOptions configures the nav tree. Exported so tests can construct it.
type NavOptions struct {
	// RealmRoot is the root directory being served.
	RealmRoot string

	// IsRealmScope false means repo/member scope: render the docs file tree.
	IsRealmScope bool

	// WikiIndexPath defaults to the realm root index.
	WikiIndexPath string

	// StaleMembers is pre-computed and overridden by StalenessFn when both
	// are set. Deprecated: prefer StalenessFn.
	StaleMembers map[string]bool

	// StalenessFn nil takes computeStaleness; tests inject a stub to avoid
	// disk I/O.
	StalenessFn StalenessFn

	// Store backs the repo-scope file list, shared with the page, rail, and
	// graph handlers so one walk serves them all. Realm-scope nav reads the
	// wiki index instead. A nil Store gets a private one rooted at RealmRoot.
	Store *snapshotStore
}

// sseLiveParam marks a nav refetch triggered by the live-reload stream, so the
// handler can skip the realm-walking staleness check on every refresh. An
// ordinary navigation still runs it.
const sseLiveParam = "live"

// isSSETriggered reports whether r carries the SSE-triggered nav marker.
func isSSETriggered(r *http.Request) bool {
	return r.URL.Query().Get(sseLiveParam) != ""
}

// memberLinkRel keeps a scan's router link within the member it describes.
func (scope documentScope) memberLinkRel(prefix string, m wiki.Member) string {
	if m.SignalsPath != "" {
		if rel, ok := scope.relative(m.SignalsPath); ok && strings.HasPrefix(rel, prefix+"/") {
			if _, ok := scope.resolve(rel); ok {
				return rel
			}
		}
	}
	repoIndex := prefix + "/docs/wiki/index.md"
	if _, ok := scope.resolve(repoIndex); ok {
		return repoIndex
	}
	return prefix + "/"
}

// navFolderNode is one directory in the nav tree. childOrder exists to keep
// traversal deterministic, which the map alone cannot.
type navFolderNode struct {
	name       string
	childOrder []string
	children   map[string]*navFolderNode
	files      []string
}

// buildNavFolderTree builds the tree from slash-separated relative paths.
func buildNavFolderTree(paths []string) *navFolderNode {
	root := &navFolderNode{children: make(map[string]*navFolderNode)}
	for _, rel := range paths {
		parts := strings.Split(rel, "/")
		node := root
		for i, part := range parts {
			if i == len(parts)-1 {
				node.files = append(node.files, rel)
			} else {
				if _, ok := node.children[part]; !ok {
					node.children[part] = &navFolderNode{
						name:     part,
						children: make(map[string]*navFolderNode),
					}
					node.childOrder = append(node.childOrder, part)
				}
				node = node.children[part]
			}
		}
	}
	return root
}

func (scope documentScope) navMarkdownFiles(dirRel string, recursive bool) []string {
	var files []string
	_ = scope.walk(dirRel, func(rel, _ string, d fs.DirEntry) error {
		if rel == dirRel {
			return nil
		}
		if d.IsDir() {
			if !recursive {
				return fs.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), ".md") && !hiddenFile(d.Name()) {
			files = append(files, strings.TrimPrefix(rel, dirRel+"/"))
		}
		return nil
	})
	sort.Strings(files)
	return files
}

func stripMDExt(name string) string {
	return strings.TrimSuffix(name, ".md")
}

// navNodeJSON is one node in the /api/nav tree: folders carry Children, leaves
// carry RelPath, and omitempty keeps the unused half out of the payload.
type navNodeJSON struct {
	Label    string        `json:"label"`
	RelPath  string        `json:"relpath,omitempty"`
	Stale    bool          `json:"stale,omitempty"`
	Children []navNodeJSON `json:"children,omitempty"`
}

// navGroupJSON is one top-level group ("Realm", "Repos", "Docs", ...).
type navGroupJSON struct {
	Name  string        `json:"name"`
	Items []navNodeJSON `json:"items"`
}

// buildRealmNavGroupsJSON builds the five realm-scope nav groups.
func buildRealmNavGroupsJSON(opts NavOptions) []navGroupJSON {
	scope := (documentSource{root: opts.RealmRoot, realm: true}).load()
	groups := make([]navGroupJSON, 0, 5)

	realmItems := []navNodeJSON{}
	if index, ok := scope.documentPath(scope.indexRel); ok {
		if index.info.Mode().IsRegular() {
			realmItems = append(realmItems, navNodeJSON{Label: "index", RelPath: scope.indexRel})
		}
		index.parent.Close()
	}
	members := scope.readRealmMembers(opts.WikiIndexPath)
	groups = append(groups, navGroupJSON{Name: "Realm", Items: realmItems})

	// A member with nothing to expand stays a flat leaf rather than a folder
	// holding only its own index.
	repoItems := make([]navNodeJSON, 0, len(members))
	for _, m := range members {
		prefix, ok := scope.memberPrefix(m.Path, !scope.bound)
		if !ok {
			continue
		}
		name := filepath.Base(prefix)
		stale := opts.StaleMembers[m.Path]
		landing := scope.memberLinkRel(prefix, m)

		children := []navNodeJSON{{Label: "index", RelPath: landing}}
		memberDocsRel := prefix + "/docs"
		if docsFiles := scope.navMarkdownFiles(memberDocsRel, true); len(docsFiles) > 0 {
			children = append(children, navNodeJSON{
				Label:    "docs",
				Children: folderTreeToJSON(memberDocsRel, docsFiles),
			})
		}
		wikiRepoRel := "wiki/repos/" + name
		if wikiFiles := scope.navMarkdownFiles(wikiRepoRel, true); len(wikiFiles) > 0 {
			children = append(children, navNodeJSON{
				Label:    "wiki",
				Children: folderTreeToJSON(wikiRepoRel, wikiFiles),
			})
		}

		if len(children) == 1 {
			repoItems = append(repoItems, navNodeJSON{Label: name, RelPath: landing, Stale: stale})
			continue
		}
		repoItems = append(repoItems, navNodeJSON{Label: name, Stale: stale, Children: children})
	}
	groups = append(groups, navGroupJSON{Name: "Repos", Items: repoItems})

	concerns := scope.navMarkdownFiles("wiki/concerns", false)
	concernItems := make([]navNodeJSON, 0, len(concerns))
	for _, name := range concerns {
		concernItems = append(concernItems, navNodeJSON{Label: stripMDExt(name), RelPath: "wiki/concerns/" + name})
	}
	groups = append(groups, navGroupJSON{Name: "Concerns", Items: concernItems})

	var buckets []wiki.BucketEntry
	if scope.bound {
		buckets = scope.buckets()
	} else {
		buckets, _ = wiki.ReadRealmBucketEntries(opts.RealmRoot)
	}
	bucketItems := make([]navNodeJSON, 0, len(buckets))
	for _, b := range buckets {
		prefix, ok := scope.relative(b.Path)
		if !ok || prefix == "." || scope.protected(prefix) {
			continue
		}
		files := scope.navMarkdownFiles(prefix, true)
		bucketItems = append(bucketItems, navNodeJSON{
			Label:    b.Name,
			Children: folderTreeToJSON(prefix, files),
		})
	}
	groups = append(groups, navGroupJSON{Name: "Buckets", Items: bucketItems})

	// RelPath here is a route, not a page: the client recognises "external" as
	// its own screen rather than a markdown path.
	groups = append(groups, navGroupJSON{
		Name:  "External",
		Items: []navNodeJSON{{Label: "External links registry", RelPath: "external"}},
	})

	return groups
}

// buildRepoNavGroupsJSON builds the repo-scope docs tree from the snapshot's
// root-relative .md file list.
func buildRepoNavGroupsJSON(navPaths []string) []navGroupJSON {
	var topMDs []string
	var docsFiles []string
	for _, p := range navPaths {
		if !strings.Contains(p, "/") {
			topMDs = append(topMDs, p)
			continue
		}
		if rest, ok := strings.CutPrefix(p, "docs/"); ok {
			docsFiles = append(docsFiles, rest)
		}
	}

	items := make([]navNodeJSON, 0, len(topMDs)+len(docsFiles))
	for _, name := range topMDs {
		items = append(items, navNodeJSON{Label: stripMDExt(name), RelPath: name})
	}
	items = append(items, folderTreeToJSON("docs", docsFiles)...)

	return []navGroupJSON{
		{Name: "Docs", Items: items},
		{Name: "Code", Items: nil},
	}
}

// folderTreeToJSON flattens top-level files and nests subdirectories.
func folderTreeToJSON(basePrefix string, files []string) []navNodeJSON {
	root := buildNavFolderTree(files)
	items := make([]navNodeJSON, 0, len(root.files)+len(root.childOrder))
	for _, rel := range root.files {
		items = append(items, navNodeJSON{Label: stripMDExt(filepath.Base(rel)), RelPath: basePrefix + "/" + rel})
	}
	for _, dirName := range root.childOrder {
		items = append(items, folderNodeToJSON(root.children[dirName], basePrefix))
	}
	return items
}

// folderNodeToJSON converts one node into a folder entry, leaving RelPath empty.
func folderNodeToJSON(node *navFolderNode, basePrefix string) navNodeJSON {
	children := make([]navNodeJSON, 0, len(node.files)+len(node.childOrder))
	for _, rel := range node.files {
		children = append(children, navNodeJSON{Label: stripMDExt(filepath.Base(rel)), RelPath: basePrefix + "/" + rel})
	}
	for _, dirName := range node.childOrder {
		children = append(children, folderNodeToJSON(node.children[dirName], basePrefix))
	}
	return navNodeJSON{Label: node.name, Children: children}
}

// computeStaleness is the production StalenessFn. A staleness-check failure
// yields an empty map rather than an error: the nav degrades to no badges
// instead of failing the page.
func computeStaleness(realmRoot, _ string) (staleMembers map[string]bool) {
	// Cached because /api/status wants the same walk.
	return navStalenessCache.get(realmRoot).Members
}
