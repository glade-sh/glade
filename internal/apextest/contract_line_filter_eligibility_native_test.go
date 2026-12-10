package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexversion"
)

func TestContractLineFilterEligibilityNativeConformance(t *testing.T) {
	replayTier2LookupCapture(t, "nulls_order_clear_update_boundary", "contract-line-filter-eligibility", "classes", "NullCore62")
}

// The paired fixture creates active criteria whose source is ContractLineOutcome.
// The native rows in nulls_order_contract_clear_boundary/org.tsv accept both
// inserts and reject clearing the lookup.
func TestContractLineEligibleFilterInsertNativeConformance(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			suffix := strings.TrimSuffix(api, ".0")
			got := runTier2LookupMethod(t, "testdata/conformance/nulls_order_contract_clear_boundary/classes",
				api, "ClearProbe"+suffix+"_00", "probe", "NullCore"+suffix)
			_, body, found := strings.Cut(got, "|{")
			var obs struct {
				Inserts    []string
				Clear      string
				Updateable bool
			}
			if !found || json.Unmarshal([]byte("{"+body), &obs) != nil ||
				len(obs.Inserts) != 2 || obs.Inserts[0] != "OK" || obs.Inserts[1] != "OK" {
				t.Fatalf("expected both eligible filters to insert: %s", got)
			}
			if !obs.Updateable || obs.Clear != "FIELD_INTEGRITY_EXCEPTION:The Recordset Filter Criteria field is required." {
				t.Fatalf("expected the updateable filter lookup to reject clearing: %s", got)
			}
		})
	}
}

func TestContractLineOutcomeNullFilterInsertNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/nulls_order_contract_outcome_boundary"
	type observation struct {
		NullSuccess       bool
		ControlOneSuccess bool
		ControlTwoSuccess bool
		InsertErrors      []string
	}
	rows, err := readTSV(fixture + "/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || !slices.Equal(rows[0], []string{"api", "object", "field", "observation"}) {
		t.Fatal("incomplete ContractLineOutcome native capture")
	}
	for _, row := range rows[1:] {
		if len(row) != 4 {
			t.Fatalf("invalid ContractLineOutcome capture row: %v", row)
		}
		api, field, raw := row[0], row[2], row[3]
		t.Run(api, func(t *testing.T) {
			var want observation
			if err := json.Unmarshal([]byte(raw), &want); err != nil {
				t.Fatal(err)
			}
			suffix := strings.TrimSuffix(api, ".0")
			capture := runTier2LookupMethod(t, fixture+"/project/force-app/main/default/classes",
				api, "NullProbe"+suffix+"_00", "m00", "NullCore"+suffix)
			_, body, found := strings.Cut(capture, "|{")
			var got map[string]observation
			if !found || json.Unmarshal([]byte("{"+body), &got) != nil {
				t.Fatalf("invalid Glade observation: %s", capture)
			}
			actual, ok := got[field]
			if !ok || actual.NullSuccess != want.NullSuccess ||
				actual.ControlOneSuccess != want.ControlOneSuccess ||
				actual.ControlTwoSuccess != want.ControlTwoSuccess ||
				!slices.Equal(actual.InsertErrors, want.InsertErrors) {
				t.Errorf("Glade=%+v, native=%+v", actual, want)
			}
		})
	}
}

func TestContractLineOutcomeIncompleteParentNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/nulls_order_remaining_lookup"
	const object = "ContractLineOutcome"
	const field = "RecordsetFilterCriteriaId"
	type observation struct {
		Skip string
	}
	rows, err := readTSV(fixture + "/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, row := range rows {
		if len(row) != 4 || row[1] != object || row[2] != field {
			continue
		}
		checked++
		api, raw := row[0], row[3]
		t.Run(api, func(t *testing.T) {
			var want observation
			if err := json.Unmarshal([]byte(raw), &want); err != nil || want.Skip == "" {
				t.Fatalf("invalid native observation: %s (%v)", raw, err)
			}
			const class, core = "NullProbe62_01", "NullCore62"
			sourceDir := fixture + "/force-app/main/default/classes"
			if apexversion.Before(api, 57) {
				sources := readVersionOracleClasses(t, sourceDir, class, core)
				sourceDir = t.TempDir()
				for name, source := range sources {
					source = strings.NewReplacer("insert as system ", "insert ", "update as system ", "update ").Replace(source)
					writeFile(t, filepath.Join(sourceDir, name+".cls"), source)
				}
			}
			capture := runTier2LookupMethod(t, sourceDir, api, class, "m09", core)
			_, body, found := strings.Cut(capture, "CAPTURE|"+object+"|")
			var got map[string]observation
			if !found || json.Unmarshal([]byte(body), &got) != nil {
				t.Fatalf("invalid Glade observation: %s", capture)
			}
			if actual := got[field].Skip; actual != want.Skip {
				t.Errorf("Glade=%q, native=%q", actual, want.Skip)
			}
		})
	}
	if checked != 19 {
		t.Fatalf("native observations=%d, want 19", checked)
	}
	t.Run("missing asset", replayContractLineOutcomeMissingAsset)
}

func replayContractLineOutcomeMissingAsset(t *testing.T) {
	t.Helper()
	const fixture = "testdata/conformance/nulls_order_outcome_retry"
	const class = "ContractLineOutcomeMissingAssetProbe"
	source, err := os.ReadFile(fixture + "/" + class + ".cls")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := readTSV(fixture + "/missing-asset.tsv")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || !slices.Equal(rows[0], []string{"api", "object", "field", "observation"}) {
		t.Fatal("incomplete ContractLineOutcome missing-asset native capture")
	}
	for i, api := range []string{"62.0", "67.0"} {
		row := rows[i+1]
		if len(row) != 4 || row[0] != api || row[1] != "ContractLineOutcome" || row[2] != "RecordsetFilterCriteriaId" {
			t.Fatalf("invalid missing-asset capture row: %v", row)
		}
		t.Run(api, func(t *testing.T) {
			var want struct{ Skip string }
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil || want.Skip == "" {
				t.Fatalf("invalid native observation: %s (%v)", row[3], err)
			}
			index := nativeBoundaryIndex(t, api, map[string]string{class: string(source)}, nil)
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("expected one asserted observation: %+v", run.Summary())
			}
			message := run.Suites[0].Cases[0].Problem.Message
			if _, got, found := strings.Cut(message, "CAPTURE|"); !found || got != want.Skip {
				t.Errorf("Glade=%q, native=%q", message, want.Skip)
			}
		})
	}
}
