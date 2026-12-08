package vm_test

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Replay the default matrix with all field types on the same record. Check
// the captured global references and the overlap with earlier default fixtures
// while logging the remaining observations.
func TestNewSObjectDefaultMatrix(t *testing.T) {
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	root := filepath.Join("testdata", "new_sobject_default_formulas")
	source := readVMNativeCoverageFile(t, filepath.Join(root, "probe.apex"))
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			p.SourceAPIVersion = api
			p.Test.PermissionSets = []string{"DefaultMatrixProbe"}
			s, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			index := typesys.Build(p, s)
			org := apextest.OrgFromIndex(index)
			org.APIVersion = api
			if err := apextest.ApplyConfiguredTestPermissions(&org, p); err != nil {
				t.Fatal(err)
			}
			result := executeVMNativeCoverageSource(t, index, &org, source, api)
			type observation struct {
				Route, Field, ApexType string
				Value                  any
				InRange, Populated     bool
				Dot                    *bool
				LiteralReference       bool
				ReferenceNull          bool
				Matches                bool
				Matches15              *bool
			}
			rows := make(map[string]map[string]observation)
			for _, line := range result.Debug {
				raw, ok := strings.CutPrefix(line, "DEFAULT_MATRIX|")
				if !ok {
					continue
				}
				t.Log(line)
				var row observation
				if err := json.Unmarshal([]byte(raw), &row); err != nil {
					t.Fatal(err)
				}
				if row.Route == "" || row.Field == "" || row.ApexType == "" {
					t.Fatalf("incomplete observation: %s", raw)
				}
				if rows[row.Route] == nil {
					rows[row.Route] = make(map[string]observation)
				}
				if _, duplicate := rows[row.Route][row.Field]; duplicate {
					t.Fatalf("duplicate observation for %s %s", row.Route, row.Field)
				}
				rows[row.Route][row.Field] = row
			}
			for _, route := range []string{"loadNull", "loadExplicit", "plain", "insertOmitted"} {
				fields := rows[route]
				if len(fields) != 22 {
					t.Fatalf("%s returned %d of 22 fields", route, len(fields))
				}
				for _, field := range []string{"CurrentUser__c", "CurrentProfile__c", "CurrentOrgName__c", "CurrentOrgId__c"} {
					row := fields[field]
					if route == "plain" {
						if row.ApexType != "null" || row.Populated || row.LiteralReference || row.ReferenceNull || row.Matches || row.Matches15 != nil {
							t.Errorf("%s %s: want an unset global default", route, field)
						}
						continue
					}
					if row.ApexType != "String" || !row.Populated || row.LiteralReference || row.ReferenceNull {
						t.Errorf("%s %s: want a populated String with a resolved global default, got type=%q populated=%t literalReference=%t referenceNull=%t",
							route, field, row.ApexType, row.Populated, row.LiteralReference, row.ReferenceNull)
						continue
					}
					if field == "CurrentUser__c" || field == "CurrentOrgId__c" {
						if row.Matches || row.Matches15 == nil || !*row.Matches15 {
							t.Errorf("%s %s: want the 15-character reference ID", route, field)
						}
					} else if !row.Matches || row.Matches15 != nil {
						t.Errorf("%s %s: want the referenced name", route, field)
					}
				}
				if route == "loadNull" || route == "plain" {
					want := route == "loadNull"
					row := fields["Enabled__c"]
					if row.Dot == nil || *row.Dot != want || row.Populated != want {
						t.Errorf("%s checkbox dot read or populated membership differs: %+v", route, row)
					}
					if want && (row.ApexType != "Boolean" || row.Value != true) {
						t.Errorf("%s checkbox = %+v, want true", route, row)
					}
				}
				if route == "plain" {
					for _, field := range []string{"Enabled__c", "Arithmetic__c", "Stage__c"} {
						if fields[field].ApexType != "null" {
							t.Errorf("%s %s = %+v, want null", route, field, fields[field])
						}
					}
					continue
				}
				for _, field := range []string{"Instant__c", "NextHalfHour__c"} {
					if row := fields[field]; row.ApexType != "Datetime" || !row.InRange {
						t.Errorf("%s %s = %+v, want Datetime in range", route, field, row)
					}
				}
				if row := fields["Arithmetic__c"]; row.ApexType != "Decimal" || row.Value != float64(7) {
					t.Errorf("%s arithmetic = %+v, want Decimal 7", route, row)
				}
			}
			for field, want := range map[string]any{"Joined__c": "ab", "Uppercase__c": "MIXED", "Enabled__c": true} {
				if row := rows["insertOmitted"][field]; row.Value != want {
					t.Errorf("insertOmitted %s = %+v, want %v", field, row, want)
				}
			}
		})
	}
}
