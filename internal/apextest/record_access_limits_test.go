package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE record_access_limit/org.tsv:2-5 istest 50.0,62.0,67.0,68.0.
// Administrators and projects without permission files keep the local result.
func TestRecordAccessFilterLimit(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "record_access_limit")
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	if len(rows) != 4 {
		t.Fatalf("got %d versions", len(rows))
	}
	const legacy = "sizes 199=199/199;200=200/200;duplicate=200/200;201=201/201;202=202/202;limit=1"
	for _, r := range rows {
		api := r["api"]
		_, native, ok := strings.Cut(r["outcome"], "; standard=Fail System.AssertException: Assertion Failed: ")
		if !ok || r["compiled"] != "true" || r["class_api"] != api {
			t.Fatalf("invalid capture at %s", api)
		}
		for _, project := range []string{"configured", "plain"} {
			root := profileAccessProject(t, dir, "", api)
			want := legacy
			if project == "configured" {
				writeFile(t, filepath.Join(root, "force-app/main/default/permissionsets/Empty.permissionset-meta.xml"), `<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata"><label>Empty</label></PermissionSet>`)
				want = native
			}
			for _, tier := range []string{"interpreter", "bound"} {
				t.Run(api+"/"+project+"/"+tier, func(t *testing.T) {
					defer vm.SetBoundTier(tier == "bound")()
					compareMessages(t, deployedProfileMessages(t, root), map[string]string{"own": legacy, "standard": want})
				})
			}
		}
	}
}
