package toolchaininstall

import (
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/lwcruntime"
	lwcassets "github.com/glade-sh/glade/third_party/lwc"
)

// WriteLWCPinFixture gives a synthetic toolchain the real build's pin files.
func WriteLWCPinFixture(t *testing.T, root string) {
	t.Helper()
	dir := filepath.Join(root, "third_party", "lwc")
	files := lwcassets.Files()
	err := fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		writeFile(t, filepath.Join(dir, name), string(data), 0o644)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	WriteGraphQLDocumentFixture(t, root)
	stamp, err := lwcassets.Stamp(files, lwcruntime.Assets)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, lwcassets.StampName), stamp, 0o644)
}

// WriteGraphQLDocumentFixture writes the parser in a runtime-only fixture.
func WriteGraphQLDocumentFixture(t *testing.T, root string) {
	t.Helper()
	document, err := lwcruntime.Assets.ReadFile(lwcruntime.GraphQLDocumentPath)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "lwcruntime", lwcruntime.GraphQLDocumentPath), string(document), 0o644)
}
