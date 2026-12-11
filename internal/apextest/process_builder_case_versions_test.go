package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

// Original API 62 and 67 classes share the fixture index. For other APIs,
// stage one extra class pair and reuse the resulting index for consecutive rows.
func processBuilderCaseIndex(t *testing.T, root, class, suffix string) func(*testing.T, string) (typesys.Index, string) {
	t.Helper()
	index := loadTestIndex(t, root)
	dir := filepath.Join(root, "force-app/main/default/classes")
	var staged string
	return func(t *testing.T, api string) (typesys.Index, string) {
		t.Helper()
		target := class + strings.TrimSuffix(api, ".0")
		next := target
		if api == "62.0" || api == "67.0" {
			next = ""
		}
		if next == staged {
			return index, target + suffix
		}
		for _, role := range []string{"", "Test"} {
			if staged != "" {
				path := filepath.Join(dir, staged+role+".cls")
				for _, extension := range []string{"", "-meta.xml"} {
					if err := os.Remove(path + extension); err != nil {
						t.Fatal(err)
					}
				}
			}
			if next != "" {
				source, err := os.ReadFile(filepath.Join(dir, class+"67"+role+".cls"))
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(dir, next+role+".cls")
				body := strings.NewReplacer(class+"67", target, "api=67.0", "api="+api).Replace(string(source))
				writeFile(t, path, body)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}
		}
		index = loadTestIndex(t, root)
		staged = next
		return index, target + suffix
	}
}
