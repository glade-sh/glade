package gladehome

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// lockInstall requires installMu. Closing the returned file releases the lock,
// including when an installer exits unexpectedly.
func lockInstall() (*os.File, error) {
	return lockInstallContext(context.Background())
}

func lockInstallContext(ctx context.Context) (*os.File, error) {
	if err := requireManagedShare(); err != nil {
		return nil, err
	}
	dir := UserShareDir()
	if err := requireInstallPath(dir, dir); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create toolchain install directory: %w", err)
	}
	// Keep the lock file in place so waiting installers always lock the same inode.
	path := filepath.Join(dir, ".install.lock")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|installLockNoFollow, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open toolchain install lock: %w", err)
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("inspect toolchain install lock: %w", err)
	}
	if !info.Mode().IsRegular() {
		file.Close()
		return nil, fmt.Errorf("toolchain install lock must be a regular file")
	}
	if err := installFileLocker(ctx)(file, true); err != nil {
		file.Close()
		return nil, fmt.Errorf("lock toolchain install: %w", err)
	}
	// Marker updates truncate this inode. A second name could belong to
	// the checkout even when the lock path is inside the share.
	links, err := installLockLinkCount(file)
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("inspect toolchain install lock: %w", err)
	}
	if links != 1 {
		file.Close()
		return nil, fmt.Errorf("toolchain install lock must have a single link, found %d", links)
	}
	return file, nil
}

func installFileLocker(ctx context.Context) func(*os.File, bool) error {
	if ctx.Done() == nil {
		return lockInstallFile
	}
	return func(file *os.File, exclusive bool) error {
		var err error
		if stopErr := waitTryLock(ctx, func() bool {
			err = tryLockInstallFile(file, exclusive)
			return !isInstallLockBusy(err)
		}); stopErr != nil {
			return stopErr
		}
		return err
	}
}

// Neither installer can write to a checkout reached through a linked share path.
// Readers can use it in place, but must honor any existing lock entry.
func linkedCheckoutWithoutLock(dir string) bool {
	mod, err := os.Stat(filepath.Join(dir, "go.mod"))
	if err != nil || !mod.Mode().IsRegular() || !selectedRootIsShare(dir) {
		return false
	}
	share, err := filepath.Abs(UserShareDir())
	if err != nil {
		return false
	}
	for _, parent := range walkAncestors(share) {
		if info, err := os.Lstat(parent); err == nil && info.Mode()&os.ModeSymlink != 0 {
			_, err = os.Lstat(filepath.Join(dir, ".install.lock"))
			return os.IsNotExist(err)
		}
	}
	return false
}

// readInstallLock requires installMu. Readers create the lock when absent in
// an existing writable installation, then hold it across validation.
func readInstallLock() (*os.File, error) {
	return readInstallLockAt(selectedInstallDir())
}

func readInstallLockAt(dir string) (*os.File, error) {
	return readInstallLockAtWith(dir, os.OpenFile, lockInstallFile)
}

func readInstallLockAtWith(dir string, open func(string, int, os.FileMode) (*os.File, error), lock func(*os.File, bool) error) (*os.File, error) {
	return readInstallLockAtWithMode(context.Background(), dir, open, lock, false)
}

func checkReadLockDirectory(dir string) error {
	if !installDirTraversesLink(dir) {
		return nil
	}
	// A link may select a complete release nested below a checkout.
	// Other linked directories keep the installer's checkout protection.
	if _, ok := validateRoot(dir); ok && !hasGoMod(dir) && !selectedRootIsShare(dir) {
		return nil
	}
	return requireInstallPath(dir, dir)
}

func readInstallLockAtWithMode(ctx context.Context, dir string, open func(string, int, os.FileMode) (*os.File, error), lock func(*os.File, bool) error, noRecovery bool) (*os.File, error) {
	path := filepath.Join(dir, ".install.lock")
	file, err := open(path, os.O_RDONLY, 0)
	if os.IsNotExist(err) {
		if linkedCheckoutWithoutLock(dir) {
			return nil, nil
		}
		if err := checkReadLockDirectory(dir); err != nil {
			return nil, err
		}
		// O_EXCL prevents creating the target of a dangling lock symlink.
		file, err = open(path, os.O_CREATE|os.O_EXCL|os.O_RDONLY, 0600)
		if os.IsExist(err) {
			file, err = open(path, os.O_RDONLY, 0)
			if err != nil {
				return nil, fmt.Errorf("open existing toolchain install lock for reading: %w", err)
			}
		}
	}
	if os.IsNotExist(err) || errors.Is(err, syscall.ENOTDIR) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open toolchain install lock for reading: %w", err)
	}
	if err := lock(file, false); err != nil {
		file.Close()
		return nil, fmt.Errorf("wait for toolchain install: %w", err)
	}
	if noRecovery {
		marker, markerErr := readInstallMarker(file)
		if markerErr != nil || marker == 'P' {
			file.Close()
			if markerErr != nil {
				return nil, markerErr
			}
			return nil, fmt.Errorf("toolchain recovery busy; retry after installation")
		}
	}
	file, err = recoverReadLockAt(ctx, file, dir)
	if err != nil {
		return nil, err
	}
	if err := rejectLegacyShellTransaction(dir); err != nil {
		file.Close()
		return nil, err
	}
	return file, nil
}

// Older installers recorded a custom destination transaction on the XDG lock.
// Check the target itself while holding its new lock, including across XDG homes.
func rejectLegacyShellTransaction(dir string) error {
	if filepath.Clean(dir) == filepath.Clean(UserShareDir()) || sameDirectory(dir, UserShareDir()) {
		return nil
	}
	return rejectShellTransactions(dir, true)
}

// The shell transaction directory can precede its lock-file marker. Writers
// must inspect it while holding the exclusive lock before modifying assets.
func rejectPendingShellTransactions(dir string) error {
	return rejectShellTransactions(dir, false)
}

// An installer writes "started" into its transaction before it moves the first
// asset. A reader can use a toolchain that an interrupted installer had not
// reached yet; a writer leaves the cleanup to the installer in either case.
func rejectShellTransactions(dir string, startedOnly bool) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("inspect toolchain recovery state: %w", err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".install-txn.") {
			if startedOnly {
				if _, err := os.Lstat(filepath.Join(dir, entry.Name(), "started")); os.IsNotExist(err) {
					continue
				}
			}
			return fmt.Errorf("interrupted installer transaction; rerun the installer to recover")
		}
	}
	return nil
}

// The existing lock file also holds a one-byte transaction marker. Readers
// check it under the shared lock without opening or scanning other paths.
func readInstallMarker(file *os.File) (byte, error) {
	var marker [1]byte
	n, err := file.ReadAt(marker[:], 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return 0, err
	}
	if n == 0 {
		return 0, nil
	}
	return marker[0], nil
}

func writeInstallMarker(file *os.File, marker byte) error {
	if err := file.Truncate(0); err != nil {
		return err
	}
	if marker != 0 {
		if _, err := file.WriteAt([]byte{marker}, 0); err != nil {
			return err
		}
	}
	return file.Sync()
}

// recoverExclusive requires the exclusive install lock and clears the marker
// only after all interrupted source replacements have been recovered.
func recoverExclusive(file *os.File) error {
	if err := rejectPendingShellTransactions(UserShareDir()); err != nil {
		return err
	}
	marker, err := readInstallMarker(file)
	if err != nil {
		return err
	}
	switch marker {
	case 'S':
		return fmt.Errorf("interrupted installer transaction; rerun the installer to recover")
	case 'P':
		if err := recoverSourceInstalls(UserShareDir()); err != nil {
			return err
		}
		return writeInstallMarker(file, 0)
	default:
		return nil
	}
}

// recoverReadLock owns file. It upgrades a pending source recovery to an
// exclusive lock, then returns the still-held descriptor.
func recoverReadLock(file *os.File) (*os.File, error) {
	return recoverReadLockAt(context.Background(), file, UserShareDir())
}

func recoverReadLockAt(ctx context.Context, file *os.File, dir string) (*os.File, error) {
	marker, err := readInstallMarker(file)
	if err != nil {
		file.Close()
		return nil, err
	}
	if marker == 'S' {
		file.Close()
		return nil, fmt.Errorf("interrupted installer transaction; rerun the installer to recover")
	}
	if marker != 'P' {
		return file, nil
	}
	if !sameDirectory(dir, UserShareDir()) {
		file.Close()
		return nil, fmt.Errorf("pending source recovery in non-default toolchain directory")
	}
	file.Close()
	file, err = lockInstallContext(ctx)
	if err != nil {
		return nil, err
	}
	if err := recoverExclusive(file); err != nil {
		file.Close()
		return nil, fmt.Errorf("recover source toolchain install: %w", err)
	}
	return file, nil
}
