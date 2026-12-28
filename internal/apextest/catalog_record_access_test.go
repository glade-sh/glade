package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE catalog_deletes/org.tsv:2-5 istest 50.0,62.0,67.0,68.0.
func TestCatalogDeleteAccess(t *testing.T) {
	compareCatalogDeletes(t, "catalog_deletes", "compare")
}

func compareCatalogDeletes(t *testing.T, family, method string) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	if len(rows) != 4 {
		t.Fatalf("got %d versions", len(rows))
	}
	for _, row := range rows {
		api := row["api"]
		root := profileAccessProject(t, dir, "", api)
		writeFile(t, filepath.Join(root, "force-app/main/default/permissionsets/Empty.permissionset-meta.xml"), `<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata"><label>Empty</label></PermissionSet>`)
		want := strings.TrimPrefix(row["outcome"], method+"=Fail System.AssertException: Assertion Failed: ")
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				got := deployedProfileMessages(t, root)[method]
				actual, expected := strings.Split(got, " | "), strings.Split(want, " | ")
				if len(actual) != len(expected) {
					t.Fatalf("%s: %s", method, got)
				}
				for i, value := range expected {
					if value != actual[i] {
						t.Errorf("%s result %d got %q want %q", method, i, actual[i], value)
					}
				}
			})
		}
	}
}

// NATIVE direct_deletes/org.tsv:2-5 istest 50.0,62.0,67.0,68.0.
func TestDirectDeleteAccess(t *testing.T) {
	compareCatalogDeletes(t, "direct_deletes", "direct")
}
