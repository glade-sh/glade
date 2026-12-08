// Package lwcassets identifies the LWC compiler inputs paired with this build.
package lwcassets

import (
	"crypto/sha256"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/glade-sh/glade/lwcruntime"
)

// The footer distinguishes versioned manifests even when every pin is current.
const stampVersion = "# glade-lwc-stamp-v2\n"

const StampName = ".glade-toolchain.sha256"

//go:embed compile.mjs graphql-validation.mjs object-metadata-adapters.mjs salesforce-imports.mjs package-lock.json all:patches
var files embed.FS

// Files returns the LWC inputs embedded from the build checkout.
func Files() fs.FS { return files }

// Stamp returns the SHA-256 manifest for the pinned LWC inputs in dir.
// Its order and format match lwc_stamp in the release builder.
func Stamp(dir, runtime fs.FS) (string, error) {
	names := []string{"compile.mjs", "graphql-validation.mjs", "object-metadata-adapters.mjs", "salesforce-imports.mjs", "package-lock.json"}
	compilerPins, err := stamp(dir, names)
	if err != nil {
		return "", err
	}
	document, err := fs.ReadFile(runtime, lwcruntime.GraphQLDocumentPath)
	if err != nil {
		return "", err
	}
	var patches []string
	err = fs.WalkDir(dir, "patches", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			patches = append(patches, path)
		}
		return err
	})
	if err != nil {
		return "", err
	}
	sort.Strings(patches)
	patchPins, err := stamp(dir, patches)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%x  ../../lwcruntime/%s\n%s%s", compilerPins, sha256.Sum256(document), lwcruntime.GraphQLDocumentPath, patchPins, stampVersion), nil
}

// DependencyStamp identifies the npm lockfile used for cross-root compilation.
func DependencyStamp(dir fs.FS) (string, error) {
	return stamp(dir, []string{"package-lock.json"})
}

func stamp(dir fs.FS, names []string) (string, error) {
	var stamp strings.Builder
	for _, name := range names {
		data, err := fs.ReadFile(dir, name)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&stamp, "%x  %s\n", sha256.Sum256(data), name)
	}
	return stamp.String(), nil
}
