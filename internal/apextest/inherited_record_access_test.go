package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE inherited_record_access/org.tsv:2-5 istest 50.0,62.0,67.0,68.0.
func TestInheritedRecordAccess(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "inherited_record_access")
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	if len(rows) != 4 {
		t.Fatalf("got %d versions", len(rows))
	}
	for _, row := range rows {
		api := row["api"]
		root := profileAccessProject(t, dir, "", api)
		writeFile(t, filepath.Join(root, "glade.yml"), "org:\n  hierarchyAccessObjects: [JgNO__c, JgGG__c, JgGE__c]\n")
		want := strings.TrimPrefix(row["outcome"], "levels=Fail System.AssertException: Assertion Failed: ")
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				compareMessages(t, deployedProfileMessages(t, root), map[string]string{"levels": want})
			})
		}
	}
}

// NATIVE linked_object_access/org.tsv:2-5 istest 50.0,62.0,67.0,68.0.
// Compare read grants and both query forms independently of write flags.
func TestLinkedObjectReads(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "linked_object_access")
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	if len(rows) != 4 {
		t.Fatalf("got %d versions", len(rows))
	}
	for _, row := range rows {
		api := row["api"]
		root := profileAccessProject(t, dir, "", api)
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				got := deployedProfileMessages(t, root)
				for _, observation := range strings.Split(row["outcome"], "; ") {
					method, native, ok := strings.Cut(observation, "=Fail System.AssertException: Assertion Failed: grant ")
					if !ok {
						t.Fatalf("bad observation %s", observation)
					}
					actual := strings.Split(strings.TrimPrefix(got[method], "grant "), " | ")
					want := strings.Split(native, " | ")
					if len(actual) != len(want) {
						t.Fatalf("%s got %v", method, actual)
					}
					for i, s := range want {
						w, g := strings.Fields(s), strings.Fields(actual[i])
						if len(g) < 3 || g[0] != w[0] || g[1][0] != w[1][0] || g[2][0] != w[2][0] || linkedQueryResults(s) != linkedQueryResults(actual[i]) {
							t.Errorf("%s got %s want read and query flags of %s", method, actual[i], s)
						}
					}
				}
			})
		}
	}
}

// Keep the two query outcomes in order. Message text is covered separately
// by the SECURITY_ENFORCED and USER_MODE query captures.
func linkedQueryResults(observation string) string {
	var results []string
	for _, word := range strings.Fields(observation) {
		if word == "ok" || strings.HasPrefix(word, "System.") {
			results = append(results, word)
		}
	}
	return strings.Join(results, " ")
}
