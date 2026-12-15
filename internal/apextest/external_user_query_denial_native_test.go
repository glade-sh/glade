package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testreport"
)

// NATIVE a Guest user counting Case, a Guest user counting Lead and a Community user counting
// Lead each raise SecurityException "Access to entity '<Object>' denied" under runAs
// testdata/conformance/external_user_query_denial/org.tsv:2-7 istest 62.0 67.0
func TestExternalUserQueryDenialNativeConformance(t *testing.T) {
	const base = "testdata/conformance/external_user_query_denial"
	rows := readNativeTSV(t, filepath.Join(base, "org.tsv"))
	for _, api := range conformanceAPIs50Through68() {
		api := api
		runConformanceAPIVersion(t, api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			copyTree(t, filepath.Join(base, "project"), filepath.Join(root, "force-app/main/default/classes"), api)
			// The original capture varied the caller. The mixed-version rows in
			// sharing_access_version_grid confirm the helper's deployed API.
			copyTreePlain(t, filepath.Join(base, "project/PclMsgSupport.cls-meta.xml"), filepath.Join(root, "force-app/main/default/classes/PclMsgSupport.cls-meta.xml"))
			// The Sites feature seeds the Guest-type profile that a deployed site creates natively.
			writeFile(t, filepath.Join(root, "glade.yml"), "org:\n  features: [Sites]\n")
			copyTree(t, filepath.Join(base, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"), api)
			index := loadTestIndex(t, root)
			for _, class := range []string{"PclMsgGuestCaseTest", "PclMsgGuestLeadTest", "PclMsgCcLeadTest"} {
				want := ""
				for _, row := range rows {
					if row["id"] == class && row["api"] == api {
						_, want, _ = strings.Cut(row["outcome"], "Assertion Failed: ")
					}
				}
				if want == "" {
					t.Fatalf("no native row for %s %s", class, api)
				}
				run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "run", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
					t.Fatalf("%s: expected one asserted observation: %+v", class, run.Summary())
				}
				c := run.Suites[0].Cases[0]
				if c.ClassName != class || c.MethodName != "run" || c.Status != testreport.StatusFail || c.Problem.Type != "System.AssertException" {
					t.Fatalf("unexpected method result: %+v", c)
				}
				_, got, _ := strings.Cut(c.Problem.Message, "Assertion Failed: ")
				if api == "62.0" && class == "PclMsgCcLeadTest" {
					checkMixedCommunityLeadCapture(t, c.Problem.Type+": "+c.Problem.Message)
				}
				if got != want {
					t.Errorf("%s %s: Glade=%q native=%q", class, api, got, want)
				}
			}
		})
	}
}

func checkMixedCommunityLeadCapture(t *testing.T, got string) {
	t.Helper()
	rows := readNativeTSV(t, "testdata/conformance/sharing_access_version_grid/org.tsv")
	transports := map[string]bool{}
	for _, row := range rows {
		if row["probe"] == "PclMsgCcLeadTest.run" && row["api"] == "62.0" && row["helper_api"] == "67.0" {
			transports[row["transport_api"]] = true
			if got != row["observation"] {
				t.Errorf("mixed-version Lead count at REST %s: Glade=%q native=%q", row["transport_api"], got, row["observation"])
			}
		}
	}
	if !transports["62.0"] || !transports["67.0"] {
		t.Fatal("missing mixed-version Lead count capture")
	}
}

// The saved query's source version governs unfiltered Community Lead counts.
// The native rows include an administrator-owned Lead and mixed caller/helper controls.
func TestCommunityLeadCountSourceVersions(t *testing.T) {
	const base = "testdata/conformance/external_user_query_denial"
	rows := readNativeTSV(t, filepath.Join(base, "source_versions/org.tsv"))
	type observationKey struct {
		probe, source, helper, transport string
	}
	// Salesforce ran both REST transports for the 62.0 caller with the 67.0 helper.
	mixed62 := observationKey{"PclMsgCcLeadTest.run", "62.0", "67.0", "62.0"}
	mixed67 := observationKey{"PclMsgCcLeadTest.run", "62.0", "67.0", "67.0"}
	want := map[observationKey]bool{mixed62: true, mixed67: true}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		want[observationKey{"PclMsgCcLeadTest.run", api, api, api}] = true
		want[observationKey{"SeededLeadCount.run", api, api, "68.0"}] = true
	}
	if len(rows) != len(want) {
		t.Fatalf("want %d versioned observations and controls, got %d", len(want), len(rows))
	}
	var mixed62Observation, mixed67Observation string
	for _, row := range rows {
		api, helper := row["api"], row["helper_api"]
		key := observationKey{row["probe"], api, helper, row["transport_api"]}
		if !want[key] {
			t.Fatalf("unexpected or duplicate native observation: %+v", key)
		}
		delete(want, key)
		switch key {
		case mixed62:
			// REST 62.0 is capture provenance. The local runner can replay
			// the same caller and helper under the captured REST 67.0 context.
			mixed62Observation = row["observation"]
			continue
		case mixed67:
			mixed67Observation = row["observation"]
		}
		runtimeREST := key.transport
		if !storage.IsSupportedRESTAPIVersion(runtimeREST) {
			runtimeREST = "68.0"
		}
		class, method, found := strings.Cut(row["probe"], ".")
		if !found {
			t.Fatal("missing saved-test method")
		}
		t.Run(fmt.Sprintf("%s/%s/helper%s/capturedREST%s/runtimeREST%s", class, api, helper, key.transport, runtimeREST), func(t *testing.T) {
			root := t.TempDir()
			classes := filepath.Join(root, "force-app/main/default/classes")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			copyTree(t, filepath.Join(base, "project"), classes, api)
			copyTreePlain(t, filepath.Join(base, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"))
			meta := filepath.Join(base, "project/PclMsgSupport.cls-meta.xml")
			copyTree(t, meta, filepath.Join(classes, "PclMsgSupport.cls-meta.xml"), helper)
			if class == "SeededLeadCount" {
				for name, version := range map[string]string{"SeededLeadCount": "68.0", "LeadCountQuery": helper} {
					copyTreePlain(t, filepath.Join(base, "source_versions", name+".cls"), filepath.Join(classes, name+".cls"))
					copyTree(t, meta, filepath.Join(classes, name+".cls-meta.xml"), version)
				}
			}
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class}, SelectedMethod: method,
				RuntimeRESTAPIVersion: runtimeREST, NoDiskCache: true, Parallelism: 1,
			})
			if run.RuntimeRESTAPIVersion != runtimeREST {
				t.Fatalf("runtime REST API = %q, want %q", run.RuntimeRESTAPIVersion, runtimeREST)
			}
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one saved test: %+v", run.Summary())
			}
			c := run.Suites[0].Cases[0]
			if c.ClassName != class || c.MethodName != method || c.Status != testreport.StatusFail {
				t.Fatalf("unexpected method result: %+v", c)
			}
			problem := c.Problem
			if problem == nil || problem.Type+": "+problem.Message != row["observation"] {
				t.Fatalf("got %+v, want %q", problem, row["observation"])
			}
		})
	}
	if mixed62Observation != mixed67Observation {
		t.Errorf("mixed-source captures disagree: REST 62.0 = %q, REST 67.0 = %q", mixed62Observation, mixed67Observation)
	}
}
