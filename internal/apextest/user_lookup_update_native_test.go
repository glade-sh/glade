package apextest

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE user_lookup_update/org.tsv:2-5 istest 50.0,62.0,67.0,68.0. An update
// that names a parent the user cannot read, or a master the user cannot edit,
// is refused. Keeping the stored value is not. gaps.tsv: Glade also refuses a
// move to another master the user owns (det_mine), saves the system-mode
// update that Salesforce refuses, and words two refusals differently.
func TestUserLookupUpdateNative(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "user_lookup_update")
	ids := regexp.MustCompile(`\b[a-zA-Z0-9]{15}([a-zA-Z0-9]{3})?\b`)
	probes := func(message string) map[string]string {
		_, result, _ := strings.Cut(message, "RESULT => ")
		out := map[string]string{}
		for _, part := range strings.Split(result, " | ") {
			key, value, ok := strings.Cut(part, "=")
			if ok {
				out[key] = value
			}
		}
		return out
	}
	gaps := map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "gaps.tsv")) {
		gaps[row["api"]+" "+row["probe"]] = row["glade"]
	}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		api, native := row["api"], probes(row["outcome"])
		if len(native) < 18 {
			t.Fatalf("%s: %d native probes", api, len(native))
		}
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
		base := filepath.Join("force-app", "main", "default")
		for _, sub := range []string{"objects", "permissionsets"} {
			copyTreePlain(t, filepath.Join(dir, base, sub), filepath.Join(root, base, sub))
		}
		path := filepath.Join(base, "classes", "LkuProbe.cls")
		copyTreePlain(t, filepath.Join(dir, path), filepath.Join(root, path))
		writeFile(t, filepath.Join(root, path+"-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
		index := loadTestIndex(t, root)
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				report := Run(index, Options{SelectedClasses: []string{"LkuProbe"}, Parallelism: 1, NoDiskCache: true})
				var message, stack string
				for _, suite := range report.Suites {
					for _, c := range suite.Cases {
						if c.Problem != nil {
							message, stack = c.Problem.Message, c.Problem.ApexStackTrace
						}
					}
				}
				got := probes(message)
				if len(got) == 0 {
					t.Fatalf("no result: %.400s\n%s", message, stack)
				}
				for key, want := range native {
					value := ids.ReplaceAllStringFunc(got[key], func(s string) string {
						if strings.ContainsAny(s, "0123456789") {
							return "[ID]"
						}
						return s
					})
					gap := api + " " + key
					switch {
					case value == want && gaps[gap] != "":
						t.Errorf("%s matches now, remove its gap", gap)
					case value != want && value != gaps[gap]:
						t.Errorf("%s: got %q, want %q", gap, value, want)
					}
				}
			})
		}
	}
}
