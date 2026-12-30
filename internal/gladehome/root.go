package gladehome

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// RepoRoot locates a glade source checkout (go.mod + LWC toolchain). Use this for
// repository files such as testdata/.
func RepoRoot() (string, error) {
	if root, ok, err := findToolchainRoot(false); err != nil {
		return "", err
	} else if ok && hasGoMod(root) {
		return root, nil
	}
	return "", fmt.Errorf("could not find glade source checkout")
}

// SourceRoot locates a glade source checkout without requiring the local LWC
// compiler dependencies. Use this for checked-in source assets.
func SourceRoot() (string, error) {
	return sourceRootCandidates(candidateRoots(false))
}

// CompilerSourceRoot only discovers scripts from explicitly authorized roots.
func CompilerSourceRoot() (string, error) {
	if keg := HomebrewRoot(); keg != "" {
		root, err := filepath.Abs(homebrewAssetRoot(keg))
		if err != nil {
			return "", err
		}
		return sourceRootCandidates([]string{root})
	}
	return sourceRootCandidates(executableCandidateRoots(false))
}

func sourceRootCandidates(candidates []string) (string, error) {
	seen := make(map[string]bool, len(candidates))
	for _, candidate := range candidates {
		candidate = filepath.Clean(candidate)
		if candidate == "" || seen[candidate] {
			continue
		}
		seen[candidate] = true
		if hasGoMod(candidate) && hasRuntimeSource(candidate) {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("could not find glade source checkout")
}

// Root returns the active LWC toolchain root (typically ~/.local/share/glade).
func Root() (string, error) {
	root, _, err := toolchainRoot()
	return root, err
}

// toolchainRoot waits for any installer writing the managed share. Explicit
// checkouts outside that share need neither the lock nor a writable share.
func toolchainRoot() (string, string, error) {
	root, release, err := leaseActiveRoot(false)
	if err != nil {
		return "", "", err
	}
	defer release()
	_, status, err := findActiveToolchainRoot()
	return root, status, err
}

func findActiveToolchainRoot() (string, string, error) {
	if keg := HomebrewRoot(); keg != "" {
		root := homebrewAssetRoot(keg)
		if absolute, ok := validateRoot(root); ok {
			return absolute, "ok (Homebrew)", nil
		}
		return "", "", fmt.Errorf("glade LWC toolchain is incomplete at %s", root)
	}
	if root, ok := explicitToolchainRoot(); ok {
		return root, "ok (explicit)", nil
	}
	if root, ok, err := activePackagedRoot(); err != nil {
		return "", "", err
	} else if ok {
		return root, "ok (packaged)", nil
	}
	if root, ok := userShareRoot(); ok {
		return root, "ok (global)", nil
	}
	if root, ok, err := findToolchainCandidates(executableCandidateRoots(false)); err != nil {
		return "", "", err
	} else if ok {
		return root, "ok (discovered)", nil
	}
	return "", "", fmt.Errorf("glade LWC toolchain not found; run `glade toolchain install` from a glade checkout or set GLADE_HOME")
}

// installMu excludes in-process writers while any shared reader is active.
var installMu sync.RWMutex

// EnsureRoot returns the active toolchain root, installing a missing standalone
// toolchain from a discovered source checkout when needed.
func EnsureRoot() (string, error) {
	return EnsureRootContext(context.Background())
}

// EnsureRootContext allows cancellation while waiting or staging an install.
func EnsureRootContext(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if HomebrewRoot() != "" {
		return Root()
	}
	if root, ok := explicitToolchainRoot(); ok && (requireManagedShare() != nil || !sameDirectory(root, UserShareDir())) {
		if hasGoMod(root) {
			return root, nil
		}
		root, release, err := leaseActiveRootContext(ctx, false, os.OpenFile, installFileLocker(ctx), false)
		if err == nil {
			defer release()
		}
		return root, err
	}
	if root, ok, err := activePackagedRoot(); err != nil || ok {
		return root, err
	}
	if err := requireManagedShare(); err != nil {
		return "", err
	}
	if ctx.Done() == nil {
		installMu.Lock()
	} else if err := waitTryLock(ctx, installMu.TryLock); err != nil {
		return "", err
	}
	defer installMu.Unlock()
	if root, ok, err := readyInstalledRoot(ctx); err != nil {
		return "", err
	} else if ok {
		return root, nil
	}
	lock, err := lockInstallContext(ctx)
	if err != nil {
		return "", err
	}
	defer lock.Close()
	if err := recoverExclusive(lock); err != nil {
		return "", fmt.Errorf("recover toolchain install: %w", err)
	}
	// Another process may have installed between verification and the write lock.
	if root, ok, err := checkedInstalledRoot(); err != nil {
		return "", err
	} else if ok {
		return root, nil
	}
	src, err := findInstallSourceCandidates(executableCandidateRoots(false))
	if err != nil {
		return "", err
	}
	if err := installFromContext(ctx, src, lock); err != nil {
		return "", err
	}
	root, ok := userShareRoot()
	if !ok {
		return "", fmt.Errorf("installed glade toolchain is incomplete at %s", UserShareDir())
	}
	return root, nil
}

// readyInstalledRoot verifies a completed home while holding an existing read
// lock when available. It releases that lock before EnsureRoot becomes a writer.
func readyInstalledRoot(ctx context.Context) (string, bool, error) {
	lock, err := readInstallLockAtWithMode(ctx, selectedInstallDir(), os.OpenFile, installFileLocker(ctx), false)
	if err != nil {
		return "", false, err
	}
	if lock != nil {
		defer lock.Close()
	}
	return checkedInstalledRoot()
}

func checkedInstalledRoot() (string, bool, error) {
	root, ok := explicitToolchainRoot()
	if !ok {
		root, ok = userShareRoot()
	}
	if !ok {
		return "", false, nil
	}
	if err := verifyInstalledLWC(root); err != nil {
		return "", false, err
	}
	return root, true, nil
}

// sameDirectory compares filesystem identity so relative paths, symlinks and
// case aliases of the managed share all use the install lock.
func sameDirectory(a, b string) bool {
	stat := func(path string) (os.FileInfo, error) {
		absolute, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		resolved, err := filepath.EvalSymlinks(absolute)
		if err != nil {
			return nil, err
		}
		return os.Stat(resolved)
	}
	if strings.TrimSpace(a) == "" || strings.TrimSpace(b) == "" {
		return false
	}
	left, err := stat(a)
	if err != nil || !left.IsDir() {
		return false
	}
	right, err := stat(b)
	return err == nil && right.IsDir() && os.SameFile(left, right)
}

// selectedInstallDir identifies the directory a shell installer can modify.
// It must be selected before validation, since an update may be mid-swap.
func selectedInstallDir() string {
	if root := strings.TrimSpace(os.Getenv("GLADE_HOME")); root != "" && !hasGoMod(root) {
		return root
	}
	if root := strings.TrimSpace(os.Getenv("GLADE_ROOT")); root != "" && !hasGoMod(root) {
		if st, err := os.Stat(root); err == nil && st.IsDir() {
			return root
		}
	}
	return UserShareDir()
}

func explicitToolchainRoot() (string, bool) {
	for _, value := range []string{os.Getenv("GLADE_HOME"), os.Getenv("GLADE_ROOT")} {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if root, ok := validateRoot(value); ok {
			return root, true
		}
	}
	return "", false
}

// LWCToolchainDir is the directory passed to the Node compile script (third_party/lwc).
func LWCToolchainDir() (string, error) {
	root, err := Root()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "third_party", "lwc"), nil
}

// ShimsDir holds browser wire-adapter modules served at /lightning/shims/core/.
func ShimsDir() (string, error) {
	root, err := Root()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "lwcruntime", "src", "shims"), nil
}

// RuntimeAssetDir holds browser runtime modules served at /lightning/runtime/.
func RuntimeAssetDir(name string) (string, error) {
	dir, err := RuntimeAssetDirAt("", name)
	if err != nil {
		return "", err
	}
	root, err := Root()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, dir), nil
}

// RuntimeAssetDirAt applies the managed asset policy to an already leased root.
func RuntimeAssetDirAt(root, name string) (string, error) {
	name = strings.TrimSpace(name)
	switch name {
	case "experience", "lightning", "shell", "shims", "slds":
	default:
		return "", fmt.Errorf("unknown LWC runtime asset directory %q", name)
	}
	return filepath.Join(root, "lwcruntime", "src", name), nil
}

// UserShareDir is the default global install location (~/.local/share/glade).
func UserShareDir() string {
	if xdg := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); xdg != "" {
		return filepath.Join(xdg, "glade")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(os.TempDir(), "glade-share")
	}
	return filepath.Join(home, ".local", "share", "glade")
}

// requireManagedShare prevents the temporary-directory fallback from becoming
// an implicit executable toolchain authority when no user home is configured.
func requireManagedShare() error {
	if strings.TrimSpace(os.Getenv("XDG_DATA_HOME")) != "" {
		return nil
	}
	if home, err := os.UserHomeDir(); err == nil && strings.TrimSpace(home) != "" {
		return nil
	}
	return fmt.Errorf("cannot locate managed LWC toolchain: set HOME or XDG_DATA_HOME, or select a trusted GLADE_HOME or GLADE_ROOT")
}

func userShareRoot() (string, bool) {
	if requireManagedShare() != nil {
		return "", false
	}
	return validateRoot(UserShareDir())
}

func findToolchainRoot(includeUserShare bool) (string, bool, error) {
	return findToolchainCandidates(candidateRoots(includeUserShare))
}

func findToolchainCandidates(candidates []string) (string, bool, error) {
	seen := make(map[string]bool, len(candidates))
	for _, candidate := range candidates {
		candidate = filepath.Clean(candidate)
		if candidate == "" || seen[candidate] {
			continue
		}
		seen[candidate] = true
		if root, ok := validateRoot(candidate); ok {
			return root, true, nil
		}
	}
	return "", false, nil
}

// executableCandidateRoots excludes implicit executable and project discovery unless
// the invoking user explicitly authorizes the legacy search.
func executableCandidateRoots(includeUserShare bool) []string {
	if os.Getenv("GLADE_ALLOW_PROJECT_TOOLCHAIN") == "1" {
		return candidateRoots(includeUserShare)
	}
	var roots []string
	for _, key := range []string{"GLADE_HOME", "GLADE_ROOT"} {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			roots = append(roots, value)
		}
	}
	if includeUserShare {
		roots = append(roots, UserShareDir())
	}
	return roots
}

func candidateRoots(includeUserShare bool) []string {
	var out []string
	if env := strings.TrimSpace(os.Getenv("GLADE_HOME")); env != "" {
		out = append(out, env)
	}
	if env := strings.TrimSpace(os.Getenv("GLADE_ROOT")); env != "" {
		out = append(out, env)
	}
	if includeUserShare {
		out = append(out, UserShareDir())
	}
	if exe, err := os.Executable(); err == nil {
		exe, err = filepath.EvalSymlinks(exe)
		if err == nil {
			exeDir := filepath.Dir(exe)
			out = append(out,
				filepath.Join(exeDir, "share", "glade"),
				filepath.Join(exeDir, "..", "share", "glade"),
				exeDir,
			)
			out = append(out, walkAncestors(exeDir)...)
		}
	}
	if cwd, err := os.Getwd(); err == nil {
		out = append(out, walkAncestors(cwd)...)
	}
	return out
}

func hasGoMod(root string) bool {
	_, err := os.Stat(filepath.Join(root, "go.mod"))
	return err == nil
}

func hasRuntimeSource(root string) bool {
	for _, required := range []string{
		filepath.Join(root, "lwcruntime", "src", "shell", "app.mjs"),
		filepath.Join(root, "lwcruntime", "src", "shims", "wire-adapter.mjs"),
		filepath.Join(root, "lwcruntime", "src", "slds", "slds-loader.mjs"),
	} {
		if _, err := os.Stat(required); err != nil {
			return false
		}
	}
	return true
}

func walkAncestors(start string) []string {
	var out []string
	dir := start
	for {
		out = append(out, dir)
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return out
}

func validateRoot(root string) (string, bool) {
	root = strings.TrimSpace(root)
	if root == "" {
		return "", false
	}
	compileScript := filepath.Join(root, "third_party", "lwc", "compile.mjs")
	if _, err := os.Stat(compileScript); err != nil {
		return "", false
	}
	vendor := filepath.Join(root, "third_party", "lwc", "node_modules", "@lwc", "compiler")
	if _, err := os.Stat(vendor); err != nil {
		return "", false
	}
	for _, required := range []string{
		filepath.Join(root, "lwcruntime", "src", "shims", "wire-adapter.mjs"),
		filepath.Join(root, "lwcruntime", "src", "shims", "lds-cache.mjs"),
		filepath.Join(root, "lwcruntime", "src", "shell", "app.mjs"),
		filepath.Join(root, "lwcruntime", "src", "slds", "slds-loader.mjs"),
		filepath.Join(root, "lwcruntime", "src", "lightning", "button.mjs"),
	} {
		if _, err := os.Stat(required); err != nil {
			return "", false
		}
	}
	// Resolve once against the working directory: consumers run node with a
	// different cwd, so a relative root would be joined twice.
	absolute, err := filepath.Abs(root)
	if err != nil {
		return "", false
	}
	return absolute, true
}

// ToolchainStatus describes whether the active LWC toolchain is ready.
func ToolchainStatus() (path string, ok bool, detail string) {
	root, detail, err := toolchainRoot()
	if err == nil {
		return root, true, detail
	}
	var integrity *lwcIntegrityError
	if errors.As(err, &integrity) {
		return integrity.root, false, integrity.Error()
	}
	if keg := HomebrewRoot(); keg != "" {
		return homebrewAssetRoot(keg), false, err.Error()
	}
	if _, ok := explicitToolchainRoot(); !ok {
		if homeErr := requireManagedShare(); homeErr != nil {
			return "", false, homeErr.Error()
		}
	}
	if errors.Is(err, os.ErrPermission) || errors.Is(err, syscall.EROFS) || strings.Contains(err.Error(), "interrupted installer transaction") {
		return UserShareDir(), false, err.Error()
	}
	return UserShareDir(), false, "missing; reinstall the release or install from a Glade source checkout"
}

// ToolchainStatusBounded skips a busy install rather than blocking a diagnostic.
func ToolchainStatusBounded(ctx context.Context) (string, bool, string) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	lock := func(file *os.File, exclusive bool) error {
		for {
			err := tryLockInstallFile(file, exclusive)
			if err == nil {
				return nil
			}
			if !isInstallLockBusy(err) {
				return err
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(10 * time.Millisecond):
			}
		}
	}
	root, release, err := leaseActiveRootContext(ctx, false, os.OpenFile, lock, true)
	if err == nil {
		defer release()
		_, detail, findErr := findActiveToolchainRoot()
		if findErr == nil {
			return root, true, detail
		}
		err = findErr
	}
	var integrity *lwcIntegrityError
	if errors.As(err, &integrity) {
		return integrity.root, false, integrity.Error()
	}
	keg := HomebrewRoot()
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		path := UserShareDir()
		if keg != "" {
			path = homebrewAssetRoot(keg)
		}
		return path, false, "busy; toolchain check skipped while installation is locked"
	}
	if keg != "" {
		return homebrewAssetRoot(keg), false, err.Error()
	}
	if _, ok := explicitToolchainRoot(); !ok {
		if homeErr := requireManagedShare(); homeErr != nil {
			return "", false, homeErr.Error()
		}
	}
	if errors.Is(err, os.ErrPermission) || errors.Is(err, syscall.EROFS) {
		return UserShareDir(), false, err.Error()
	}
	if strings.Contains(err.Error(), "recovery busy") || strings.Contains(err.Error(), "interrupted installer transaction") || strings.Contains(err.Error(), "changed during status") {
		return UserShareDir(), false, err.Error()
	}
	return UserShareDir(), false, "missing; reinstall the release or install from a Glade source checkout"
}
