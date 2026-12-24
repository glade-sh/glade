package apextest

import (
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The details of masters that something other than ownership, a sharing model or
// a share to the user himself opens: a share to a public group of the user, a
// queue of the user as the owner, a sharing set, a role above that of the
// owner, and on an Account a Contact, Case or Opportunity of the user. The
// users are Customer Community (XhCc), Customer Community Plus (XhCcp), Partner
// Community (XhPc) and Standard (XhSu) users. An observation is
// "<grant>=<record>:<rows of a query with sharing><MaxAccessLevel>", record m
// for the master, Ed and Rd for the detail of somebody else that needs read and
// write or only read access to the master, Ei and Ri for one the user inserted.
//
// Not compared: the masters themselves; XhO__c, which an owner sharing rule
// opens that no loader follows (its own details are only checked to stay
// visible); and a role above the owner of a custom object, which the project
// has to enable (org.hierarchyAccessObjects).
//
// NATIVE granted-master-detail portal_detail_access/granted/org.tsv istest 50.0,62.0,67.0,68.0
func TestGrantedMasterDetailMatchesNative(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "portal_detail_access", "granted")
	native := map[string]map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(root, "org.tsv")) {
		if native[row["api"]] == nil {
			native[row["api"]] = map[string]string{}
		}
		native[row["api"]][row["id"]] = row["outcome"]
	}
	for same, other := range map[string]string{"50.0": "62.0", "68.0": "67.0"} {
		if len(native[same]) != 4 || !maps.Equal(native[same], native[other]) {
			t.Fatalf("the rows of %s and %s differ", same, other)
		}
	}
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			project := t.TempDir()
			writeFile(t, filepath.Join(project, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			copyTree(t, filepath.Join(root, "project-scratch-def.json"), filepath.Join(project, "config", "project-scratch-def.json"), api)
			copyTree(t, filepath.Join(root, "force-app"), filepath.Join(project, "force-app"), api)
			selected := slices.Sorted(maps.Keys(native[api]))
			run := Run(loadTestIndex(t, project), Options{SelectedClasses: selected, NoDiskCache: true, Parallelism: 1})
			glade := map[string]string{}
			for _, suite := range run.Suites {
				for _, test := range suite.Cases {
					if test.Problem != nil {
						glade[suite.Name+"."+test.MethodName] = test.Problem.Message
					}
				}
			}
			compared := 0
			for _, class := range selected {
				for _, part := range strings.Split(native[api][class], "; ") {
					method, outcome, _ := strings.Cut(part, "=")
					want, refused := grantedMasterViews(outcome)
					got, _ := grantedMasterViews(glade[class+"."+method])
					if len(want) == 0 || len(got) == 0 {
						t.Fatalf("%s.%s: no observation: %s", class, method, glade[class+"."+method])
					}
					for observed, value := range want {
						way, record, _ := strings.Cut(observed, " ")
						switch {
						case record == "m", refused[way], way == "below" && method != "account" && class == "XhSuTest":
							continue
						case method == "xho":
							if strings.HasSuffix(record, "i") && strings.HasPrefix(value, "1") && !strings.HasPrefix(got[observed], "1") {
								t.Errorf("%s.%s %s = %q, want it visible as %q", class, method, observed, got[observed], value)
							}
							continue
						}
						compared++
						if got[observed] != value {
							t.Errorf("%s.%s %s = %q, want %q", class, method, observed, got[observed], value)
						}
					}
				}
			}
			if compared < 230 {
				t.Errorf("compared %d observations", compared)
			}
		})
	}
}

// grantedMasterViews spells out an observation, and the grants that the org
// refused to set up.
func grantedMasterViews(message string) (views map[string]string, refused map[string]bool) {
	_, text, found := strings.Cut(message, "XH ")
	if !found {
		return nil, nil
	}
	text, notes, _ := strings.Cut(text, " notes ")
	views, refused = map[string]string{}, map[string]bool{}
	for _, token := range strings.Fields(text) {
		way, records, _ := strings.Cut(token, "=")
		for _, record := range strings.Split(records, ",") {
			name, value, _ := strings.Cut(record, ":")
			views[way+" "+name] = value
		}
	}
	for _, note := range regexp.MustCompile(`(\w+?)(?:Share)?:\w+`).FindAllStringSubmatch(notes, -1) {
		refused[note[1]] = true
	}
	return views, refused
}
