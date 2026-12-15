package watch

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/project"
)

// GitChangesSince returns watchable file changes between ref and the current
// working tree. It includes staged and unstaged tracked changes plus untracked
// watchable files.
func GitChangesSince(root, ref string) ([]Change, error) {
	if strings.TrimSpace(ref) == "" {
		return nil, nil
	}
	p, err := project.Load(root)
	if err != nil {
		return nil, err
	}
	return GitChangesSinceInProject(root, ref, p)
}

// GitChangesSinceInProject selects changes in the worktree containing root
// using the project that supplied the caller's index.
func GitChangesSinceInProject(root, ref string, p project.Project) ([]Change, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return nil, nil
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	physicalRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return nil, err
	}
	top, err := exec.Command("git", "-C", physicalRoot, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return nil, fmt.Errorf("git rev-parse --show-toplevel: %w", err)
	}
	worktree := filepath.FromSlash(strings.TrimSuffix(string(top), "\n"))
	out, err := exec.Command("git", "-C", worktree, "diff", "--no-relative", "--name-status", "-z", "--find-renames", ref, "--").Output()
	if err != nil {
		return nil, fmt.Errorf("git diff --name-status %s: %w", ref, err)
	}
	scope := gitProjectScope(absRoot, p)
	changes := parseGitNameStatus(worktree, out, scope)
	untracked, err := exec.Command("git", "-C", worktree, "ls-files", "--others", "--exclude-standard", "-z").Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files --others: %w", err)
	}
	for name := range bytes.SplitSeq(untracked, []byte{0}) {
		if len(name) == 0 {
			continue
		}
		if change, ok := gitChangeFromPath(worktree, '?', string(name), scope); ok {
			changes = append(changes, change)
		}
	}
	// Preserve the requested spelling for paths in the project. Git reports
	// physical paths even when the index was loaded through a workspace alias.
	if physicalRoot != absRoot {
		for i, change := range changes {
			if rel, err := filepath.Rel(physicalRoot, change.Path); err == nil && filepath.IsLocal(rel) {
				changes[i].Path = filepath.Join(absRoot, rel)
			}
		}
	}
	return changes, nil
}

type gitSourceRoot struct {
	physical, lexical string
	project           *project.Project
}

type gitScope struct {
	Scope
	sources     []gitSourceRoot
	configs     map[string]bool
	directRoots []string
}

func gitProjectScope(root string, p project.Project) gitScope {
	scope := gitScope{Scope: ProjectScope(root, p), configs: make(map[string]bool)}
	addPath := func(path string) string {
		target, links, _ := resolveScopeRoot(path, "", true)
		scope.Topology = append(scope.Topology, links...)
		return target
	}
	addRoot := func(path string, owner *project.Project) {
		target := addPath(path)
		if target != "" && !isSymlink(path) {
			scope.sources = append(scope.sources, gitSourceRoot{target, path, owner})
			scope.ExclusionExceptions = append(scope.ExclusionExceptions, target)
		}
	}
	addProject := func(p *project.Project) {
		for _, path := range p.ConfigCandidates {
			target, links, _ := resolveScopeRoot(path, "", true)
			scope.configs[target] = true
			for _, link := range links {
				scope.configs[link] = true
			}
		}
		for _, dir := range p.PackageRoots() {
			addRoot(dir, p)
		}
		for _, dir := range p.ExtraMetadataDirs {
			addRoot(dir, nil)
		}
		if !p.DependencyView {
			for _, dir := range p.SetupMetadataRoots() {
				addRoot(dir, nil)
			}
		}
	}
	addDirect := func(path, status string, child *project.Project) {
		if path != "" {
			scope.directRoots = append(scope.directRoots, addPath(path))
			if status == "loaded" && child != nil {
				addProject(child)
			}
		}
	}
	scope.directRoots = append(scope.directRoots, addPath(root))
	addProject(&p)
	for _, d := range p.ManagedPackageDependencies {
		if d.ArtifactPath == "" {
			addDirect(d.SourceRoot, d.Status, d.Project)
		}
	}
	for _, shim := range p.PackageShims {
		addDirect(shim.SourceRoot, shim.Status, shim.Project)
	}
	return scope
}

// Git reports paths relative to its worktree. Match each entry against the
// source and configuration inputs of the project paired with the test index.
func (scope gitScope) classify(path string, status byte) (FileClassification, bool) {
	c := classifyScopePath(scope.Scope, path)
	if c.Kind == FileKindTopology {
		return c, true
	}
	if scope.configs[path] {
		return FileClassification{Path: path, Kind: FileKindIgnored, Watchable: true}, true
	}
	if status == 'D' || status == 'T' {
		// Git tracks entries, not directories. An entry on the path to a
		// configured source directory can change or remove that whole source.
		directory := slices.ContainsFunc(scope.directRoots, func(root string) bool { return pathWithin(root, path) }) ||
			slices.ContainsFunc(scope.sources, func(root gitSourceRoot) bool { return pathWithin(root.physical, path) })
		if directory {
			return FileClassification{Path: path, Kind: FileKindTopology, Name: filepath.Base(path), Watchable: true}, true
		}
	}
	if !c.Watchable || c.Kind == FileKindApexMetadata || scopeExcludesPath(scope.Scope, path) {
		return FileClassification{}, false
	}
	for _, source := range scope.sources {
		rel, err := filepath.Rel(source.physical, path)
		if err != nil || !filepath.IsLocal(rel) || !source.project.IncludesSourcePath(source.lexical, rel) {
			continue
		}
		// New nested manifests and package ignore files can govern a source walk.
		if c.Kind != FileKindIgnored || filepath.Base(path) == "sfdx-project.json" || filepath.Base(path) == project.ForceIgnoreFileName {
			return c, true
		}
	}
	// The current package layout cannot reconstruct the previous Apex layout.
	// Keep tracked deletions visible in their original project scope.
	if status == 'D' && c.Kind == FileKindApexClass && slices.ContainsFunc(scope.directRoots, func(root string) bool { return pathWithin(path, root) }) {
		return c, true
	}
	return FileClassification{}, false
}

func parseGitNameStatus(root string, data []byte, scope gitScope) []Change {
	var changes []Change
	for len(data) > 0 {
		status, rest, ok := bytes.Cut(data, []byte{0})
		if !ok || len(status) == 0 {
			break
		}
		name, rest, ok := bytes.Cut(rest, []byte{0})
		if !ok {
			break
		}
		var oldPath string
		if status[0] == 'R' || status[0] == 'C' {
			oldPath = string(name)
			name, rest, ok = bytes.Cut(rest, []byte{0})
			if !ok {
				break
			}
		}
		data = rest
		if change, ok := gitChangeFromPath(root, status[0], string(name), scope); ok {
			changes = append(changes, change)
		} else if status[0] == 'R' {
			// Preserve metadata removals when a rename leaves the project.
			// Apex renames retain the destination-only comparison.
			if old, ok := gitChangeFromPath(root, 'D', oldPath, scope); ok && old.Kind != FileKindApexClass {
				changes = append(changes, old)
			}
		}
	}
	return changes
}

func gitChangeFromPath(root string, status byte, rel string, scope gitScope) (Change, bool) {
	op := ChangeModified
	switch status {
	case 'A', '?':
		op = ChangeAdded
	case 'D':
		op = ChangeDeleted
	}
	path := filepath.Join(root, filepath.FromSlash(rel))
	classification, ok := scope.classify(path, status)
	if !ok {
		return Change{}, false
	}
	change := Change{
		Path:       path,
		Op:         op,
		Kind:       classification.Kind,
		Name:       classification.Name,
		ObjectName: classification.ObjectName,
	}
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		metadata := FileMetadata{ModTimeUnixNano: info.ModTime().UnixNano(), Size: info.Size()}
		change.After = &metadata
	}
	return change, true
}
