package apextest

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// What an external user reads of the details of masters whose sharing differs
// inside and outside: Customer Community (XeCc), Customer Community Plus
// (XeCcp), Partner Community (XePc) and guest (XeGu) users, with a Standard
// User (XeSu) beside them. The masters have the declared external model
// Private, Read or ReadWrite, or none ("undeclared"); the details have one
// master or two, are details of a detail, or have an Account as master. An
// observation is "<master>=<flags>/<level>" as an administrator reads it for
// the user, then what differs: "self" for the user, and the row of a query with
// sharing (ws), in user mode (um) and with sharing in system mode (sm), where
// null means that the query does not return the record.
//
// Not compared, and unchanged by these rows: the masters themselves; details of
// a Contact (XeCdE); "wo", the query without sharing, where Salesforce reports
// the rights of the system and Glade those of the user.
//
// NATIVE portal-detail-access portal_detail_access/declared/org.tsv istest 50.0,62.0,67.0,68.0
// NATIVE portal-detail-access portal_detail_access/undeclared/org.tsv istest 50.0,62.0,67.0,68.0
func TestPortalDetailAccessMatchesNative(t *testing.T) {
	details := regexp.MustCompile(`^xe(\w\wd[ER]|Ad[ER]|J\w+|G\w+)$`)
	testMethod := regexp.MustCompile(`(?m)^ +@IsTest static void (\w+)\(\).*\n`)
	for _, shape := range []string{"declared", "undeclared"} {
		root := filepath.Join("testdata", "conformance", "portal_detail_access", shape)
		native := map[string]map[string]string{}
		for _, row := range readNativeTSV(t, filepath.Join(root, "org.tsv")) {
			if native[row["api"]] == nil {
				native[row["api"]] = map[string]string{}
			}
			native[row["api"]][row["id"]] = row["outcome"]
		}
		for _, api := range []string{"62.0", "67.0"} {
			// The rows of 50.0 are those of 62.0, and the rows of 68.0 those of 67.0.
			for same, other := range map[string]string{"50.0": "62.0", "68.0": "67.0"} {
				if len(native[same]) != 10 || !maps.Equal(native[same], native[other]) {
					t.Fatalf("%s: the rows of %s and %s differ", shape, same, other)
				}
			}
			t.Run(shape+"/"+api, func(t *testing.T) {
				project := t.TempDir()
				writeFile(t, filepath.Join(project, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
				// The Sites feature seeds the Guest-type profile that a deployed site creates natively.
				writeFile(t, filepath.Join(project, "glade.yml"), "org:\n  features: [Sites]\n")
				copyTree(t, filepath.Join(root, "project-scratch-def.json"), filepath.Join(project, "config", "project-scratch-def.json"), api)
				copyTree(t, filepath.Join(root, "force-app"), filepath.Join(project, "force-app"), api)
				var selected []string
				for class := range native[api] {
					selected = append(selected, class)
					// Only the methods that are compared run.
					path := filepath.Join(project, "force-app", "main", "default", "classes", class+".cls")
					source, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					writeFile(t, path, testMethod.ReplaceAllStringFunc(string(source), func(line string) string {
						if details.MatchString(testMethod.FindStringSubmatch(line)[1]) {
							return line
						}
						return ""
					}))
				}
				slices.Sort(selected)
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
						if !details.MatchString(method) {
							continue
						}
						want := portalDetailViews(outcome)
						if len(want) == 0 {
							t.Fatalf("%s.%s: native outcome without an observation: %s", class, method, outcome)
						}
						got := portalDetailViews(glade[class+"."+method])
						for observed, value := range want {
							compared++
							if got[observed] != value {
								t.Errorf("%s.%s %s = %q, want %q", class, method, observed, got[observed], value)
							}
						}
					}
				}
				if compared < 600 {
					t.Errorf("compared %d observations", compared)
				}
			})
		}
	}
}

// portalDetailViews spells out an observation: one entry per master and view.
// The masters that the org could not share are left out by both sides.
func portalDetailViews(message string) map[string]string {
	_, text, found := strings.Cut(message, "XE|")
	if !found {
		return nil
	}
	text, _, _ = strings.Cut(text, " skipped ")
	out, master := map[string]string{}, ""
	for _, token := range strings.Fields(text) {
		if name, value, ok := strings.Cut(token, "="); ok {
			master = name
			for _, view := range []string{"asked", "self", "ws", "um", "sm"} {
				out[master+" "+view] = value
			}
		} else if view, value, ok := strings.Cut(token, ":"); ok && view != "wo" {
			out[master+" "+view] = value
		}
	}
	return out
}
