package apextest

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestTier2ProfilePermissionCatalogNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/profile_permissions_system_administrator/tier2"
	classes := tier2ProbeClasses(t, dir)
	for _, name := range []string{"orchestration.tsv", "fieldservice.tsv"} {
		for _, row := range tier2NativeRows(t, filepath.Join(dir, name)) {
			t.Run(row[0]+"/"+row[1], func(t *testing.T) {
				_, method, _ := strings.Cut(row[0], "profile-permission-isolation-")
				want := tier2NativeObservation(t, row[3])
				_, problem := runTier2SavedProbe(t, row[1], classes, "OracleProfilePermissionIsolation", method)
				if problem == nil || problem.Type != want.Exception || problem.ResultMessage() != want.Message {
					t.Fatalf("Glade %v; native %s %q", problem, want.Exception, want.Message)
				}
			})
		}
	}
	seen := map[string]bool{}
	for _, row := range tier2NativeRows(t, filepath.Join(dir, "org.tsv")) {
		key := row[1] + "/" + row[4]
		if seen[key] {
			t.Fatalf("duplicate native row %s", key)
		}
		seen[key] = true
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			var native struct {
				Debug []struct {
					Kind        string          `json:"kind"`
					Fields      map[string]bool `json:"named_in_list"`
					ListedCount int             `json:"listed_count"`
					Counters    []string        `json:"counters"`
				} `json:"debug_projection"`
				Status string `json:"status"`
			}
			if err := json.Unmarshal([]byte(row[5]), &native); err != nil || len(native.Debug) == 0 || native.Status != "pass" {
				t.Fatalf("invalid native inventory: %v: %s", err, row[5])
			}
			class, method, _ := strings.Cut(row[4], ".")
			check := func(t *testing.T, shape string) {
				t.Helper()
				debug, problem := runTier2SavedProbeWithShape(t, row[1], classes, class, method, shape)
				if problem != nil {
					t.Fatalf("native inventory query succeeded: Glade %v", problem)
				}
				for _, expected := range native.Debug {
					var fields []string
					found := false
					for _, line := range debug {
						if expected.Kind == "C27FIELDS" {
							if value, ok := strings.CutPrefix(line, "C27FIELDS|"); ok {
								fields, found = strings.Split(value, ","), true
								break
							}
						} else if strings.HasPrefix(line, "R5|"+expected.Kind+"|") {
							_, value, ok := strings.Cut(line, "|trues=")
							fields, found = strings.Split(value, ","), ok
							for _, counter := range expected.Counters {
								if !slices.Contains(strings.Split(line, "|"), counter) {
									t.Errorf("%s missing native counter %s", expected.Kind, counter)
								}
							}
							break
						}
					}
					if !found {
						t.Fatalf("missing %s inventory line", expected.Kind)
					}
					if len(fields) != expected.ListedCount {
						t.Errorf("%s field count = %d; native = %d", expected.Kind, len(fields), expected.ListedCount)
					}
					for _, field := range []string{"PermissionsFieldServiceAccess", "PermissionsAccessOrchestrationObjects", "PermissionsAccessSubscriber"} {
						if got, want := slices.Contains(fields, field), expected.Fields[field]; got != want {
							t.Errorf("%s %s listed=%t; native=%t", expected.Kind, field, got, want)
						}
					}
				}
			}
			check(t, `{"edition":"Developer"}`)
			switch row[1] {
			case "50.0", "58.0", "62.0", "68.0":
				// The original capture used the plain Developer shape.
			default:
				t.Run("PersonAccounts", func(t *testing.T) { check(t, profilePermissionRecaptureShape) })
			}
		})
	}
	for major := 50; major <= 68; major++ {
		for _, class := range []string{"VersionProbe4f6d57e5c44d", "VersionProbe76034b93c5e2"} {
			// The original API 68 capture contains only the C27 field inventory.
			if major == 68 && class == "VersionProbe4f6d57e5c44d" {
				continue
			}
			key := fmt.Sprintf("%d.0/%s.probe", major, class)
			if !seen[key] {
				t.Errorf("missing native capture %s", key)
			}
		}
	}
}

// The native captures hash sorted field names and enabled values independently.
// They detect substituted permissions even if the totals happen to match.
func TestDeveloperApexPermissionInventoryNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/profile_permissions_system_administrator/tier2/inventory"
	classes := tier2ProbeClasses(t, dir)
	for _, row := range tier2NativeRows(t, filepath.Join(dir, "org.tsv")) {
		api, route, source := row[0], row[1], row[2]
		t.Run(api+"/"+route, func(t *testing.T) {
			if route == "istest" {
				class, method, _ := strings.Cut(source, ".")
				_, problem := runTier2SavedProbe(t, api, classes, class, method)
				want := "Assertion Failed: INVENTORY|" + strings.Join(row[3:], "|")
				if problem == nil || problem.ResultMessage() != want {
					t.Fatalf("Glade %v; native %s", problem, want)
				}
				return
			}

			body, err := os.ReadFile(filepath.Join(dir, source))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			writeFile(t, filepath.Join(root, "force-app", ".gitkeep"), "")
			index := loadTestIndex(t, root)
			org := OrgFromIndex(index)
			machine := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org}).newMachine()
			machine.SetToolingExecuteAnonymous(true)
			program, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			var schema, enabled, nulls []string
			for _, line := range result.Debug {
				parts := strings.Split(line, "|")
				switch parts[0] {
				case "SCHEMA":
					if len(parts) != 3 {
						t.Fatalf("malformed field inventory for %s", api)
					}
					schema = append(schema, fmt.Sprintf("%x", sha256.Sum256([]byte(parts[2]))))
				case "R5":
					if len(parts) != 6 {
						t.Fatalf("malformed record inventory for %s", api)
					}
					enabled = append(enabled, fmt.Sprintf("%x", sha256.Sum256([]byte(strings.TrimPrefix(parts[5], "trues=")))))
					nulls = append(nulls, strings.TrimPrefix(parts[4], "nullCount="))
				}
			}
			got := append(append(schema, enabled...), nulls...)
			if !slices.Equal(got, row[3:]) {
				t.Errorf("Glade %v; native %v", got, row[3:])
			}
		})
	}
}
