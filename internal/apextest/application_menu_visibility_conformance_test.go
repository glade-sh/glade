package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestApplicationMenuVisibilityNativeConformance(t *testing.T) {
	runApplicationMenuConformance(t, "application_menu_visibility", "MenuInventoryProbe", "InventoryObservationException", 10, []string{"all_rows", "narrow_rows", "filtered_rows"}, []string{
		"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0",
		"60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0",
	})
}

func TestApplicationMenuSharingNativeConformance(t *testing.T) {
	runApplicationMenuConformance(t, "application_menu_sharing", "MenuInventorySharingProbe", "InventorySharingObservationException", 2, []string{"list_size", "count"}, []string{"62.0", "67.0", "68.0"})
}

func TestApplicationMenuMemoryCacheRefreshesMetadata(t *testing.T) {
	const api = "67.0"
	const fixture = "testdata/conformance/application_menu_visibility"
	const visible = "OBS{SampleDesk|Sample Desk|TabSet;SampleDesk|Sample Desk|TabSet;SampleDesk|Sample Desk|TabSet}"
	const hidden = "OBS{absent;absent;absent}"
	for _, tc := range []struct {
		name   string
		method string
		edit   func(t *testing.T, app, grant string)
	}{
		{
			name:   "classic to lightning",
			method: "hiddenApp",
			edit: func(t *testing.T, app, _ string) {
				copyTree(t, filepath.Join(fixture, "SampleDesk.app-meta.xml"), app, api)
			},
		},
		{
			name:   "app grant to tab grant",
			method: "visibleApp",
			edit: func(t *testing.T, _, grant string) {
				copyTree(t, filepath.Join(fixture, "tab-only.permissionset-meta.xml"), grant, api)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(InvalidateRuntimeCaches)
			t.Cleanup(ResetPerfCounters)
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			md := filepath.Join(root, "force-app/main/default")
			app := filepath.Join(md, "applications/SampleDesk.app-meta.xml")
			grant := filepath.Join(md, "permissionsets/MenuProbeGrant.permissionset-meta.xml")
			copyTree(t, filepath.Join(fixture, "app-only.permissionset-meta.xml"), grant, api)
			if tc.method == "hiddenApp" {
				data, err := os.ReadFile(filepath.Join(fixture, "SampleDesk.app-meta.xml"))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, app, strings.Replace(string(data), "<uiType>Lightning</uiType>", "<uiType>Classic</uiType>", 1))
			} else {
				copyTree(t, filepath.Join(fixture, "SampleDesk.app-meta.xml"), app, api)
			}
			class := filepath.Join(md, "classes/MenuInventoryProbe.cls")
			copyTree(t, filepath.Join(fixture, "MenuInventoryProbe.cls"), class, api)
			writeFile(t, class+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
			index := loadTestIndex(t, root)
			opts := Options{SelectedClasses: []string{"MenuInventoryProbe"}, SelectedMethod: tc.method, Parallelism: 1, PerfCounters: true, NoDiskCache: true}
			run := func(stage, want string) {
				t.Helper()
				result := Run(index, opts)
				if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
					t.Fatalf("%s: expected one named Apex test", stage)
				}
				observed := result.Suites[0].Cases[0].Problem
				if observed == nil || observed.Type != "MenuInventoryProbe.InventoryObservationException" || observed.Message != want {
					t.Errorf("%s: want %s, Glade %+v", stage, want, observed)
				}
			}
			run("initial", visible)
			ResetPerfCounters()
			run("warm before edit", visible)
			if SnapshotPerfCounters().Phases.MemoryCacheHits == 0 {
				t.Fatal("warm run did not hit runtime memory cache")
			}
			tc.edit(t, app, grant)
			run("warm after edit", hidden)
			InvalidateRuntimeCaches()
			run("cold after edit", hidden)
		})
	}
}

func TestApplicationMenuUnreadableMetadataDoesNotBlockUnrelatedTest(t *testing.T) {
	for _, tc := range []struct {
		name string
		path string
	}{
		{"application", "applications/Missing.app-meta.xml"},
		{"unassigned permission set", "permissionsets/Missing.permissionset-meta.xml"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			md := filepath.Join(root, "force-app/main/default")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, filepath.Join(md, "classes/UnrelatedTest.cls"), `@IsTest
private class UnrelatedTest {
    @IsTest static void passes() {
        System.assertEquals(2, 1 + 1);
    }
}`)
			path := filepath.Join(md, tc.path)
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("missing-target", path); err != nil {
				t.Fatal(err)
			}

			result := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"UnrelatedTest"}, NoDiskCache: true})
			if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
				t.Fatal("expected one named Apex test")
			}
			test := result.Suites[0].Cases[0]
			if test.Status != testreport.StatusPass {
				t.Fatalf("unrelated Apex test status = %s, want pass, problem: %+v", test.Status, test.Problem)
			}
		})
	}
}

func runApplicationMenuConformance(t *testing.T, family, className, exceptionName string, caseCount int, columns, apis []string) {
	t.Helper()
	const metadata = "testdata/conformance/application_menu_visibility"
	fixture := filepath.Join("testdata/conformance", family)
	cases := map[string]map[string]string{}
	for _, c := range readNativeTSV(t, filepath.Join(fixture, "cases.tsv")) {
		cases[c["case"]] = c
	}
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(cases) != caseCount {
		t.Fatalf("incomplete capture: %d cases, want %d", len(cases), caseCount)
	}
	rowsByAPI := make(map[string]map[string]bool, len(apis))
	for _, api := range apis {
		rowsByAPI[api] = map[string]bool{}
	}
	for _, row := range rows {
		api, name := row["api"], row["case"]
		if rowsByAPI[api] == nil || cases[name] == nil {
			t.Fatalf("invalid native row %v", row)
		}
		if rowsByAPI[api][name] {
			t.Fatalf("duplicate case %s at API %s", name, api)
		}
		rowsByAPI[api][name] = true
	}
	for api, observed := range rowsByAPI {
		if len(observed) != caseCount {
			t.Fatalf("incomplete capture at %s: %d rows, want %d", api, len(observed), caseCount)
		}
	}
	for _, row := range rows {
		t.Run(row["case"]+"/"+row["api"], func(t *testing.T) {
			c := cases[row["case"]]
			root := t.TempDir()
			md := filepath.Join(root, "force-app/main/default")
			api := row["api"]
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"","sourceApiVersion":"`+api+`"}`)
			if c["application"] == "installed" {
				copyTree(t, filepath.Join(metadata, "SampleDesk.app-meta.xml"), filepath.Join(md, "applications/SampleDesk.app-meta.xml"), api)
			}
			if ps := c["permission_set"]; ps != "none" {
				copyTree(t, filepath.Join(metadata, ps+".permissionset-meta.xml"), filepath.Join(md, "permissionsets/MenuProbeGrant.permissionset-meta.xml"), api)
			}
			if vis := c["profile_visibility"]; vis != "omitted" {
				profile := "Standard"
				if c["profile"] == "System Administrator" {
					profile = "Admin"
				}
				copyTree(t, filepath.Join(metadata, vis+".profile-meta.xml"), filepath.Join(md, "profiles", profile+".profile-meta.xml"), api)
			}
			source, err := os.ReadFile(filepath.Join(fixture, className+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(md, "classes", className+".cls")
			writeFile(t, path, strings.ReplaceAll(string(source), "'Standard User'", "'"+c["profile"]+"'"))
			writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			result := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{className}, SelectedMethod: c["method"], NoDiskCache: true})
			if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
				t.Fatal("expected one named Apex test")
			}
			test := result.Suites[0].Cases[0]
			observations := make([]string, 0, len(columns))
			for _, column := range columns {
				observations = append(observations, row[column])
			}
			want := "OBS{" + strings.Join(observations, ";") + "}"
			if test.MethodName != c["method"] || test.Problem == nil || test.Problem.Type != className+"."+exceptionName || test.Problem.Message != want {
				t.Fatalf("%s: native %s, Glade %+v", test.MethodName, want, test.Problem)
			}
		})
	}
}
