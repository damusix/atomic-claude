package realm

import (
	"os"
	"path/filepath"

	"github.com/damusix/atomic-claude/atomic/internal/config"
	"github.com/damusix/atomic-claude/atomic/internal/wiki"
)

// Scope identifies which resolution branch was taken.
type Scope int

const (
	// ScopeRepo: a local index exists under cwd.
	ScopeRepo Scope = iota

	// ScopeRealmAll: cwd is the realm root; fan out across non-excluded members.
	ScopeRealmAll

	// ScopeRealmMember: cwd is inside exactly one member's subtree.
	ScopeRealmMember

	// ScopeNoIndex: no local index and no matching member.
	ScopeNoIndex
)

func (s Scope) String() string {
	switch s {
	case ScopeRepo:
		return "Repo"
	case ScopeRealmAll:
		return "RealmAll"
	case ScopeRealmMember:
		return "RealmMember"
	case ScopeNoIndex:
		return "NoIndex"
	default:
		return "Unknown"
	}
}

// Resolution is the output of Resolve.
type Resolution struct {
	Scope Scope

	// RealmRoot is empty outside realm scopes.
	RealmRoot string

	// WikiIndexPath is the read index selected by Resolve for a realm.
	WikiIndexPath string

	// Members holds every non-excluded member under ScopeRealmAll, the single
	// matched member under ScopeRealmMember, and nil otherwise.
	Members []MemberEntry

	// Config is nil when code.toml is absent or the scope is not a realm.
	Config *Config

	// StateRoot is the realm's resolved state root; empty outside realm scopes.
	StateRoot string
}

// ForRealm builds the realm-wide Resolution for a root known to be a realm,
// refusing an ambiguous state root.
func ForRealm(realmRoot string) (Resolution, error) {
	state, err := stateRoot(realmRoot)
	if err != nil {
		return Resolution{}, err
	}
	return Resolution{Scope: ScopeRealmAll, RealmRoot: realmRoot, StateRoot: state}, nil
}

// DBPath is the read path, legacy <realm>/.atomic/ included. sync updates a
// legacy database in place because a fresh one loses incremental state.
func (r Resolution) DBPath(key string) string {
	state := r.StateRoot
	if state == "" {
		state = legacyStateDir(r.RealmRoot)
	}
	return readPath(r.RealmRoot, state, key+".db")
}

// Resolve gives a local code index precedence over realm discovery. Under a
// realm root, only the root and configured member paths have a realm scope.
func Resolve(cwd, claudeMDPath string) (Resolution, error) {
	cwd = filepath.Clean(cwd)
	if abs, err := filepath.Abs(cwd); err == nil {
		cwd = abs
	}

	dbPath := config.IndexDBPath(cwd)
	if fileExists(dbPath) {
		return Resolution{Scope: ScopeRepo}, nil
	}

	loc, found, err := wiki.FindRealm(cwd, claudeMDPath)
	if err != nil || !found {
		return Resolution{Scope: ScopeNoIndex}, err
	}

	cfg, err := LoadConfig(loc.Root)
	if err != nil {
		return Resolution{}, err
	}
	res, err := ForRealm(loc.Root)
	if err != nil {
		return Resolution{}, err
	}
	res.WikiIndexPath = loc.IndexPath
	res.Config = cfg

	if cwd == loc.Root {
		if cfg != nil {
			res.Members = nonExcluded(cfg.Members)
		}
		return res, nil
	}

	if cfg != nil {
		for _, m := range cfg.Members {
			if wiki.IsUnder(cwd, filepath.Join(loc.Root, m.Path)) {
				res.Scope = ScopeRealmMember
				res.Members = []MemberEntry{m}
				return res, nil
			}
		}
	}
	return Resolution{Scope: ScopeNoIndex}, nil
}

func nonExcluded(members []MemberEntry) []MemberEntry {
	var out []MemberEntry
	for _, m := range members {
		if !m.Exclude {
			out = append(out, m)
		}
	}
	return out
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
