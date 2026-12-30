package gladehome

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sync"
)

// PackagedPayloadSHA256 is set at link time in the Windows release builds. It
// is the digest of share/glade/PAYLOAD-SHA256SUMS.txt in the same archive.
var PackagedPayloadSHA256 string

var packagedRootOnce = sync.OnceValue(findPackagedRoot)

// PackagedRoot returns the toolchain of an unpacked release archive, which
// Scoop and winget leave in share\glade beside glade.exe. Files beside the
// executable are otherwise not trusted, see executableCandidateRoots. This
// folder is accepted only with the file list that this executable was built
// with, and its LWC inputs are verified like those of an installed toolchain.
// Whoever unpacked the archive owns the folder, so no install lock applies.
func PackagedRoot() string {
	if PackagedPayloadSHA256 == "" {
		return ""
	}
	return packagedRootOnce()
}

func findPackagedRoot() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	// winget starts the program through a link in another folder.
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return ""
	}
	root := filepath.Join(filepath.Dir(exe), "share", "glade")
	list, err := os.ReadFile(filepath.Join(root, "PAYLOAD-SHA256SUMS.txt"))
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(list)
	if hex.EncodeToString(sum[:]) != PackagedPayloadSHA256 {
		return ""
	}
	return root
}

// activePackagedRoot applies the packaged toolchain unless GLADE_HOME or
// GLADE_ROOT selects another complete one.
func activePackagedRoot() (string, bool, error) {
	packaged := PackagedRoot()
	if packaged == "" {
		return "", false, nil
	}
	if _, ok := explicitToolchainRoot(); ok {
		return "", false, nil
	}
	root, ok := validateRoot(packaged)
	if !ok {
		return "", false, nil
	}
	if err := verifyLWCStamp(root, true); err != nil {
		return "", false, err
	}
	return root, true, nil
}
