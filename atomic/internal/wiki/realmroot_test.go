package wiki

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/damusix/atomic-claude/atomic/internal/config"
)

func realmMarker(t *testing.T, root string) {
	t.Helper()
	dir := filepath.Join(root, ".atomic")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "atomic.toml"), []byte("scope = \"realm\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFindRealm_MarkerAbovePath(t *testing.T) {
	realm := t.TempDir()
	realmMarker(t, realm)
	sub := filepath.Join(realm, "a", "b")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	loc, ok, err := FindRealm(sub, claudeMDPathFor(t, t.TempDir()))
	if err != nil || !ok {
		t.Fatalf("FindRealm = (%+v, %v, %v), want a realm", loc, ok, err)
	}
	if loc.Root != realm || loc.Source != config.ScopeSourceMarker ||
		loc.IndexPath != filepath.Join(realm, "index.md") {
		t.Errorf("location = %+v", loc)
	}
}

func TestFindRealm_RegistryFallbackWithoutMarker(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		name := "canonical"
		if legacy {
			name = "legacy"
		}
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			claudeMD := claudeMDPathFor(t, home)
			realm := t.TempDir()
			index := filepath.Join(realm, "index.md")
			entry := index
			if legacy {
				entry = filepath.Join(realm, "wiki", "index.md")
			}
			if _, _, err := NewWikiRegistry(home).Add(entry); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(index, []byte("# local realm index\n"), 0o644); err != nil {
				t.Fatal(err)
			}

			loc, ok, err := FindRealm(filepath.Join(realm, "app"), claudeMD)
			if err != nil || !ok || loc.Root != realm ||
				loc.Source != config.ScopeSourceRegistry || loc.IndexPath != index {
				t.Fatalf("FindRealm = (%+v, %v, %v), want registry realm %s using %s", loc, ok, err, realm, index)
			}
		})
	}
}

func TestRegisterAndProject_PreservesNestedRealmNamedWiki(t *testing.T) {
	home := t.TempDir()
	parent := t.TempDir()
	nested := filepath.Join(parent, "wiki")
	realmMarker(t, nested)
	nestedIndex := RealmIndexPath(nested)
	claudeMD := claudeMDPathFor(t, home)
	registry := NewWikiRegistry(home)
	if _, _, err := registry.Add(nestedIndex); err != nil {
		t.Fatal(err)
	}
	if got, ok := RealmRootFromIndexPath(nestedIndex); !ok || got != nested {
		t.Fatalf("registered index %q resolved to %q, want %q", nestedIndex, got, nested)
	}
	if err := RegisterAndProject(home, RealmIndexPath(parent), []string{claudeMD}); err != nil {
		t.Fatal(err)
	}
	registered, err := RegisteredIndexPaths(claudeMD)
	if err != nil || len(registered) != 2 || registered[0] != nestedIndex || registered[1] != RealmIndexPath(parent) {
		t.Fatalf("parent registration replaced the marked nested realm: %v, %v", registered, err)
	}
}

func TestFindRealm_NoneIsNotAnError(t *testing.T) {
	_, ok, err := FindRealm(t.TempDir(), claudeMDPathFor(t, t.TempDir()))
	if ok || err != nil {
		t.Errorf("FindRealm = (%v, %v), want no realm and no error", ok, err)
	}
}

func TestFindRealm_SiblingWithSharedPrefixIsNotInside(t *testing.T) {
	claudeMD := claudeMDPathFor(t, t.TempDir())
	parent := t.TempDir()
	realm := filepath.Join(parent, "realm")
	if err := RegisterAndProject(filepath.Dir(filepath.Dir(claudeMD)), filepath.Join(realm, "wiki", "index.md"), []string{claudeMD}); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := FindRealm(filepath.Join(parent, "realm-other"), claudeMD); ok {
		t.Error("realm-other matched the realm registered at realm")
	}
}
