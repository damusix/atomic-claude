package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/damusix/atomic-claude/atomic/internal/config"
	"github.com/damusix/atomic-claude/atomic/internal/harness"
	"github.com/damusix/atomic-claude/atomic/internal/harness/claude"
	"github.com/damusix/atomic-claude/atomic/internal/harness/codex"
	"github.com/damusix/atomic-claude/atomic/internal/harness/omp"
	"github.com/damusix/atomic-claude/atomic/internal/installstate"
	"github.com/damusix/atomic-claude/atomic/internal/realmshare"
	"github.com/damusix/atomic-claude/atomic/internal/wiki"
	"github.com/spf13/cobra"
)

func buildWikiCmd() *cobra.Command {
	dispatch := func(args []string) { runWiki(args) }
	const realmRootHelp = "realm root directory (default: containing realm or cwd)"
	parent := &cobra.Command{
		Use:   "wiki",
		Short: "Wiki management (scan|stale|linkify|bucket|init)",
		Args:  cobra.ArbitraryArgs,
		RunE:  func(cmd *cobra.Command, args []string) error { dispatch(args); return nil },
	}
	addSub := func(verb, short, argsHint string, flagFn func(*cobra.Command)) {
		c := &cobra.Command{
			Use:                verb,
			Short:              short,
			Annotations:        map[string]string{"args_hint": argsHint},
			DisableFlagParsing: true,
			RunE: func(cmd *cobra.Command, args []string) error {
				dispatch(append([]string{verb}, args...))
				return nil
			},
		}
		if flagFn != nil {
			flagFn(c)
		}
		parent.AddCommand(c)
	}
	addSub("scan", "Update the realm's root index.md, mark realm scope, and register the index", "", func(c *cobra.Command) {
		c.Flags().String("root", "", realmRootHelp)
	})
	addSub("stale", "Report membership drift: exit 0 none, 1 drift, 2 error (DRIFT lines on stdout)", "", func(c *cobra.Command) {
		c.Flags().String("root", "", realmRootHelp)
	})
	addSub("linkify", "Linkify paths in the realm index and existing local legacy wiki pages", "", func(c *cobra.Command) {
		c.Flags().String("root", "", realmRootHelp)
	})
	addSub("init", "Mark scope; repo scope also sets up docs/wiki steering", "", func(c *cobra.Command) {
		c.Flags().String("scope", "", "scope to mark: repo or realm (required)")
		c.Flags().String("root", "", "scope root (default: cwd for repo; containing realm or cwd for realm)")
	})

	// The bucket intermediate routes through dispatch too, so the no-args
	// usage path still reaches wiki.WikiAction.
	bucketParent := &cobra.Command{
		Use:   "bucket",
		Short: "Manage capture buckets (add|list|doc|skill|index)",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			dispatch(append([]string{"bucket"}, args...))
			return nil
		},
	}
	addBucketSub := func(verb, short, argsHint string, flagFn func(*cobra.Command)) {
		c := &cobra.Command{
			Use:                verb,
			Short:              short,
			Annotations:        map[string]string{"args_hint": argsHint},
			DisableFlagParsing: true,
			RunE: func(cmd *cobra.Command, args []string) error {
				dispatch(append([]string{"bucket", verb}, args...))
				return nil
			},
		}
		c.Flags().String("root", "", realmRootHelp)
		if flagFn != nil {
			flagFn(c)
		}
		bucketParent.AddCommand(c)
	}
	addBucketSub("add", "Register a capture bucket; create its folder and index.md stub", "<name>", nil)
	addBucketSub("list", "List registered buckets as name<TAB>path", "", nil)
	addBucketSub("doc", "Scaffold <bucket>/<slug>/index.md and its 01_raw/ stage, then rebuild the bucket's indexes", "<bucket> <slug>", nil)
	addBucketSub("skill", "Scaffold the realm per-bucket SKILL.md for <bucket> (no-op if present)", "<bucket>", nil)
	addBucketSub("index", "Rebuild one or all bucket indexes and refresh the realm's bucket list", "[<bucket>]", nil)
	parent.AddCommand(bucketParent)

	return parent
}

func runWiki(args []string) {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "atomic wiki: resolve home dir: %v\n", err)
		os.Exit(2)
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "atomic wiki: resolve cwd: %v\n", err)
		os.Exit(2)
	}

	steering := func() ([]string, error) { return wikiSteeringPaths(home) }
	claudeMDPath := filepath.Join(home, ".claude", "CLAUDE.md")
	options := wiki.ActionOptions{
		ResolveRealmScaffoldRoot: func(root string, explicit bool) (string, error) {
			return resolveRealmScaffoldRoot(root, explicit, claudeMDPath)
		},
		Buckets:   realmshare.WikiBuckets,
		AddBucket: realmshare.AddWikiBucket,
	}
	os.Exit(wiki.WikiAction(args, home, steering, cwd, os.Stdout, options))
}

func resolveRealmScaffoldRoot(root string, explicit bool, claudeMDPath string) (string, error) {
	for dir := root; dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		info, err := os.Lstat(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		if info.Mode()&os.ModeSymlink == 0 {
			continue
		}
		if runtime.GOOS == "darwin" && (dir == "/var" || dir == "/tmp") {
			target, err := os.Readlink(dir)
			if err != nil {
				return "", err
			}
			if target == "private"+dir || target == "/private"+dir {
				continue
			}
		}
		realmRoot, _, err := localRealmFromLink(root, claudeMDPath)
		if err != nil {
			return "", err
		}
		if realmRoot != "" {
			if !explicit {
				return realmRoot, nil
			}
			return "", fmt.Errorf("%q is inside a shared content symlink; use --root %q", root, realmRoot)
		}
		return "", fmt.Errorf("%q is inside a symlink not owned by the local realm; specify the realm with --root", root)
	}
	if !explicit {
		location, found, err := wiki.FindRealm(root, claudeMDPath)
		if err != nil {
			return "", err
		}
		if found {
			return location.Root, nil
		}
	}
	return root, nil
}

// wikiSteeringPaths lists each enrolled target's global steering. With no
// target enrolled, an existing CLAUDE.md in Claude's config root gets it.
func wikiSteeringPaths(home string) ([]string, error) {
	ledger, err := installstate.LoadLedger(config.LedgerPath(home))
	if err != nil {
		return nil, err
	}
	if len(ledger.Targets) == 0 {
		unadopted := filepath.Join(config.ClaudeConfigDir(home), "CLAUDE.md")
		if _, err := os.Stat(unadopted); err == nil {
			return []string{unadopted}, nil
		}
		return nil, nil
	}
	var paths []string
	for _, t := range ledger.Targets {
		switch harness.Kind(t.Harness) {
		case harness.KindClaude:
			paths = append(paths, claude.GlobalSteeringPath(t.NativeRoot))
		case harness.KindOMP:
			paths = append(paths, omp.SteeringPath(t.NativeRoot))
		case harness.KindCodex:
			paths = append(paths, codex.SteeringPath(t.NativeRoot))
		}
	}
	return paths, nil
}
