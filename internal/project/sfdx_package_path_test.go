package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/inputview"
)

// No native capture shows how Salesforce CLI treats an absolute
// packageDirectories path (docs/corpus/pkg-deps-capture-requests.tsv).
// Until one does, Glade keeps resolving the path under the project root.
func TestSFDXAbsolutePackagePathStaysUnderProjectRoot(t *testing.T) {
	workspace := t.TempDir()
	root := filepath.Join(workspace, "consumer")
	source := filepath.Join(workspace, "shared", "source")
	writeFile(t, filepath.Join(source, "main", "default", "classes", "LocalService.cls"), "public class LocalService {}")
	writeFile(t, filepath.Join(root, "sfdx-project.json"),
		fmt.Sprintf(`{"packageDirectories":[{"path":%q,"default":true}]}`, filepath.ToSlash(source)))

	p, err := LoadForBuild(root, inputview.New())
	joined := filepath.Join(root, source)
	if !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), joined) {
		t.Fatalf("absolute package path returned %v, want a missing directory under %s", err, joined)
	}
	if roots := p.PackageRoots(); len(roots) != 1 || roots[0] != joined {
		t.Fatalf("package roots = %v, want [%s]", roots, joined)
	}
}
