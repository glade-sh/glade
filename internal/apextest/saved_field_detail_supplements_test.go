package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// These fields are absent from the broad and feature describe catalogs.
// Exercise the saved-only supplement through the ordinary token lookup.
func TestSavedFieldDetailSupplements(t *testing.T) {
	checkSavedFieldDetails(t, "ApptBundleAggrPolicy", []string{"AggregationOrder", "BundleMemberAddiFieldName", "BundleMemberFieldName", "ConstantValue", "DateValue", "DoesAllowDuplicateStrings", "MaxBundleDuration"}, []string{"51.0", "68.0"})
}

func TestSavedEventRecurrenceFieldDetailsNativeConformance(t *testing.T) {
	var apis []string
	for api := 50; api <= 68; api++ {
		apis = append(apis, strconv.Itoa(api)+".0")
	}
	checkSavedFieldDetails(t, "Event", []string{"ActivityRecurrence2ExceptionId", "ActivityRecurrence2Id"}, apis)
}

func checkSavedFieldDetails(t *testing.T, object string, selected, apis []string) {
	t.Helper()
	const fixture = "testdata/conformance/saved_standard_field_inventory"
	body, err := os.ReadFile("testdata/saved_standard_field_inventory/field-details.cls")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(fixture, "details", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	csvReader := csv.NewReader(strings.NewReader(string(raw)))
	csvReader.Comma = '\t'
	rows, err := csvReader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	const class = "SavedFieldDetail"
	source := strings.ReplaceAll(strings.TrimSuffix(strings.TrimSpace(string(body)), "}"), "FIELDCLASS", class) +
		"\n@IsTest static void selected() { measure('" + object + "', new List<String>{'" + strings.Join(selected, "','") + "'}); }\n}"
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			var want []string
			for _, row := range rows[1:] {
				if row[2] != object || !slices.Contains(selected, row[3]) || api < row[0] || api > row[1] {
					continue
				}
				details := []any{object, row[3], row[4]}
				for _, s := range row[5:8] {
					n, err := strconv.Atoi(s)
					if err != nil {
						t.Fatal(err)
					}
					details = append(details, n)
				}
				for _, s := range row[8:12] {
					b, err := strconv.ParseBool(s)
					if err != nil {
						t.Fatal(err)
					}
					details = append(details, b)
				}
				var rel any
				if row[12] != "" {
					rel = row[12]
				}
				refs := []string{}
				if row[13] != "" {
					refs = strings.Split(row[13], ",")
				}
				details = append(details, rel, refs)
				data, err := json.Marshal(details)
				if err != nil {
					t.Fatal(err)
				}
				want = append(want, "FACET:"+string(data))
			}
			if len(want) != len(selected) {
				t.Fatalf("expected %d captured fields, found %d", len(selected), len(want))
			}
			got, problem := runTier2SavedProbe(t, api, map[string]string{class: source}, class, "selected")
			if problem != nil {
				t.Fatalf("%s: %s", problem.Type, problem.Message)
			}
			if !slices.Equal(got, want) {
				t.Fatalf("observed field details differ\n got %v\nwant %v", got, want)
			}
		})
	}
}
