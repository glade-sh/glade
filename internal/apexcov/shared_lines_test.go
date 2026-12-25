package apexcov

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
)

func init() {
	// Every shared parse is made again in the tests of this package.
	apexast.SetVerifyShared(true)
}

// The line sizes a shared parse takes from its tree are those a parse of the
// same text gives, for every class of the repository's test data.
func TestSharedParseLineSizesAreThoseOfAParse(t *testing.T) {
	defer apexast.SetVerifyShared(apexast.SetVerifyShared(false))
	t.Cleanup(apexast.ReleaseSharedParses)
	parses := 0
	previous := apexast.SetSourceObserver(func(string) { parses++ })
	t.Cleanup(func() { apexast.SetSourceObserver(previous) })

	roots, err := filepath.Glob("../*/testdata")
	if err != nil {
		t.Fatal(err)
	}
	compared, shared := 0, 0
	for _, root := range append(roots, "../../testdata") {
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Ext(path) != ".cls" {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			source := string(data)
			apexast.ReleaseSharedParses()
			want, wantStatements := SavedClassLineBytes(path, source), TestStatementLineBytes(path, source)
			apexast.ShareParses()
			file := apexast.ParseSource(path, source)
			before := parses
			got, statements := SavedClassLineBytes(path, source), TestStatementLineBytes(path, source)
			if !reflect.DeepEqual(got, want) || statements != wantStatements {
				t.Fatalf("%s: got %v and %d, want %v and %d", path, got, statements, want, wantStatements)
			}
			compared++
			// A clean source with a class the runtime parses for is not
			// parsed again.
			if file.Diagnostics == nil && readsLineSizes(file) {
				if parses != before {
					t.Fatalf("%s was parsed again for its line sizes", path)
				}
				shared++
			}
			return nil
		})
	}
	if compared < 5000 || shared < 2000 {
		t.Fatalf("%d compared, %d from the shared parse", compared, shared)
	}
	t.Logf("%d compared, %d from the shared parse", compared, shared)
}
