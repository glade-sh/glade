package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdminFieldDescribeNativeConformance(t *testing.T) {
	base := filepath.Join("testdata", "conformance")
	fixture := filepath.Join(base, "admin_field_describe")
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 36 {
		t.Fatalf("got %d native rows, want 30 describe cells and six replay cells", len(rows))
	}
	seen := map[string]bool{}
	for _, row := range rows {
		key := strings.Join([]string{row["behavior"], row["source_api"], row["setup"], row["pass"]}, "/")
		if seen[key] {
			t.Fatalf("duplicate native row %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			if row["behavior"] == "api59_text_replay" {
				testAdminFieldDescribeReplay(t, base, row)
				return
			}
			api := row["source_api"]
			major := strings.TrimSuffix(api, ".0")
			root := t.TempDir()
			dest := filepath.Join(root, "force-app", "main", "default")
			writeFile(t, filepath.Join(root, "sfdx-project.json"),
				`{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			copyTree(t, filepath.Join(base, "admin_optional_field_api_matrix", "project", "force-app", "main", "default", "objects"),
				filepath.Join(dest, "objects"), api)
			if row["setup"] == "profile-grant" {
				copyTree(t, filepath.Join(fixture, "Admin.profile-meta.xml"),
					filepath.Join(dest, "profiles", "Admin.profile-meta.xml"), api)
			}
			writeApex := func(folder, template, destination, kind, route, field string) {
				t.Helper()
				body, err := os.ReadFile(filepath.Join(fixture, "apex", template))
				if err != nil {
					t.Fatal(err)
				}
				source := strings.NewReplacer("ROUTE", route, "APIVER", major, "FIELD_TOKEN", field,
					"'capture'", "'"+row["observed"]+"'").Replace(string(body))
				path := filepath.Join(dest, folder, destination)
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", "<"+kind+"><apiVersion>"+api+"</apiVersion><status>Active</status></"+kind+">")
			}

			var class string
			switch row["behavior"] {
			case "trigger_describe":
				class = "FlsTrigger" + major + "Test"
				writeApex("triggers", "FlsBeforeInsert.trigger", "FlsBeforeInsert"+major+".trigger", "ApexTrigger", "", "")
				writeApex("classes", "FlsTriggerHelper.cls", "FlsTriggerHelper"+major+".cls", "ApexClass", "", "")
				writeApex("classes", "FlsTriggerTest.cls", class+".cls", "ApexClass", "", "")
			case "md_describe":
				copyTree(t, filepath.Join(fixture, "objects"), filepath.Join(dest, "objects"), api)
				class = "FlsMasterDetail" + major + "Test"
				writeApex("classes", "FlsDirectTest.cls", class+".cls", "ApexClass", "MasterDetail", "FlsDetail__c.Master__c")
			case "direct_describe":
				class = "FlsDirect" + major + "Test"
				writeApex("classes", "FlsDirectTest.cls", class+".cls", "ApexClass", "Direct", "CapObj__c.Optional__c")
			default:
				t.Fatalf("unknown native behavior: %q", row["behavior"])
			}
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("want one native probe result, got %+v", run.Summary())
			}
			if problem := run.Suites[0].Cases[0].Problem; problem != nil {
				t.Fatal(problem.Message)
			}
		})
	}
}

func testAdminFieldDescribeReplay(t *testing.T, base string, row map[string]string) {
	t.Helper()
	const id = "C168RP_075"
	const class = "C168C168RP075Test"
	var data struct{ Rows []replayDescribeRow }
	body, err := os.ReadFile(filepath.Join(base, "replay_describe", "ordinary_controls.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(body, &data); err != nil {
		t.Fatal(err)
	}
	var route replayDescribeRoute
	for _, candidate := range data.Rows {
		if candidate.ID == id {
			route = candidate.Routes["isTest"]
			break
		}
	}
	if route.Classes[class] == "" {
		t.Fatal("missing captured replay source")
	}
	api := row["source_api"]
	index := replayDescribeIndex(t, "ordinary_controls", api, route.Classes)
	root := index.Project.Root
	dest := filepath.Join(root, "force-app", "main", "default")
	if err := os.Remove(filepath.Join(root, "glade.yml")); err != nil {
		t.Fatal(err)
	}
	switch row["setup"] {
	case "default":
		if err := os.Remove(filepath.Join(dest, "permissionsets", "C168A5900000000Access.permissionset-meta.xml")); err != nil {
			t.Fatal(err)
		}
	case "deployed-unassigned":
	case "profile-grant":
		copyTree(t, filepath.Join(base, "sharing_access_versions", "unassigned_field_describe", "Admin.profile-meta.xml"),
			filepath.Join(dest, "profiles", "Admin.profile-meta.xml"), api)
	default:
		t.Fatalf("unknown replay configuration: %q", row["setup"])
	}

	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("want one native replay result, got %+v", run.Summary())
	}
	problem := run.Suites[0].Cases[0].Problem
	if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
		t.Fatalf("missing replay observation: %+v", problem)
	}
	const marker = "E15_RESULT|" + id + "|"
	_, payload, found := strings.Cut(problem.Message, marker)
	want := `{"value":"` + row["observed"] + `"}`
	if !found || payload != want {
		t.Fatalf("native payload %s, Glade %s", want, problem.Message)
	}
}
