package apextest

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The 44 original pairs cover platform event, CDC and batch execution at
// API 50.0 and 58.0. Eight controls distinguish the event 64/65 boundary
// from the batch behavior. The fixture retains the OBS transport envelope.
func TestTier2AsyncUserModeNativeConformance(t *testing.T) {
	fixtures := "testdata/conformance"
	table, err := os.ReadFile(filepath.Join(fixtures, "batch_event_async", "tier2", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(table), "\n"), "\n")
	addedAPIs := []string{"51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "59.0", "60.0", "61.0", "62.0", "63.0", "66.0", "67.0", "68.0"}
	if len(lines) != 53+24*len(addedAPIs) || lines[0] != "id\tapi\troute\tchannel\tentry\tobservation_json" {
		t.Fatalf("invalid native table, %d lines", len(lines))
	}
	type expectedCase struct {
		id          string
		permissions map[string]any
	}
	type suiteKey struct{ api, class string }
	rows := map[suiteKey]map[string]expectedCase{}
	counts := map[string]int{}
	for _, line := range lines[1:] {
		cells := strings.SplitN(line, "\t", 6)
		if len(cells) != 6 || cells[2] != "istest" || cells[3] != "exception" {
			t.Fatalf("invalid native row %q", line)
		}
		class, method, ok := strings.Cut(cells[4], ".")
		if !ok {
			t.Fatalf("invalid native entry %q", cells[4])
		}
		var want []struct {
			Method  string `json:"method"`
			Status  string `json:"status"`
			Type    string `json:"exception_type"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal([]byte(cells[5]), &want); err != nil || len(want) != 1 ||
			want[0].Method != method || want[0].Status != "fail" || want[0].Type != "System.AssertException" {
			t.Fatalf("%s/%s: invalid native transport: %s (%v)", cells[0], cells[1], cells[5], err)
		}
		counts[cells[1]]++
		key := suiteKey{api: cells[1], class: class}
		if rows[key] == nil {
			rows[key] = map[string]expectedCase{}
		}
		if _, repeated := rows[key][method]; repeated {
			t.Fatalf("%s at API %s: duplicate native row", cells[4], cells[1])
		}
		rows[key][method] = expectedCase{cells[0], asyncUserModePermissions(t, want[0].Message)}
	}

	projects := []struct{ class, family string }{
		{"BeProbeTest", "batch_event_async"},
		{"CdcProbeTest", "cdc_async_chain"},
	}
	wantCounts := map[string]int{"50.0": 22, "58.0": 22, "64.0": 4, "65.0": 4}
	for _, api := range addedAPIs {
		wantCounts[api] = 24
	}
	apis := make([]string, 0, len(wantCounts))
	for api, count := range wantCounts {
		if counts[api] != count {
			t.Fatalf("API %s has %d of %d native rows", api, counts[api], count)
		}
		apis = append(apis, api)
	}
	slices.Sort(apis)
	for _, api := range apis {
		for _, project := range projects {
			key := suiteKey{api, project.class}
			expected := rows[key]
			if len(expected) == 0 {
				continue
			}
			delete(rows, key)
			t.Run(api+"/"+project.class, func(t *testing.T) {
				root := copyPermsetMutingProject(t, filepath.Join(fixtures, project.family, "project"), api)
				index := loadTestIndex(t, root)
				options := Options{SelectedClasses: []string{project.class}, NoDiskCache: true, Parallelism: 1}
				var selected []TestCase
				for _, candidate := range Discover(index, options) {
					if _, captured := expected[candidate.MethodName]; captured {
						selected = append(selected, candidate)
					}
				}
				if len(selected) != len(expected) {
					t.Fatalf("discovered %d of %d captured cases", len(selected), len(expected))
				}
				report := RunCasesContext(context.Background(), index, options, selected)
				if len(report.Suites) != 1 || len(report.Suites[0].Cases) != len(expected) {
					t.Fatalf("expected %d observations: %+v", len(expected), report.Summary())
				}
				for _, result := range report.Suites[0].Cases {
					t.Run(result.MethodName, func(t *testing.T) {
						want, ok := expected[result.MethodName]
						if !ok {
							t.Fatalf("unexpected method %s", result.MethodName)
						}
						if result.Problem == nil || string(result.Status) != "fail" || result.Problem.Type != "System.AssertException" {
							t.Fatalf("%s: missing assertion transport: %+v", want.id, result.Problem)
						}
						got := asyncUserModePermissions(t, result.Problem.Message)
						if diffs := observationDiffs("", got, want.permissions); len(diffs) != 0 {
							t.Fatalf("%s: %s", want.id, strings.Join(diffs, "; "))
						}
					})
				}
			})
		}
	}
	if len(rows) != 0 {
		t.Fatalf("native rows without a replay project or API: %v", rows)
	}
}

func asyncUserModePermissions(t *testing.T, message string) map[string]any {
	t.Helper()
	payload, ok := strings.CutPrefix(message, "Assertion Failed: OBS|")
	if !ok {
		t.Fatalf("invalid observation transport %q", message)
	}
	var observed map[string]any
	if err := json.Unmarshal([]byte(payload), &observed); err != nil {
		t.Fatalf("invalid observation: %v", err)
	}
	permissions := map[string]any{}
	for name, value := range observed {
		context, ok := value.(map[string]any)
		if !ok || context["userModeInsert"] == nil {
			continue
		}
		fields := map[string]any{}
		for _, field := range []string{"userType", "userId", "isBatch", "userModeQuery", "userModeInsert",
			"userModeUpdate", "userModeInsertAccount", "systemInsert"} {
			if value, present := context[field]; present {
				fields[field] = value
			}
		}
		permissions[name] = fields
	}
	if len(permissions) == 0 {
		t.Fatalf("no user-mode DML observation in %q", message)
	}
	return permissions
}
