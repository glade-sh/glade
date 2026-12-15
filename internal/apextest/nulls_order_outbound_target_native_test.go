package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestOutboundTargetAvailabilityNativeConformance(t *testing.T) {
	for _, family := range []string{"nulls_order_outbound_target", "nulls_order_outbound_target_boundary"} {
		t.Run(family, func(t *testing.T) {
			dir := filepath.Join("testdata", "conformance", family)
			definition, err := os.ReadFile(filepath.Join(dir, "scratch-def.json"))
			if err != nil {
				t.Fatal(err)
			}
			f, err := os.Open(filepath.Join(dir, "org.tsv"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			reader := csv.NewReader(f)
			reader.Comma = '\t'
			rows, err := reader.ReadAll()
			if err != nil {
				t.Fatal(err)
			}
			const retainedRows = 14
			if len(rows) != 1+retainedRows+2*19 {
				t.Fatalf("native rows = %d, want %d", len(rows), 1+retainedRows+2*19)
			}
			nativeByAPI := make(map[string][]map[string]any)
			for _, row := range rows[1:] {
				var observation map[string]any
				if err := json.Unmarshal([]byte(row[1]), &observation); err != nil {
					t.Fatal(err)
				}
				nativeByAPI[row[0]] = append(nativeByAPI[row[0]], observation)
			}
			for version := 50; version <= 68; version++ {
				api := fmt.Sprintf("%d.0", version)
				rows := nativeByAPI[api]
				wantRows := 2
				if version <= 62 || version == 67 {
					wantRows++ // This API also has an observation from the retained capture.
				}
				if len(rows) != wantRows {
					t.Fatalf("API %s has %d native observations, want %d", api, len(rows), wantRows)
				}
				t.Run(api, func(t *testing.T) {
					var problem *testreport.Problem
					if version <= 62 {
						problem = runTier2DMLProbeWithScratchDefinition(t, filepath.Join(dir, "classes"), api, "OutboundProbe62", "probe", string(definition))
					} else {
						problem = runOutboundTargetWithTemplates(t, dir, api, definition, family == "nulls_order_outbound_target")
					}
					if problem == nil || problem.Type != "System.AssertException" {
						t.Fatalf("missing native outbound observation: %+v", problem)
					}
					got := tier2DMLCapture(t, problem.Message)["rows"]
					for i, want := range rows {
						if !reflect.DeepEqual(got, want) {
							t.Errorf("observation %d: native=%v, Glade=%v", i+1, want, got)
						}
					}
				})
			}
		})
	}
}

func runOutboundTargetWithTemplates(t *testing.T, dir, api string, definition []byte, loyaltyPermissions bool) *testreport.Problem {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(definition))
	const class = "OutboundProbe67"
	body, err := os.ReadFile(filepath.Join(dir, "classes", class+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "force-app/main/default/classes", class+".cls"), string(body))
	index := loadTestIndex(t, root)
	org := projectConformanceOrg(t, index, api)
	org = org.Clone()

	// The saved native tests use SeeAllData to read the 16 stock templates
	// provisioned in their scratch org. An offline fixture supplies those rows.
	const templates = "OutboundEngagementTmplView"
	storage.EnsureStandardObject(&org, templates)
	view := org.Objects[templates]
	view.Records = make(map[storage.ID]storage.Record, 16)
	for i := 1; i <= 16; i++ {
		id := storage.ID(fmt.Sprintf("%s%012d", view.Definition.KeyPrefix, i))
		view.Records[id] = storage.Record{ID: id, Object: templates}
	}
	org.Objects[templates] = view
	if loyaltyPermissions {
		sets := org.Objects["PermissionSet"]
		assignments := org.Objects["PermissionSetAssignment"]
		for i, name := range []string{"LoyaltyAdmin", "ManageLoyaltyPrograms", "LoyaltyProgramConfigurationUser"} {
			setID := storage.ID(fmt.Sprintf("0PS%012d", 100+i))
			sets.Records[setID] = storage.Record{ID: setID, Object: "PermissionSet", Fields: map[string]storage.Value{
				"Name": storage.StringValue(name), "IsCustom": storage.BooleanValue(false),
			}}
			id := storage.ID(fmt.Sprintf("0Pa%012d", 100+i))
			assignments.Records[id] = storage.Record{ID: id, Object: "PermissionSetAssignment", Fields: map[string]storage.Value{
				"AssigneeId": storage.IDValue(storage.DefaultUserID), "PermissionSetId": storage.IDValue(setID),
			}}
		}
	}

	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	machine := runner.newMachine()
	machine.EnableTestContext()
	machine.SetTestSeeAllData(true)
	cases := Discover(index, Options{SelectedClasses: []string{class}, SelectedMethod: "probe"})
	if len(cases) != 1 {
		t.Fatalf("found %d outbound probe methods, want 1", len(cases))
	}
	methods, methodErrors := compileTestMethods(cases)
	programs, programErrors := compileTestInvokePrograms(cases)
	tc := cases[0]
	key := testCaseKey(tc)
	if methodErrors[key] != nil || programErrors[key] != nil {
		t.Fatalf("saved outbound probe did not compile: %v %v", methodErrors[key], programErrors[key])
	}
	if err := machine.RegisterMethod(methods[key]); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.ExecuteInClass(programs[key], tc.ClassName); err != nil {
		return problemFromError(err, tc)
	}
	return nil
}
