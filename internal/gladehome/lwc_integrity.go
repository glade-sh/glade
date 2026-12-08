package gladehome

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/glade-sh/glade/lwcruntime"
	lwcassets "github.com/glade-sh/glade/third_party/lwc"
)

const lwcRelativeDir = "third_party/lwc"

var pinnedLWCStamp, pinnedLWCStampErr = lwcassets.Stamp(lwcassets.Files(), lwcruntime.Assets)

type lwcIntegrityError struct {
	root   string
	reason string
}

func (err *lwcIntegrityError) Error() string {
	return fmt.Sprintf("LWC toolchain at %s %s. Run `glade toolchain install --from <matching-checkout>` or reinstall the matching Glade release. If you set GLADE_HOME or GLADE_ROOT, point it to the refreshed toolchain", err.root, err.reason)
}

func verifyInstalledLWC(root string) error {
	if hasGoMod(root) && !selectedRootIsShare(root) {
		return nil
	}
	return verifyLWCStamp(root, false)
}

func verifyLWCStamp(root string, requireStamp bool) error {
	dir := filepath.Join(root, lwcRelativeDir)
	stamp, err := os.ReadFile(filepath.Join(dir, lwcassets.StampName))
	if err != nil && (requireStamp || !errors.Is(err, os.ErrNotExist)) {
		return &lwcIntegrityError{root, fmt.Sprintf("has no readable integrity stamp (%v)", err)}
	}
	if err == nil && string(stamp) != pinnedLWCStamp {
		return &lwcIntegrityError{root, "was installed for different LWC pins"}
	}
	actual, err := nodeLWCStamp(dir)
	if err != nil {
		return &lwcIntegrityError{root, fmt.Sprintf("cannot verify its pinned LWC inputs (%v)", err)}
	}
	if pinnedLWCStampErr != nil || actual != pinnedLWCStamp {
		return &lwcIntegrityError{root, "has LWC inputs that differ from this Glade build"}
	}
	return nil
}

// nodeLWCStamp hashes the pinned inputs that Node loads through dir. Node
// resolves relative imports beside each module's real path, so the compiler
// modules sit beside the launcher's target and the runtime parser is found
// from the validator's target. One view covers every link layout.
func nodeLWCStamp(dir string) (string, error) {
	launcher, err := filepath.EvalSymlinks(filepath.Join(dir, "compile.mjs"))
	if err != nil {
		return "", fmt.Errorf("resolve LWC launcher: %w", err)
	}
	compiler := filepath.Dir(launcher)
	validator, err := filepath.EvalSymlinks(filepath.Join(compiler, "graphql-validation.mjs"))
	if err != nil {
		return "", fmt.Errorf("resolve GraphQL validator: %w", err)
	}
	runtime := filepath.Join(filepath.Dir(validator), "..", "..", "lwcruntime")
	return lwcassets.Stamp(os.DirFS(compiler), os.DirFS(runtime))
}

// writeLWCStamp records the pins in a staged tree. The installer verifies the
// published tree with verifyLWCStamp before it commits the transaction.
func writeLWCStamp(dir string) error {
	if pinnedLWCStampErr != nil {
		return fmt.Errorf("hash pinned LWC inputs: %w", pinnedLWCStampErr)
	}
	path := filepath.Join(dir, lwcassets.StampName)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("replace staged LWC integrity stamp: %w", err)
	}
	if err := os.WriteFile(path, []byte(pinnedLWCStamp), 0o644); err != nil {
		return fmt.Errorf("write staged LWC integrity stamp: %w", err)
	}
	return nil
}

// CheckLWCSourceCompatibility compares dependency pins before pairing
// a checkout launcher with dependencies selected from a different root.
func CheckLWCSourceCompatibility(sourceRoot, dependencyRoot string) error {
	if sameDirectory(sourceRoot, dependencyRoot) {
		return nil
	}
	source, err := lwcassets.DependencyStamp(os.DirFS(filepath.Join(sourceRoot, lwcRelativeDir)))
	if err != nil {
		return &lwcIntegrityError{sourceRoot, fmt.Sprintf("cannot read its checkout dependency pins (%v)", err)}
	}
	dependencies, err := lwcassets.DependencyStamp(os.DirFS(filepath.Join(dependencyRoot, lwcRelativeDir)))
	if err != nil {
		return &lwcIntegrityError{dependencyRoot, fmt.Sprintf("cannot read its dependency pins (%v)", err)}
	}
	if source != dependencies {
		return &lwcIntegrityError{dependencyRoot, fmt.Sprintf("has different dependency pins from checkout %s", sourceRoot)}
	}
	return nil
}

// LeaseLWCCompilerOverride checks the pins of an explicit dependency override
// and holds the leases for any managed toolchains used by the compiler.
func LeaseLWCCompilerOverride(sourceRoot, dir string) (func(), error) {
	return LeaseLWCCompilerOverrideContext(context.Background(), sourceRoot, dir)
}

// LeaseLWCCompilerOverrideContext allows cancellation while acquiring the leases.
func LeaseLWCCompilerOverrideContext(ctx context.Context, sourceRoot, dir string) (func(), error) {
	// Use one guard for all the roots. An installer waiting for the write
	// guard must not block acquisition of a later filesystem lease.
	if err := waitTryLock(ctx, installMu.TryRLock); err != nil {
		return nil, err
	}
	var roots []string
	var releases []func()
	release := func() {
		for i := len(releases) - 1; i >= 0; i-- {
			releases[i]()
		}
		installMu.RUnlock()
	}
	lock := installFileLocker(ctx)
	acquire := func(root string) (*os.File, func(), error) {
		return acquireReadLeaseWithGuard(ctx, root, os.OpenFile, lock, false, func() {})
	}
	lease := func(root string, allowReadOnly bool) error {
		for _, held := range roots {
			if sameDirectory(held, root) {
				return nil
			}
		}
		unlock, err := acquireManagedRoot(root, acquire)
		if err != nil {
			// An external release can be used in place without creating its
			// first lock when the filesystem forbids writes. It still needs
			// the same transaction and integrity checks as a leased root.
			if !allowReadOnly || !missingReadOnlyLWCOverrideLock(root, err) ||
				selectedRootIsShare(root) || sameDirectory(root, selectedInstallDir()) {
				return err
			}
		} else {
			releases = append(releases, unlock)
		}
		roots = append(roots, root)
		return nil
	}
	leaseSource := func(root string) error { return lease(root, false) }
	var dependencyRoots []string
	recordDependency := func(root string) {
		if !slices.Contains(dependencyRoots, root) {
			dependencyRoots = append(dependencyRoots, root)
		}
	}
	leaseDependency := func(root string) error {
		recordDependency(root)
		return lease(root, true)
	}
	if selectedRootIsShare(sourceRoot) || !hasGoMod(sourceRoot) {
		if err := leaseSource(sourceRoot); err != nil {
			release()
			return nil, err
		}
	}
	sourceLWC, err := filepath.Abs(filepath.Join(sourceRoot, lwcRelativeDir))
	if err != nil {
		release()
		return nil, err
	}
	// Lease the launcher's directory before following a link to the launcher
	// itself. Either link can lead into a managed installation.
	for _, path := range []string{sourceLWC, filepath.Join(sourceLWC, "compile.mjs")} {
		if _, err := leaseLWCPath(path, leaseSource); err != nil {
			release()
			return nil, err
		}
	}
	// Both the override and its node_modules may link to another Glade tree.
	for _, path := range []string{dir, filepath.Join(dir, "node_modules")} {
		root, err := leaseLWCPath(path, leaseDependency)
		if err != nil {
			if path != dir && errors.Is(err, os.ErrNotExist) {
				continue // Leave a missing node_modules to Node's module resolver.
			}
			release()
			return nil, err
		}
		// A standalone npm tree can also live inside an unrelated Go project.
		if root != "" && hasGoMod(root) && hasRuntimeSource(root) {
			recordDependency(root)
		}
	}
	// Validation can follow links, so wait until all targets are leased.
	for _, root := range roots {
		if err := validateLeasedManagedRoot(root); err != nil {
			release()
			return nil, err
		}
	}
	for _, root := range dependencyRoots {
		if err := CheckLWCSourceCompatibility(sourceRoot, root); err != nil {
			release()
			return nil, err
		}
	}
	if err := ctx.Err(); err != nil {
		release()
		return nil, err
	}
	if len(roots) == 0 {
		release()
		return func() {}, nil
	}
	return release, nil
}

func missingReadOnlyLWCOverrideLock(root string, err error) bool {
	var openErr *os.PathError
	path := filepath.Join(root, ".install.lock")
	if !errors.As(err, &openErr) || openErr.Op != "open" || openErr.Path != path ||
		(!errors.Is(openErr, os.ErrPermission) && !errors.Is(openErr, syscall.EROFS)) {
		return false
	}
	_, err = os.Lstat(path)
	return os.IsNotExist(err)
}

// Follow the path Node will use, leasing each managed root before reading a
// symlink or entry in its LWC tree, which an installer may be replacing.
// Return the root containing the resolved path, including unmanaged checkouts.
func leaseLWCPath(dir string, lease func(string) error) (string, error) {
	const sep = string(filepath.Separator)
	pending := filepath.FromSlash(dir)
	if !filepath.IsAbs(pending) {
		cwd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		if len(pending) > 0 && os.IsPathSeparator(pending[0]) {
			pending = filepath.VolumeName(cwd) + pending
		} else {
			pending = cwd + sep + pending
		}
	}
	var resolved string
	links := 0
	for pending != "" {
		volume := filepath.VolumeName(pending)
		if volume != "" || os.IsPathSeparator(pending[0]) {
			pending = strings.TrimLeft(pending[len(volume):], sep)
			if volume == "" {
				volume = filepath.VolumeName(resolved)
			}
			resolved = volume + sep
		}
		name, rest, more := strings.Cut(pending, sep)
		pending = strings.TrimLeft(rest, sep)
		for strings.HasPrefix(pending, "."+sep) {
			pending = strings.TrimLeft(pending[2:], sep)
		}
		path := filepath.Join(resolved, name)
		if name == "" || name == "." || name == ".." {
			resolved = path
			continue
		}
		// Check at entry, including when third_party itself is a link.
		root := lwcRootForDir(path)
		if next, _, _ := strings.Cut(pending, sep); isLWCPathAlias(name, "third_party", path, filepath.Join(resolved, "third_party")) &&
			strings.EqualFold(next, "lwc") {
			root = resolved
		}
		if isManagedLWCDependencyRoot(root) {
			if err := lease(root); err != nil {
				return "", err
			}
		}
		info, err := os.Lstat(path)
		if err != nil {
			return "", fmt.Errorf("resolve LWC toolchain path: %w", err)
		}
		if info.Mode()&os.ModeSymlink == 0 {
			if more && !info.IsDir() {
				return "", &os.PathError{Op: "resolve LWC toolchain path", Path: path, Err: syscall.ENOTDIR}
			}
			resolved = path
			continue
		}
		links++
		if links > 255 { // Same traversal limit as filepath.EvalSymlinks.
			return "", fmt.Errorf("resolve LWC toolchain path: too many symbolic links at %s", path)
		}
		target, err := os.Readlink(path)
		if err != nil {
			return "", fmt.Errorf("resolve LWC toolchain path: %w", err)
		}
		// Keep the unvisited suffix verbatim. A ".." after another link
		// goes up from that link's resolved target.
		pending = filepath.FromSlash(target)
		if more {
			pending += sep + rest
		}
	}
	return lwcRootContainingPath(resolved), nil
}

func lwcRootContainingPath(path string) string {
	for {
		if root := lwcRootForDir(path); root != "" {
			return root
		}
		parent := filepath.Dir(path)
		if parent == path {
			return ""
		}
		path = parent
	}
}

func lwcRootForDir(dir string) string {
	thirdParty := filepath.Dir(dir)
	root := filepath.Dir(thirdParty)
	if isLWCPathAlias(filepath.Base(dir), "lwc", dir, filepath.Join(root, lwcRelativeDir)) &&
		isLWCPathAlias(filepath.Base(thirdParty), "third_party", thirdParty, filepath.Join(root, "third_party")) {
		return root
	}
	return ""
}

// isLWCPathAlias reports whether name is want, or a case alias that the
// filesystem resolves to the same directory as canonical.
func isLWCPathAlias(name, want, path, canonical string) bool {
	if name == want {
		return true
	}
	return strings.EqualFold(name, want) && sameDirectory(path, canonical)
}

func isManagedLWCDependencyRoot(root string) bool {
	if root == "" {
		return false
	}
	if selectedRootIsShare(root) {
		return true
	}
	if hasGoMod(root) {
		return false
	}
	// An install may be replacing third_party/lwc when we identify its root.
	if _, err := os.Lstat(filepath.Join(root, ".install.lock")); err == nil {
		return true
	}
	_, installed := validateRoot(root)
	return installed
}
