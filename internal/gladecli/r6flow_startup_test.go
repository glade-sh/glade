package gladecli

import (
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const r6APIGateMessage = "R6_Permission: Property 'customErrors' not valid in version 50.0"

func copyR6FlowProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	src := filepath.Join("..", "apextest", "testdata", "conformance", "r6flow_expiry", "api62")
	if err := copySelectionFixture(src, root); err != nil {
		t.Fatal(err)
	}
	return root
}

func lowerR6FlowPackageAPI(t *testing.T, root string) {
	t.Helper()
	path := filepath.Join(root, "sfdx-project.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, path, strings.Replace(string(raw), "62.0", "50.0", 1))
}

func TestBoundDBRejectsFlowPackageVersionWithoutDeletingRule(t *testing.T) {
	for _, mode := range []string{"explicit", "implicit"} {
		t.Run(mode, func(t *testing.T) {
			root := copyR6FlowProject(t)
			path := filepath.Join(t.TempDir(), "org.db")
			store, _, err := openDBStore(io.Discard, path, root)
			if err != nil {
				t.Fatal(err)
			}
			original, binding, bound, err := store.LoadWithProjectBinding()
			if closeErr := store.Close(); closeErr != nil {
				t.Fatal(closeErr)
			}
			wantRules := original.Objects["Opportunity"].Definition.FlowRules
			if err != nil || !bound || len(wantRules) != 1 || wantRules[0].Name != "R6_Permission" {
				t.Fatalf("initial bound org rules = %v, bound = %v, load error = %v", wantRules, bound, err)
			}

			lowerR6FlowPackageAPI(t, root)
			reopenRoot := root
			if mode == "implicit" {
				reopenRoot = "."
			}
			reopened, _, err := openDBStore(io.Discard, path, reopenRoot)
			if reopened != nil {
				_ = reopened.Close()
			}
			if err == nil || !strings.Contains(err.Error(), r6APIGateMessage) {
				t.Errorf("reopen error = %v, want %q", err, r6APIGateMessage)
			}
			store, err = storage.OpenSQLite(path)
			if err != nil {
				t.Fatal(err)
			}
			saved, gotBinding, bound, err := store.LoadWithProjectBinding()
			if closeErr := store.Close(); closeErr != nil {
				t.Fatal(closeErr)
			}
			if err != nil || !bound || !reflect.DeepEqual(gotBinding, binding) {
				t.Fatalf("binding changed after reopening: bound=%v, load error=%v", bound, err)
			}
			if got := saved.Objects["Opportunity"].Definition.FlowRules; !reflect.DeepEqual(got, wantRules) {
				t.Fatalf("saved rules changed after reopening: got %v, want %v", got, wantRules)
			}
		})
	}
}
